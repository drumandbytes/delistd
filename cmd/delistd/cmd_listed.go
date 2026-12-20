// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

// checkCategories are the brokers that have a person-name search page.
var checkCategories = []string{"people-search", "background-check"}

type listedEntry struct {
	BrokerID      string     `json:"broker_id"`
	Name          string     `json:"name"`
	Link          string     `json:"link"`
	LinkKind      string     `json:"link_kind"` // search: filled search page; website: the broker's site, search by hand
	LastCheck     string     `json:"last_check,omitempty"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	Note          string     `json:"note,omitempty"`
}

func listedCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "listed",
		Short: "Check whether brokers still list you (you search in your own browser)",
		Long: `Lists the people-search and background-check brokers this profile has already
contacted, each with a link to open in your own browser: the broker's name-search
page filled with your name where Delistd knows the pattern, otherwise the broker's
website. Delistd never opens the link or contacts the broker itself.

The link contains your name, so it stays in your terminal scrollback, and
searching a broker's site tells that broker you looked. Record what you saw with
'delistd listed mark'. A "listed" mark flags the broker and shortens its resend
wait to 31 days (the pipeline status stays what the broker answered); nothing is
sent until you run 'delistd send'. Marks are kept in history.db and included in
'delistd export --format json'; remove them with 'delistd history clear --what listing_checks'.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "text" && format != "json" {
				return fmt.Errorf("unknown --format %q (want text or json)", format)
			}
			return runListed(cmd.OutOrStdout(), format)
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	cmd.AddCommand(listedMarkCmd())
	return cmd
}

func runListed(w io.Writer, format string) error {
	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	np, err := resolveProfile(cfg)
	if err != nil {
		return err
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = store.Close() }()
	statuses, err := store.GetAllBrokerStatuses(np.ID)
	if err != nil {
		return err
	}
	latest, err := store.LatestListingChecks(np.ID)
	if err != nil {
		return err
	}

	p := np.Profile
	fields := broker.SearchFields{First: p.FirstName, Last: p.LastName, City: p.City, State: p.State, Country: p.Country}
	entries := []listedEntry{}
	for _, b := range brokerDB.Brokers {
		if _, contacted := statuses[b.ID]; !contacted || !slices.Contains(checkCategories, b.Category) {
			continue
		}
		e := listedEntry{BrokerID: b.ID, Name: b.Name, Link: b.Website, LinkKind: "website"}
		if l, ok := b.SearchLink(fields); ok {
			e.Link, e.LinkKind = l, "search"
		}
		if c, ok := latest[b.ID]; ok {
			at := c.CheckedAt
			e.LastCheck, e.LastCheckedAt, e.Note = c.Result, &at, c.Note
		}
		entries = append(entries, e)
	}

	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(entries)
	}
	if len(entries) == 0 {
		_, _ = fmt.Fprintln(w, "No people-search or background-check broker contacted yet for this profile.")
		return nil
	}
	for _, e := range entries {
		line := fmt.Sprintf("%-28s %s", e.BrokerID, e.Link)
		if e.LinkKind == "website" {
			line += "  (site only: search by hand)"
		}
		if e.LastCheck != "" {
			line += fmt.Sprintf("  [%s %s]", e.LastCheck, e.LastCheckedAt.Local().Format("2006-01-02"))
		}
		_, _ = fmt.Fprintln(w, line)
	}
	return nil
}

func listedMarkCmd() *cobra.Command {
	var listed, notFound, unsure bool
	var note string
	cmd := &cobra.Command{
		Use:   "mark <broker-id> --listed|--not-found|--unsure [--note text]",
		Short: "Record what you saw when you searched a broker yourself",
		Long: `Appends your observation to the log for a broker this profile has contacted.
A note (up to 200 characters) is optional, kept only in history.db and your export;
do not put anything in it you would not want in an evidence file.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var result string
			for _, c := range []struct {
				on  bool
				val string
			}{{listed, history.CheckListed}, {notFound, history.CheckNotFound}, {unsure, history.CheckUnsure}} {
				if c.on {
					if result != "" {
						return fmt.Errorf("give only one of --listed, --not-found, --unsure")
					}
					result = c.val
				}
			}
			if result == "" {
				return fmt.Errorf("give one of --listed, --not-found, --unsure")
			}
			return withProfileStore(func(cfg *config.Config, profileID string, store *history.Store) error {
				brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
				if err != nil {
					return fmt.Errorf("failed to load brokers: %w", err)
				}
				b := brokerDB.FindByID(args[0])
				if b == nil {
					return fmt.Errorf("no broker %q", args[0])
				}
				st, err := store.GetBrokerStatus(profileID, b.ID)
				if err != nil {
					return err
				}
				if st.TotalSent == 0 {
					return fmt.Errorf("%s was never contacted for this profile; checks are only for brokers you wrote to", b.ID)
				}
				if err := store.AddListingCheck(profileID, b.ID, result, strings.TrimSpace(note)); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", b.Name, result)
				return nil
			})
		},
	}
	cmd.Flags().BoolVar(&listed, "listed", false, "you found yourself listed (shortens the resend wait to 31 days)")
	cmd.Flags().BoolVar(&notFound, "not-found", false, "you did not find yourself")
	cmd.Flags().BoolVar(&unsure, "unsure", false, "you could not tell")
	cmd.Flags().StringVar(&note, "note", "", "optional note, up to 200 characters")
	return cmd
}
