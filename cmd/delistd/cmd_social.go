// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/accountmail"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
	"github.com/spf13/cobra"
)

func socialCmd() *cobra.Command {
	var categories []string
	var countryFlag string
	var all, mine bool
	var mark, login string
	var writeEmail, send, sent bool
	cmd := &cobra.Command{
		Use:   "social [platform]",
		Short: "The accounts you delete yourself (account deletion checklist)",
		Long: "Social media, shopping, dating and many other services don't take removal emails: you delete the account, or ask for your data to be deleted, " +
			"in their own settings or forms. With no argument this lists the platforms in the checklist; with a platform id or name it shows " +
			"the steps and links for that platform, in the order to do them.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, prefs := socialSettings(); !prefs.On() {
				fmt.Println("The account checklist is turned off. Turn it back on in the web UI (Settings, Account Checklist) or set social.enabled: true in config.yaml.")
				return nil
			}
			if writeEmail || login != "" {
				if len(args) != 1 {
					return fmt.Errorf("--email and --login need one platform: delistd social <platform> --email")
				}
				return runSocialEmail(cmd, args[0], login, send, sent)
			}
			if mark != "" || mine {
				return runSocialMarks(args, mark, mine)
			}
			code := ""
			if countryFlag != "" {
				c, ok := country.Code(countryFlag)
				if !ok {
					return fmt.Errorf("unknown country %q (use a name or an ISO code such as DE)", countryFlag)
				}
				code = c
			}
			if len(args) == 1 {
				return runSocialFind(args[0], code)
			}
			if !all && len(categories) == 0 {
				// The summary adapts to the profile's country when --country is absent.
				cfgCode, prefs := socialSettings()
				if code == "" {
					code = cfgCode
				}
				return runSocialSummary(code, prefs)
			}
			return runSocialList(categories, code)
		},
	}
	cmd.Flags().StringSliceVar(&categories, "category", nil, "Only list platforms in these categories ("+strings.Join(social.Categories, ", ")+")")
	cmd.Flags().BoolVar(&all, "all", false, "List every platform instead of the category summary")
	cmd.Flags().BoolVar(&mine, "mine", false, "List the accounts you marked, with their status (per profile)")
	cmd.Flags().StringVar(&mark, "mark", "", "Mark a platform for this profile: have (I have an account), deleted, or clear")
	cmd.Flags().BoolVar(&writeEmail, "email", false, "For a service that takes deletion requests by email: show the draft (needs social.email: true and an account marked as had)")
	cmd.Flags().StringVar(&login, "login", "", "Save the email or username the account was made with, used in the draft")
	cmd.Flags().BoolVar(&send, "send", false, "With --email: send the draft after asking you to confirm")
	cmd.Flags().BoolVar(&sent, "sent", false, "With --email: record an email you sent yourself (manual mode)")
	cmd.Flags().StringVar(&countryFlag, "country", "", "Put the platforms that apply in this country (name or ISO code) first; the rest follow, marked with their countries")
	return cmd
}

// socialSettings returns the active profile's country ("" if none can be picked) and the saved
// checklist prefs (all categories without a config).
func socialSettings() (string, config.SocialPrefs) {
	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return "", config.SocialPrefs{}
	}
	p, err := resolveProfile(cfg)
	if err != nil {
		return "", cfg.Social
	}
	return p.Country, cfg.Social
}

// runSocialSummary is the default view: the whole list is too long to read, so
// show the categories and how to narrow down.
func runSocialSummary(code string, prefs config.SocialPrefs) error {
	list, elsewhere := social.Partition(code)
	if len(list) == 0 {
		return fmt.Errorf("the checklist has no platforms for %s", code)
	}
	var hidden []string
	list = slices.DeleteFunc(list, func(p social.Platform) bool {
		if prefs.ShowsCategory(p.Category) {
			return false
		}
		if !slices.Contains(hidden, p.Category) {
			hidden = append(hidden, p.Category)
		}
		return true
	})
	if len(list) == 0 {
		return fmt.Errorf("your saved categories (%s) match nothing here; --all lists everything", strings.Join(prefs.Categories, ", "))
	}
	scope := ""
	if code != "" {
		scope = " for " + code
	}
	fmt.Printf("Account deletion checklist (%d platforms%s)\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n", len(list), scope)
	for _, c := range social.CategoryCounts(list) {
		fmt.Printf("  %-12s %d\n", c.Category, c.Count)
	}
	if pop := popularNames(list, code); len(pop) > 0 {
		where := "everywhere"
		if code != "" {
			where = "in " + code
		}
		fmt.Printf("\nPopular %s:\n", where)
		for _, c := range social.Categories {
			if names := pop[c]; len(names) > 0 {
				fmt.Printf("  %-12s %s\n", c, strings.Join(names, ", "))
			}
		}
	}
	if len(elsewhere) > 0 {
		fmt.Printf("\n%d more are tied to other countries; --all lists them after the ones for %s.\n", len(elsewhere), code)
	}
	if len(hidden) > 0 {
		slices.Sort(hidden)
		fmt.Printf("\nHidden by your category setting: %s. --all or --category shows them.\n", strings.Join(hidden, ", "))
	}
	fmt.Println("\nFind one:    delistd social <name>        e.g. delistd social spotify")
	fmt.Println("Browse:      delistd social --category <category>")
	fmt.Println("Everything:  delistd social --all")
	return nil
}

// popularNames groups the names of the platforms popular for a country by category.
func popularNames(list []social.Platform, code string) map[string][]string {
	out := map[string][]string{}
	for _, p := range list {
		if p.PopularFor(code) {
			out[p.Category] = append(out[p.Category], p.Name)
		}
	}
	return out
}

// runSocialFind shows a platform by exact id or name, or searches: one hit
// shows it, several list their ids.
func runSocialFind(q, code string) error {
	if _, ok := social.ByID(q); ok {
		return runSocialShow(q, code)
	}
	here, elsewhere := social.Partition(code)
	hits, other := social.Search(here, q), social.Search(elsewhere, q)
	if len(hits)+len(other) == 0 {
		return fmt.Errorf("no platform matches %q (run `delistd social` to browse the categories)", q)
	}
	if len(hits)+len(other) == 1 {
		id := append(hits, other...)[0].ID
		return runSocialShow(id, code)
	}
	fmt.Printf("%d platforms match %q\n", len(hits)+len(other), q)
	for _, p := range hits {
		fmt.Printf("  %-32s %s (%s)\n", p.ID, p.Name, p.Category)
	}
	if len(other) > 0 {
		fmt.Printf("\nTied to other countries:\n")
		for _, p := range other {
			fmt.Printf("  %-32s %s (%s, %s)\n", p.ID, p.Name, p.Category, strings.Join(p.Countries, " "))
		}
	}
	fmt.Println("\nShow one with `delistd social <id>`.")
	return nil
}

func runSocialList(categories []string, code string) error {
	here, elsewhere := social.Partition(code)
	total := len(here) + len(elsewhere)
	pick := func(list []social.Platform) []social.Platform {
		return slices.DeleteFunc(slices.Clone(list), func(p social.Platform) bool {
			return len(categories) > 0 && !slices.ContainsFunc(categories, func(c string) bool { return strings.EqualFold(c, p.Category) })
		})
	}
	here, elsewhere = pick(here), pick(elsewhere)
	if len(here)+len(elsewhere) == 0 {
		return fmt.Errorf("no platforms match (categories: %s)", strings.Join(social.Categories, ", "))
	}
	fmt.Printf("Account deletion checklist (%d platforms)\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n", total)
	show := func(list []social.Platform, tied bool) {
		for _, p := range list {
			where := ""
			if tied {
				where = ", " + strings.Join(p.Countries, " ")
			}
			fmt.Printf("\n%s [%s] (%s%s)\n", p.Name, p.ID, p.Category, where)
			for _, s := range p.Steps() {
				fmt.Printf("  %-10s %s\n", s.Kind, s.URL)
			}
		}
	}
	show(here, false)
	if len(elsewhere) > 0 {
		fmt.Print("\n--- Tied to other countries (probably not yours) ---\n")
		show(elsewhere, true)
	}
	fmt.Println("\nThese pages change often; `delistd social <platform>` shows the notes and when each was last checked.")
	return nil
}

func runSocialShow(q, code string) error {
	p, ok := social.ByID(q)
	if !ok {
		return fmt.Errorf("no platform %q in the checklist (run `delistd social` to list them)", q)
	}
	all := p
	tied := ""
	if p, ok = p.For(code); !ok {
		_, elsewhere := social.Partition(code)
		for _, e := range elsewhere {
			if e.ID == all.ID {
				p = e
			}
		}
		tied = strings.Join(p.Countries, ", ")
	}
	fmt.Printf("%s [%s]\n", p.Name, p.ID)
	if tied != "" {
		fmt.Printf("  Tied to %s, not %s; the route below is for those countries.\n", tied, code)
	}
	if code == "" && len(all.Regions) > 0 {
		fmt.Println("  Routes differ by country; add --country <code> to see one.")
		for _, r := range all.Regions {
			fmt.Printf("  %s\n", strings.Join(r.Countries, ", "))
		}
	}
	steps := p.Steps()
	for i, s := range steps {
		fmt.Printf("  %d. %s\n     %s\n", i+1, s.Label, s.URL)
	}
	if p.Notes != "" {
		fmt.Printf("\n%s\n", p.Notes)
	}
	fmt.Printf("\nChecked %s from: %s\n", p.Researched, strings.Join(p.Sources, ", "))
	return nil
}

// runSocialMarks is `--mark` (set one platform's status) and `--mine` (list
// the marked ones) for the profile the global --profile resolves to.
func runSocialMarks(args []string, mark string, mine bool) error {
	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return err
	}
	p, err := resolveProfile(cfg)
	if err != nil {
		return err
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	if mark != "" {
		if len(args) != 1 {
			return fmt.Errorf("--mark needs one platform: delistd social <platform> --mark have|deleted|clear")
		}
		pl, ok := social.ByID(args[0])
		if !ok {
			return fmt.Errorf("no platform %q in the checklist", args[0])
		}
		status := mark
		switch mark {
		case "clear":
			status = ""
		case history.AccountHave, history.AccountDeleted:
		default:
			return fmt.Errorf("--mark takes have, deleted or clear, not %q", mark)
		}
		if err := store.SetAccountMark(p.ID, pl.ID, status); err != nil {
			return err
		}
		if status == "" {
			status = "cleared"
		}
		fmt.Printf("%s: %s\n", pl.Name, status)
		if !mine {
			return nil
		}
	}

	marks, err := store.AccountMarks(p.ID)
	if err != nil {
		return err
	}
	reqs, _ := store.SentAccountRequests(p.ID)
	var n int
	for _, pl := range social.All() {
		if st := marks[pl.ID]; st != "" {
			if n == 0 {
				fmt.Printf("Accounts marked for profile %s\n", p.ID)
			}
			n++
			line := fmt.Sprintf("  %-32s %-8s %s", pl.ID, st, pl.Name)
			if r, ok := reqs[pl.ID]; ok {
				if r.ReplyType == "" && r.Status == string(history.StatusUnconfirmed) {
					line += "  (email " + r.SentAt.Format("2 Jan") + " may have been sent, check your Sent folder)"
				} else if r.ReplyType == "" {
					line += "  (emailed " + r.SentAt.Format("2 Jan") + ", waiting for a reply)"
				} else {
					line += "  (reply: " + r.ReplyType + ")"
				}
			}
			fmt.Println(line)
		}
	}
	if n == 0 {
		fmt.Println("No accounts marked yet. Mark one with `delistd social <platform> --mark have`.")
	}
	return nil
}

// runSocialEmail shows the deletion email for a service that takes requests
// by email and, with --send, sends it after you confirm. Only this command
// sends: automation never does.
func runSocialEmail(cmd *cobra.Command, id, login string, send, sent bool) error {
	path := resolveConfigPath()
	cfg, err := config.LoadWithoutPasswords(path)
	if err == nil && send {
		cfg, err = config.Load(path) // the SMTP password is only needed to send
	}
	if err != nil {
		return err
	}
	np, err := resolveProfile(cfg)
	if err != nil {
		return err
	}
	store, err := openHistoryStore(history.DBPathFor(path))
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	pl, ok := social.ByID(id)
	if !ok {
		return fmt.Errorf("no platform %q in the checklist", id)
	}
	if login != "" {
		if err := store.SetAccountLogin(np.ID, pl.ID, login); err != nil {
			return err
		}
		fmt.Printf("Saved the login for %s.\n", pl.Name)
	}
	p, err := accountmail.Check(cfg, store, np, pl.ID)
	if err != nil {
		return err
	}
	logins, _ := store.AccountLogins(np.ID)
	draft, err := social.NewDraft(p, accountmail.Person(np, logins[p.ID]))
	if err != nil {
		return err
	}
	from := cfg.EmailForProfile(np)
	fmt.Printf("To:      %s\nFrom:    %s\nSubject: %s\n\n%s\n", draft.To, from.From, draft.Subject, draft.Body)
	if len(draft.Missing) > 0 {
		fmt.Printf("Missing: %s. Add it with --login, or edit the message in your mail app.\n", strings.Join(draft.Missing, ", "))
	}

	manual := cfg.IsManualSend() || !from.Configured()
	switch {
	case sent:
		if _, err := accountmail.MarkSent(cfg, store, np, p, draft.Subject, draft.Body); err != nil {
			return err
		}
		fmt.Println("Recorded as sent.")
	case !send:
		if manual {
			fmt.Println("Send it from your mail app, then run again with --sent to record it.")
		} else {
			fmt.Println("Nothing sent. Add --send to send it.")
		}
	case manual:
		return fmt.Errorf("no sending account is set up (or send_mode is manual): send it from your mail app, then run again with --sent")
	case len(draft.Missing) > 0:
		return fmt.Errorf("not sending with details missing; add them with --login")
	default:
		fmt.Printf("Send this to %s? [y/N] ", draft.To)
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
			fmt.Println("Not sent.")
			return nil
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
		defer cancel()
		if rec, err := accountmail.Send(ctx, cfg, store, email.NewSMTPSender(from.SMTP, from.From), np, p, draft.Subject, draft.Body); errors.Is(err, email.ErrSentNotRecorded) {
			went := "sent"
			if rec.Status == string(history.StatusUnconfirmed) {
				went = "it may have been sent"
			}
			fmt.Fprintf(os.Stderr, "Warning: %s. The history could not be saved; do not send it again.\n", went)
			return nil
		} else if err != nil {
			return err
		}
		fmt.Println("Sent. Replies are picked up by `delistd monitor` (or a scan in the web UI).")
	}
	return nil
}
