// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

// statusCmd is the pre-3.9 name of `pipeline` totals plus `pipeline requests`.
func statusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show removal request history and statistics",
		Long:  "Display recent removal requests and overall statistics.",
	}
	limit := requestLimitFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return withProfileStore(func(cfg *config.Config, profileID string, store *history.Store) error {
			fmt.Println("📊 Delistd Statistics")
			printProfileHeader(cfg, profileID)
			if err := printRequestTotals(store, profileID); err != nil {
				return err
			}
			return printRecentRequests(store, profileID, *limit)
		})
	}
	return cmd
}

func pipelineRequestsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "requests",
		Short: "List the most recent removal requests",
		Args:  cobra.NoArgs,
	}
	limit := requestLimitFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
			return printRecentRequests(store, profileID, *limit)
		})
	}
	return cmd
}

func requestLimitFlag(cmd *cobra.Command) *int {
	return cmd.Flags().Int("limit", 20, "Number of recent requests to show")
}

func printProfileHeader(cfg *config.Config, profileID string) {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if len(cfg.GetProfiles()) > 1 {
		fmt.Printf("👤 Profile: %s\n", profileID)
	}
	fmt.Println()
}

func printRequestTotals(store *history.Store, profileID string) error {
	total, sent, failed, err := store.GetStats(profileID)
	if err != nil {
		return fmt.Errorf("failed to get stats: %w", err)
	}
	monthlySent, monthlyFailed, err := store.GetMonthlyStats(profileID)
	if err != nil {
		return fmt.Errorf("failed to get monthly stats: %w", err)
	}

	fmt.Println("All Time:")
	fmt.Printf("  Total requests: %d\n", total)
	fmt.Printf("  Sent: %d\n", sent)
	fmt.Printf("  Failed: %d\n", failed)
	fmt.Println()
	fmt.Println("This Month:")
	fmt.Printf("  Sent: %d\n", monthlySent)
	fmt.Printf("  Failed: %d\n", monthlyFailed)
	fmt.Println()
	return nil
}

func printRecentRequests(store *history.Store, profileID string, limit int) error {
	records, err := store.GetRecentRequests(profileID, limit)
	if err != nil {
		return fmt.Errorf("failed to get recent requests: %w", err)
	}
	if len(records) == 0 {
		fmt.Println("No removal requests yet.")
		return nil
	}

	fmt.Printf("📜 Recent Requests (last %d)\n", limit)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	for _, r := range records {
		status := "✅"
		switch r.Status {
		case history.StatusFailed:
			status = "❌"
		case history.StatusUnconfirmed:
			status = "❓"
		}
		method := ""
		if r.SentMethod == "manual" {
			method = ", manual"
		}
		fmt.Printf("%s %s - %s (%s%s)\n",
			status,
			r.SentAt.Format("2006-01-02 15:04"),
			r.BrokerName,
			r.Template,
			method,
		)
		if r.Error != "" {
			fmt.Printf("   Error: %s\n", r.Error)
		}
	}

	return nil
}
