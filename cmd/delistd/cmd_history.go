// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

// historyCmd is Settings > Danger Zone: deleting records of what was sent. The
// broker list, config and inbox-classified replies are never touched.
func historyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Delete send history (the web UI's Danger Zone)",
		Long:  "Delete records from this profile's history. Nothing is deleted without confirmation; --yes skips the question for scripts.",
	}
	var yes bool
	failed := &cobra.Command{
		Use:   "delete-failed",
		Short: "Delete the records of sends that failed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				if !confirmDelete(yes, "Delete this profile's failed send records?") {
					fmt.Println("Nothing deleted.")
					return nil
				}
				n, err := store.DeleteByStatus(profileID, history.StatusFailed)
				if err != nil {
					return err
				}
				fmt.Printf("Deleted %d failed record(s)\n", n)
				return nil
			})
		},
	}
	var what []string
	clearCmd := &cobra.Command{
		Use:   "clear",
		Short: "Delete send history and/or the account checklist marks",
		Long: `Delete this profile's send history (--what requests, the default) and/or its
account checklist marks (--what accounts) and/or its "still listed?" checks
(--what listing_checks). Deleting history means every broker
looks unsent again, so 'delistd send' will mail them all.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, w := range what {
				if w != "requests" && w != "accounts" && w != "listing_checks" {
					return fmt.Errorf("--what takes requests, accounts and/or listing_checks, not %q", w)
				}
			}
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				if !confirmDelete(yes, "Delete this profile's "+strings.Join(what, " and ")+" data? This cannot be undone.") {
					fmt.Println("Nothing deleted.")
					return nil
				}
				if slices.Contains(what, "requests") {
					n, err := store.DeleteAllHistory(profileID)
					if err != nil {
						return err
					}
					fmt.Printf("Deleted %d history record(s)\n", n)
				}
				if slices.Contains(what, "accounts") {
					n, err := store.DeleteAccountMarks(profileID)
					if err != nil {
						return err
					}
					fmt.Printf("Deleted %d account mark(s)\n", n)
				}
				if slices.Contains(what, "listing_checks") {
					n, err := store.DeleteListingChecks(profileID)
					if err != nil {
						return err
					}
					fmt.Printf("Deleted %d listing check(s)\n", n)
				}
				return nil
			})
		},
	}
	clearCmd.Flags().StringSliceVar(&what, "what", []string{"requests"}, "what to delete: requests, accounts, listing_checks (comma separated)")
	cmd.PersistentFlags().BoolVar(&yes, "yes", false, "do not ask for confirmation")
	cmd.AddCommand(failed, clearCmd)
	return cmd
}

func confirmDelete(yes bool, question string) bool {
	if yes {
		return true
	}
	fmt.Print(question + " [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(line), "y") || strings.EqualFold(strings.TrimSpace(line), "yes")
}
