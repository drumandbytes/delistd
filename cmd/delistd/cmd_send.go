// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/drumandbytes/delistd/internal/country"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/schedule"
	"github.com/drumandbytes/delistd/internal/template"
	"github.com/spf13/cobra"
)

var (
	dryRun           bool
	ignoreDailyLimit bool
	resend           bool
	manualSend       bool
	listFlag         string
	brokerIDs        []string
	regions          []string
	categories       []string
	excludedIDs      []string
	statusFilter     string
)

func sendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send",
		Short: "Email removal requests to data brokers",
		Long: `Send data removal requests to all configured data brokers.

Delistd does not know which brokers hold your data: it emails every broker in
scope, each letter carries your profile details, and sent mail cannot be
recalled. Use --dry-run first.

To avoid tripping your email provider's daily sending limit (or looking like
bulk spam to it), each run only sends up to options.daily_send_limit emails
(default 450) and skips brokers it already emailed successfully: 31 days
for ones that have not replied (or rejected), 180 days for ones that confirmed
deletion or hold no data (options.resend_after_days). Run it again - the same day or tomorrow - to keep working through
a large broker list; already-sent brokers are automatically skipped, so it's
safe to just re-run 'delistd send' until it reports nothing left to do.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			printListNotice()
			return runSend()
		},
		Args: cobra.NoArgs,
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be sent, without sending")
	cmd.Flags().BoolVar(&ignoreDailyLimit, "ignore-daily-limit", false, "Send to all matching brokers in one run, ignoring the daily cap (only if your provider can handle the volume)")
	cmd.Flags().BoolVar(&resend, "resend", false, "Also re-send to brokers still inside their resend wait")
	cmd.Flags().BoolVar(&manualSend, "manual", false, "Don't send: show each email and let you mark it sent after you send it by hand (implied by options.send_mode: manual)")
	cmd.Flags().StringVar(&listFlag, "list", "", "Which broker list to use: full (default) or verified (smaller, registry-sourced). Overrides options.broker_list")
	cmd.Flags().StringSliceVar(&brokerIDs, "broker", nil, "Only send to these broker IDs (comma-separated or repeated)")
	addRegionCategoryFlags(cmd, &regions, &categories, "Only send to brokers")
	cmd.Flags().StringSliceVar(&excludedIDs, "exclude", nil, "Skip these broker IDs for this run (comma-separated or repeated)")
	cmd.Flags().StringVar(&statusFilter, "status", "eligible", "History filter: eligible, never, failed, or all")

	return cmd
}

func filterBrokersByStatus(brokers []broker.Broker, statuses map[string]history.BrokerStatus, statusFilter string, now time.Time, recheck time.Duration) []broker.Broker {
	filtered := brokers[:0:0]
	for _, b := range brokers {
		var st *history.BrokerStatus
		if h, ok := statuses[b.ID]; ok {
			st = &h
		}
		if history.MatchesFilter(statusFilter, st, now, recheck) {
			filtered = append(filtered, b)
		}
	}
	return filtered
}

func countWithEmail(brokers []broker.Broker) int {
	n := 0
	for _, b := range brokers {
		if strings.TrimSpace(b.Email) != "" {
			n++
		}
	}
	return n
}

// capSends keeps brokers up to the n-th one with an email. Email-less ones
// never get a history row and sort first every run; they mustn't eat budget.
func capSends(brokers []broker.Broker, n int) []broker.Broker {
	for i, b := range brokers {
		if strings.TrimSpace(b.Email) == "" {
			continue
		}
		if n == 0 {
			return brokers[:i]
		}
		n--
	}
	return brokers
}

// profileBrokers applies the list, region, category, exclusion and country
// rules to the broker database. An empty result has already been explained.
func profileBrokers(cfg *config.Config, activeProfile config.NamedProfile) ([]broker.Broker, error) {
	if listFlag != "" {
		cfg.Options.BrokerList = listFlag
	}
	if cfg.Options.BrokerList != "" && !strings.EqualFold(cfg.Options.BrokerList, "full") && !strings.EqualFold(cfg.Options.BrokerList, "verified") {
		return nil, fmt.Errorf("invalid broker list %q: must be full or verified", cfg.Options.BrokerList)
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return nil, fmt.Errorf("failed to load brokers: %w", err)
	}
	if unknown := brokerDB.UnknownIDs(brokerIDs); len(unknown) > 0 {
		return nil, fmt.Errorf("unknown broker ID(s): %s", strings.Join(unknown, ", "))
	}

	excluded := append(append([]string{}, cfg.Options.ExcludedBrokers...), excludedIDs...)
	brokers := brokerDB.Select(brokerIDs, regions, categories, excluded, cfg.SkippedCategories(categories, brokerIDs))
	// --region is an exact filter; without it options.regions scopes the list
	// the way the web UI does, so global brokers count for any region.
	if len(regions) == 0 {
		scope := broker.Set(cfg.Options.Regions)
		brokers = slices.DeleteFunc(brokers, func(b broker.Broker) bool { return !b.InRegions(scope) })
	}
	// Naming brokers with --broker is a deliberate choice (e.g. a past
	// address in their country), so only the default selection is scoped.
	if len(brokerIDs) == 0 {
		inScope := broker.ForCountry(brokers, activeProfile.Country)
		if len(inScope) < len(brokers) {
			fmt.Printf("Skipping %d broker(s) that only handle other countries than %q.\n", len(brokers)-len(inScope), country.Display(activeProfile.Country))
		}
		brokers = inScope
	}
	for i := range brokers {
		brokers[i] = brokers[i].For(activeProfile.Country)
	}
	if len(brokers) == 0 {
		fmt.Println("No brokers to process.")
	}
	return brokers, nil
}

// eligibleBrokers narrows brokers to the --status filter (everything with
// --resend) and orders them by send priority. An empty result has already been
// explained.
func eligibleBrokers(store *history.Store, activeProfile config.NamedProfile, brokers []broker.Broker, recheck time.Duration) ([]broker.Broker, error) {
	statusFilter = strings.ToLower(strings.TrimSpace(statusFilter))
	if statusFilter == "" {
		statusFilter = "eligible"
	}
	if !history.IsSendFilter(statusFilter) {
		return nil, fmt.Errorf("invalid status %q: must be eligible, never, failed, or all", statusFilter)
	}
	if resend {
		statusFilter = "all"
	}
	statuses, err := store.GetAllBrokerStatuses(activeProfile.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check send history: %w", err)
	}
	brokers = filterBrokersByStatus(brokers, statuses, statusFilter, time.Now(), recheck)
	history.SortBySendPriority(brokers, func(b broker.Broker) time.Time { return statuses[b.ID].LastSent })

	if len(brokers) == 0 {
		fmt.Printf("Nothing to send - no brokers match status %q.\n", statusFilter)
	}
	return brokers, nil
}

// applyDailyCap enforces the rolling daily send cap so a large list cannot blow
// past the provider's per-day limit or read as bulk spam. It returns nil
// brokers when the cap is already used up.
func applyDailyCap(store *history.Store, cfg *config.Config, activeProfile config.NamedProfile, brokers []broker.Broker, autoBudget int) ([]broker.Broker, error) {
	// Enforce the rolling daily send cap so a large broker list can't blow
	// past the provider's per-day sending limit or read as bulk-spam
	// behavior. Skipped entirely for --dry-run and --ignore-daily-limit.
	sentLast24h, err := store.CountSentSinceProfiles(cfg.MailboxProfileIDs(activeProfile), time.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to check daily send count: %w", err)
	}
	limit := cfg.Options.EffectiveDailyLimit()
	if cfg.Options.BCCSelf {
		fmt.Printf("📅 Each email also goes to you (bcc_self), so the daily limit of %d counts as %d emails.\n", cfg.Options.DailySendLimit, limit)
	}
	budget := limit - sentLast24h
	if autoBudget >= 0 && autoBudget < budget {
		fmt.Printf("📅 Automatic cycle: this profile's share is %d of the %d-message limit (%d already sent in the last 24h).\n",
			autoBudget, limit, sentLast24h)
		budget = autoBudget
	}
	if budget <= 0 {
		fmt.Printf("📅 Daily send limit reached (%d/%d sent in the last 24h). Run again later, or use --ignore-daily-limit to override.\n",
			sentLast24h, limit)
		return nil, nil
	}
	if sendable := countWithEmail(brokers); budget < sendable {
		fmt.Printf("📅 Daily send limit: sending %d of %d remaining brokers (%d already sent in the last 24h, cap is %d). Re-run later or tomorrow for the rest.\n",
			budget, sendable, sentLast24h, limit)
		brokers = capSends(brokers, budget)
	}
	return brokers, nil
}

// sendLoop emails each broker in turn (or, with --dry-run, only renders the
// email) and prints what happened.
func sendLoop(cfg *config.Config, activeProfile config.NamedProfile, emailCfg config.EmailConfig, brokers []broker.Broker, tmplEngine *template.Engine, sender *email.SMTPSender, store *history.Store) error {
	dry := cfg.Options.DryRun
	printLawNotice(cfg, activeProfile)
	var subject string          // of the email a dry run just rendered
	var rateLimit time.Duration // nothing is sent in a dry run, so nothing to pace
	if !dry {
		rateLimit = time.Duration(cfg.Options.RateLimitMs) * time.Millisecond
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var unrecorded []string
	batch := &email.Batch{
		Store:  store,
		Sender: sender, Engine: tmplEngine, Template: cfg.RequestTemplate(activeProfile.Country), FollowUp: cfg.Options.FollowUp, Profile: activeProfile, From: emailCfg.From,
		RateLimit: rateLimit,
		// same bound as the web: a silent server must not hang a cycle that holds the lock
		SendTimeout: 30 * time.Second,
		Budget:      -1, // the daily cap already trimmed the list
		Before: func(i int, b broker.Broker, _, _ int) {
			fmt.Printf("[%d/%d] %s (%s)\n", i+1, len(brokers), b.Name, b.Email)
		},
		Skipped: func(i int, b broker.Broker) {
			fmt.Printf("[%d/%d] %s (%s)\n", i+1, len(brokers), b.Name, b.Email)
			if b.OptOutURL != "" {
				fmt.Printf("  ⏭️  No email on file - use the opt-out form instead: %s\n", b.OptOutURL)
			} else {
				fmt.Printf("  ⏭️  No email on file - see notes in brokers.yaml\n")
			}
		},
		After: func(a email.Attempt) {
			switch {
			case a.Err != nil && dry:
				fmt.Printf("  ❌ Failed to render template: %v\n", a.Err)
			case a.Err != nil:
				fmt.Printf("  ❌ %v\n", a.Err)
			case dry:
				fmt.Printf("  📧 Would send: %s\n", subject)
				fmt.Printf("  📍 To: %s\n", a.Broker.Email)
			case a.Record.Status == history.StatusSent:
				fmt.Printf("  ✅ Sent successfully\n")
			case a.Record.Status == history.StatusUnconfirmed:
				fmt.Printf("  ❓ May have been sent: %s\n", a.Record.Error)
			default:
				fmt.Printf("  ❌ Failed: %s\n", a.Record.Error)
			}
			if a.RecordErr != nil {
				fmt.Printf("  ⚠️  Failed to record history: %v\n", a.RecordErr)
			}
		},
	}
	if dry {
		batch.Attempt = func(_ context.Context, b broker.Broker) (*history.Record, error) {
			msg, err := batch.Letter(b).Render(tmplEngine, activeProfile.Profile, b)
			if err != nil {
				return nil, err
			}
			subject = msg.Subject
			return &history.Record{BrokerID: b.ID, Status: history.StatusSent}, nil
		}
	} else {
		// A mail that went out but was not recorded has no cooldown, so the
		// next run would mail that broker again: retry, then stop the run.
		batch.Record = func(r *history.Record) error {
			var err error
			for try := range 4 {
				if try > 0 {
					time.Sleep(time.Duration(try) * 250 * time.Millisecond)
				}
				if err = store.Add(r); err == nil {
					return nil
				}
			}
			if r.Status.MayHaveGone() {
				unrecorded = append(unrecorded, r.BrokerID)
				stop()
			}
			return err
		}
	}

	res := batch.Run(ctx, brokers)
	if len(unrecorded) > 0 {
		return fmt.Errorf("STOPPED: mail to %s was or may have been sent but could not be saved to history, so it has no cooldown and a re-run would mail it again; fix the history database (%s) and do not re-send to it for 25 days",
			strings.Join(unrecorded, ", "), history.DBPathFor(resolveConfigPath()))
	}
	if res.Stop == email.StopAuth {
		return fmt.Errorf("stopped after %d consecutive authentication failures (%d sent, %d failed) - check your email settings", email.MaxAuthFailures, res.Sent, res.Failed)
	}

	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if dry {
		fmt.Printf("📊 Dry run complete: %d brokers would receive emails\n", res.Sent)
	} else {
		summary := fmt.Sprintf("📊 Complete: %d sent, %d failed", res.Sent, res.Failed-res.Unconfirmed)
		if res.Unconfirmed > 0 {
			summary += fmt.Sprintf(", %d may have been sent", res.Unconfirmed)
		}
		fmt.Println(summary)
	}
	return nil
}

func runSend() error {
	return runSendWithBudget(-1)
}

func runSendWithBudget(autoBudget int) error {
	load := config.Load
	if dryRun {
		load = config.LoadWithoutPasswords // nothing logs in during a dry run
	}
	cfg, err := load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	manualMode := manualSend || cfg.IsManualSend()

	if err := cfg.Validate(); err != nil && !manualMode {
		return fmt.Errorf("invalid config: %w", err)
	}

	activeProfile, err := resolveProfile(cfg)
	if err != nil {
		return err
	}

	// Override dry-run from command line
	if dryRun {
		cfg.Options.DryRun = true
	}

	brokers, err := profileBrokers(cfg, activeProfile)
	if err != nil || len(brokers) == 0 {
		return err
	}

	// Initialize history store early - needed for both the resend-cooldown
	// skip and the daily send cap below.
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	// A send overlapping an automatic cycle (or another send) would pick the
	// same brokers and email them twice. Taken before reading eligibility so
	// that read can't be stale. runAutoCycle already holds it.
	if !cfg.Options.DryRun && !manualMode && !holdingCycleLock {
		release, ok, err := schedule.TryLock(filepath.Dir(resolveConfigPath()))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("an automatic cycle or another send is running right now; try again once it finishes")
		}
		defer release()
	}

	brokers, err = eligibleBrokers(store, activeProfile, brokers, cfg.Options.ResendRecheck())
	if err != nil || len(brokers) == 0 {
		return err
	}

	// Manual mode: never touch SMTP. Walk the list, show each email, and
	// record the ones the user confirms they've sent by hand.
	if manualMode && !cfg.Options.DryRun {
		return runSendManual(cfg, activeProfile, brokers, store)
	}

	if !cfg.Options.DryRun && !ignoreDailyLimit {
		brokers, err = applyDailyCap(store, cfg, activeProfile, brokers, autoBudget)
		if err != nil || len(brokers) == 0 {
			return err
		}
	}

	tmplEngine, err := template.NewEngine()
	if err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}
	if err := tmplEngine.UseConfig(cfg); err != nil {
		return fmt.Errorf("custom template: %w", err)
	}

	// Resolve the SMTP account to send from: activeProfile's own mail.email
	// override if it has one, otherwise the shared top-level email: block.
	emailCfg := cfg.EmailForProfile(activeProfile)

	// Initialize email sender (unless dry-run)
	var sender *email.SMTPSender
	if !cfg.Options.DryRun {
		sender = email.SenderFor(cfg, emailCfg)
	}

	if cfg.Options.DryRun {
		fmt.Println("🔍 DRY RUN MODE - No emails will be sent")
		fmt.Println()
	}

	if len(cfg.GetProfiles()) > 1 {
		fmt.Printf("👤 Profile: %s (%s)\n", activeProfile.ID, activeProfile.FullName())
	}
	printFirstSendNotice(cfg, activeProfile, brokers, store)
	fmt.Printf("📤 Processing %d brokers...\n", len(brokers))
	fmt.Println()

	return sendLoop(cfg, activeProfile, emailCfg, brokers, tmplEngine, sender, store)
}

// runSendManual walks the broker list, prints each rendered email, and records
// the ones the user says they've sent. No SMTP.
func runSendManual(cfg *config.Config, activeProfile config.NamedProfile, brokers []broker.Broker, store *history.Store) error {
	tmplEngine, err := template.NewEngine()
	if err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}
	if err := tmplEngine.UseConfig(cfg); err != nil {
		return fmt.Errorf("custom template: %w", err)
	}
	printLawNotice(cfg, activeProfile)
	from := cfg.EmailForProfile(activeProfile).From
	if from == "" {
		from = activeProfile.Email
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("✋ Manual mode - Delistd will not send anything.")
	fmt.Println("   For each broker: copy the email into your mail client, send it, then answer.")
	fmt.Printf("   %d broker(s) to review.\n\n", len(brokers))

	recorded, skipped := 0, 0
	// ask puts one question to the user: "yes" records the broker as sent by
	// hand, q stops, anything else moves on.
	ask := func(b broker.Broker, question, yes string) (quit bool, err error) {
		ans := strings.ToLower(prompt(reader, question))
		switch {
		case strings.HasPrefix(ans, "q"):
			return true, nil
		case strings.HasPrefix(ans, yes):
			if err := store.Add(manualSentRecord(activeProfile.ID, b, letterFor(cfg, store, activeProfile, b).Template, cfg.Options.MinimalDetails)); err != nil {
				return false, fmt.Errorf("failed to record %s: %w", b.ID, err)
			}
			recorded++
		default:
			skipped++
		}
		return false, nil
	}
	for i, b := range brokers {
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		fmt.Printf("[%d/%d] %s (%s)\n\n", i+1, len(brokers), b.Name, b.ID)

		if strings.TrimSpace(b.Email) == "" {
			if b.OptOutURL != "" {
				fmt.Printf("No email on file - use the opt-out form instead:\n  %s\n\n", b.OptOutURL)
			} else {
				fmt.Print("No email on file and no opt-out URL - see notes in brokers.yaml.\n\n")
			}
			quit, err := ask(b, "Mark handled? [y]es / [n]ext / [q]uit: ", "y")
			if err != nil {
				return err
			}
			if quit {
				return finishManual(recorded, skipped)
			}
			continue
		}

		email, err := letterFor(cfg, store, activeProfile, b).Render(tmplEngine, activeProfile.Profile, b)
		if err != nil {
			fmt.Printf("  ❌ Failed to render: %v\n", err)
			skipped++
			continue
		}
		fmt.Printf("From: %s\nTo: %s\nSubject: %s\n\n%s\n", from, b.Email, email.Subject, email.Body)

		quit, err := ask(b, "Sent it? [s]ent / [n]ext / [q]uit: ", "s")
		if err != nil {
			return err
		}
		if quit {
			return finishManual(recorded, skipped)
		}
	}
	return finishManual(recorded, skipped)
}

func finishManual(recorded, skipped int) error {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("📊 Recorded %d as sent, %d left for later.\n", recorded, skipped)
	return nil
}
