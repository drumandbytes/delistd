// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/inbox"
	"github.com/drumandbytes/delistd/internal/reclassify"
	"github.com/spf13/cobra"
)

func monitorCmd() *cobra.Command {
	var days int
	var watch, doReclassify, unmatched bool
	var attach, attachBroker string

	cmd := &cobra.Command{
		Use:   "monitor",
		Short: "Read your inbox for replies from data brokers",
		Long: `Logs in to your inbox over IMAP and picks out the replies from data brokers.

Each reply is classified (form needed, confirmation needed, done, refused and so
on), its form or confirmation link is extracted, and the result is stored for
the pipeline. The inbox has to be set up in config.yaml first.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if doReclassify {
				return runReclassify()
			}
			if unmatched || attach != "" {
				return runUnmatched(days, attach, attachBroker)
			}
			return runMonitor(days, watch)
		},
	}

	cmd.Flags().IntVar(&days, "days", 7, "Number of days to look back for emails")
	cmd.Flags().BoolVar(&watch, "watch", false, "Keep running and handle new mail as it arrives")
	cmd.Flags().BoolVar(&doReclassify, "reclassify", false, "Re-run the classifier over every saved reply instead of scanning (fills in missing bodies from your inbox first)")

	cmd.Flags().BoolVar(&unmatched, "unmatched", false, "List recent mail that looks like a reply but matched no broker (helpdesk and privacy-platform senders) instead of scanning")
	cmd.Flags().StringVar(&attach, "attach", "", "File the unmatched message with this Message-ID under the broker given by --broker")
	cmd.Flags().StringVar(&attachBroker, "broker", "", "Broker id for --attach")

	return cmd
}

// runUnmatched lists the unmatched mail of every inbox, or with attach set
// files that one message under brokerID.
func runUnmatched(days int, attach, brokerID string) error {
	if attach != "" && brokerID == "" {
		return fmt.Errorf("--attach needs --broker <id>")
	}
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	inboxes := cfg.ConfiguredInboxes()
	if len(inboxes) == 0 {
		return fmt.Errorf("inbox: monitoring is not enabled in config")
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var errs []error
	for _, inboxCfg := range inboxes {
		done, err := unmatchedIn(ctx, inboxCfg, cfg.OwnAddresses(), brokerDB, store, days, attach, brokerID)
		if done {
			return nil
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	if attach != "" && len(errs) == 0 {
		return fmt.Errorf("%w in the last %d days (try --days)", inbox.ErrNoSuchReply, days)
	}
	return errors.Join(errs...)
}

// unmatchedIn lists one inbox's unmatched mail, or with attach set files that
// message under brokerID. done is true once it has been filed.
func unmatchedIn(ctx context.Context, inboxCfg config.InboxConfig, own []string, brokerDB *broker.BrokerDatabase, store *history.Store, days int, attach, brokerID string) (done bool, _ error) {
	ctx, cancel := context.WithTimeout(ctx, scanTimeout)
	defer cancel()
	monitor := inbox.NewMonitor(inboxCfg, brokerDB.Brokers, own...)
	if err := monitor.Connect(ctx); err != nil {
		return false, fmt.Errorf("failed to connect to inbox %s: %w", inboxCfg.Email, err)
	}
	defer func() { _ = monitor.Disconnect() }()
	if attach != "" {
		c, err := monitor.AttachReply(ctx, store, days, attach, brokerID)
		if errors.Is(err, inbox.ErrNoSuchReply) {
			return false, nil // maybe in another inbox
		}
		if err != nil {
			return false, err
		}
		fmt.Printf("Filed under %s (%s):\n", brokerID, inboxCfg.Email)
		printClassifiedResponse(c)
		return true, nil
	}
	list, err := monitor.Unmatched(ctx, store, days)
	if err != nil {
		return false, err
	}
	for _, e := range list {
		fmt.Printf("%s\n  from: %s\n  subject: %s\n  id: %s\n  %s\n\n", e.ReceivedAt.Format("2006-01-02"), e.From, e.Subject, e.MessageID, inbox.Snippet(e, 160))
	}
	fmt.Printf("%d unmatched in %s. File one with: delistd monitor --attach <id> --broker <broker-id>\n", len(list), inboxCfg.Email)
	return false, nil
}

func runMonitor(days int, watch bool) error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	inboxes := cfg.ConfiguredInboxes()
	if len(inboxes) == 0 {
		fmt.Println("📧 Inbox monitoring is not configured.")
		fmt.Println()
		fmt.Println("To enable inbox monitoring, add the following to your config.yaml:")
		fmt.Println()
		fmt.Println("inbox:")
		fmt.Println("  enabled: true")
		fmt.Println("  provider: fastmail   # gmail, proton, fastmail, mailbox-org, posteo, icloud")
		fmt.Println("  email: you@example.org")
		fmt.Println("  password: your-app-password  # an app password, not your main password")
		fmt.Println()
		fmt.Println("Any other provider: drop provider and set server + port (993 = TLS, other ports = STARTTLS).")
		fmt.Println("Or set it up from the web UI: delistd serve -> Settings -> Inbox Monitoring.")
		return fmt.Errorf("inbox: monitoring is not enabled in config")
	}

	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}

	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	// NotifyContext (not a bare signal.Notify + goroutine) so the handler is
	// released on return - `delistd auto` calls this once per cycle.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if len(inboxes) > 1 {
		fmt.Printf("📬 Monitoring %d configured inboxes for broker responses (last %d days)...\n", len(inboxes), days)
	}

	if !watch {
		// Plain scans run sequentially - simpler, and avoids concurrent
		// writes to the shared SQLite history store (see the --watch note
		// below).
		// A broken inbox must not hide the others.
		var errs []error
		for _, inboxCfg := range inboxes {
			if err := scanInbox(ctx, inboxCfg, cfg.OwnAddresses(), brokerDB, store, days, watch); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}

	// --watch blocks per inbox, so several inboxes need goroutines. NewStore's
	// WAL + busy_timeout makes their concurrent writes safe.
	var wg sync.WaitGroup
	errs := make([]error, len(inboxes))
	for i, inboxCfg := range inboxes {
		wg.Add(1)
		go func(i int, inboxCfg config.InboxConfig) {
			defer wg.Done()
			errs[i] = scanInbox(ctx, inboxCfg, cfg.OwnAddresses(), brokerDB, store, days, watch)
		}(i, inboxCfg)
	}
	wg.Wait()

	return errors.Join(errs...)
}

// scanTimeout bounds one inbox's connect and scan, so a hung server cannot
// hold the `delistd auto` cycle lock.
const scanTimeout = 5 * time.Minute

// scanInbox classifies and stores one inbox's broker replies, and with --watch
// keeps watching until ctx ends.
func scanInbox(ctx context.Context, inboxCfg config.InboxConfig, own []string, brokerDB *broker.BrokerDatabase, store *history.Store, days int, watch bool) error {
	monitor := inbox.NewMonitor(inboxCfg, brokerDB.Brokers, own...)
	if !watch {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, scanTimeout)
		defer cancel()
	}

	if err := monitor.Connect(ctx); err != nil {
		return fmt.Errorf("failed to connect to inbox %s: %w", inboxCfg.Email, err)
	}
	defer func() { _ = monitor.Disconnect() }()

	fmt.Printf("📬 Monitoring %s for broker responses (last %d days)...\n\n", inboxCfg.Email, days)

	res, err := monitor.ScanAndStore(ctx, store, inbox.ScanOptions{Days: days})
	if err != nil {
		return err
	}
	fmt.Printf("Found %d emails from data brokers in %s, %d new\n\n", res.Summary.Total, inboxCfg.Email, len(res.New))
	for _, r := range res.New {
		printClassifiedResponse(r)
	}
	if res.Archived > 0 {
		fmt.Printf("📁 Archived %d emails to '%s'\n", res.Archived, inboxCfg.ArchiveFolder)
	}

	if res.AccountReplies > 0 {
		fmt.Printf("📨 %d new reply(ies) to account deletion emails; see `delistd social --mine`\n", res.AccountReplies)
	}

	summary := res.Summary
	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("📊 Summary for %s:\n", inboxCfg.Email)
	fmt.Printf("  Total responses:     %d\n", summary.Total)
	fmt.Printf("  ✅ Success:          %d\n", summary.Success)
	fmt.Printf("  ℹ️  No data held:     %d\n", summary.NoData)
	fmt.Printf("  📝 Form required:    %d\n", summary.FormRequired)
	fmt.Printf("  🔗 Confirm required: %d\n", summary.ConfirmRequired)
	fmt.Printf("  ❌ Rejected:         %d\n", summary.Rejected)
	fmt.Printf("  ⏳ Pending:          %d\n", summary.Pending)
	fmt.Printf("  ❓ Unknown:          %d\n", summary.Unknown)
	fmt.Printf("  👁️  Need review:      %d\n", summary.NeedReview)

	if !watch {
		return nil
	}

	fmt.Println()
	fmt.Printf("👀 Watching %s for new emails... (Ctrl+C to stop)\n", inboxCfg.Email)
	err = monitor.WatchForNewEmails(ctx, func(email inbox.Email) {
		fmt.Println()
		fmt.Printf("📨 New email from %s (%s)\n", email.BrokerName, email.From)
		classified, _, err := inbox.RecordReply(store, &email, false)
		if err != nil {
			fmt.Printf("⚠️  Failed to store response: %v\n", err)
		}
		printClassifiedResponse(classified)
	})
	if err != nil && err != context.Canceled {
		return fmt.Errorf("watch error on %s: %w", inboxCfg.Email, err)
	}
	return nil
}

func printClassifiedResponse(r inbox.ClassifiedResponse) {
	var icon string
	switch r.Type {
	case inbox.ResponseSuccess, inbox.ResponseNoData:
		icon = "✅"
	case inbox.ResponseFormRequired:
		icon = "📝"
	case inbox.ResponseConfirmationRequired:
		icon = "🔗"
	case inbox.ResponseRejected:
		icon = "❌"
	case inbox.ResponsePending:
		icon = "⏳"
	default:
		icon = "❓"
	}

	fmt.Printf("%s %s - %s\n", icon, r.Email.BrokerName, r.Type)
	fmt.Printf("   Subject: %s\n", r.Email.Subject)

	if r.FormURL != "" {
		fmt.Printf("   📝 Form URL: %s\n", r.FormURL)
	}
	if r.ConfirmURL != "" {
		fmt.Printf("   🔗 Confirm URL: %s\n", r.ConfirmURL)
	}
	if r.NeedsReview {
		fmt.Printf("   ⚠️  Confidence: %.0f%% - manual review recommended\n", r.Confidence*100)
		if why := history.HeldText(r.HeldReason); why != "" {
			fmt.Printf("   Sender not verified: %s\n", why)
		}
	}
}

// runReclassify is the CLI twin of the web UI's Reclassify button.
func runReclassify() error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sum, err := reclassify.Run(ctx, store, cfg.ConfiguredInboxes(), brokerDB.Brokers, cfg.OwnAddresses()...)
	if err != nil {
		return err
	}
	if sum.Total == 0 {
		fmt.Println("No responses to reclassify.")
		return nil
	}
	fmt.Printf("🔁 Reclassified %d saved replies (%d updated, %d unchanged", sum.Total, sum.Updated, sum.Unchanged)
	if sum.BodiesUpdated > 0 {
		fmt.Printf(", %d message bodies filled in from your inbox", sum.BodiesUpdated)
	}
	fmt.Println(")")
	fmt.Printf("   Success: %d  Form required: %d  Confirm required: %d  Pending: %d  Rejected: %d  No data held: %d  Unknown: %d\n",
		sum.Success, sum.FormRequired, sum.ConfirmRequired, sum.Pending, sum.Rejected, sum.NoData, sum.Unknown)
	return nil
}
