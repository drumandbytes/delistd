// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

func pipelineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:        "pipeline",
		SuggestFor: []string{"status"}, // names until 4.0
		Short:      "Show pipeline status and statistics",
		Long:       "Show how many requests were sent, the stage each broker is at, how replies were classified and what needs you.",
		RunE: func(cmd *cobra.Command, args []string) error {
			printListNotice()
			return withProfileStore(runPipelineStatus)
		},
	}

	cmd.AddCommand(pipelineActionCmds()...)
	return cmd
}

func runPipelineStatus(cfg *config.Config, profileID string, store *history.Store) error {
	fmt.Println("🔄 Pipeline Status")
	printProfileHeader(cfg, profileID)
	if err := printRequestTotals(store, profileID); err != nil {
		return err
	}

	pipelineStats, err := store.GetPipelineStats(profileID)
	if err != nil {
		return fmt.Errorf("failed to get pipeline stats: %w", err)
	}

	fmt.Println("📊 Pipeline Stage Breakdown:")
	fmt.Printf("  📧 Email sent:            %d\n", pipelineStats[history.PipelineEmailSent])
	if n := pipelineStats[history.PipelineUnconfirmed]; n > 0 {
		fmt.Printf("  ❓ May have been sent:     %d\n", n)
	}
	fmt.Printf("  ⏳ Awaiting response:     %d\n", pipelineStats[history.PipelineAwaitingResponse])
	fmt.Printf("  📝 Form required:         %d\n", pipelineStats[history.PipelineFormRequired])
	fmt.Printf("  ✏️  Form filled:           %d\n", pipelineStats[history.PipelineFormFilled])
	fmt.Printf("  🤖 Awaiting CAPTCHA:      %d\n", pipelineStats[history.PipelineAwaitingCaptcha])
	fmt.Printf("  ✅ CAPTCHA solved:        %d\n", pipelineStats[history.PipelineCaptchaSolved])
	fmt.Printf("  🔗 Awaiting confirmation: %d\n", pipelineStats[history.PipelineAwaitingConfirmation])
	fmt.Printf("  ✅ Confirmed:             %d\n", pipelineStats[history.PipelineConfirmed])
	fmt.Printf("  ℹ️  No data held:          %d\n", pipelineStats[history.PipelineNoData])
	fmt.Printf("  ❌ Rejected:              %d\n", pipelineStats[history.PipelineRejected])
	fmt.Printf("  💥 Failed:                %d\n", pipelineStats[history.PipelineFailed])

	responseStats, err := store.GetResponseStats(profileID)
	if err != nil {
		fmt.Printf("\n⚠️  Could not get response stats: %v\n", err)
	} else if len(responseStats) > 0 {
		fmt.Println()
		fmt.Println("📬 Response Classification:")
		for responseType, count := range responseStats {
			fmt.Printf("  %s: %d\n", responseType, count)
		}
	}

	pending, completed, skipped, err := store.GetPendingTaskStats(profileID)
	if err != nil {
		fmt.Printf("\n⚠️  Could not get task stats: %v\n", err)
	} else if pending+completed+skipped > 0 {
		fmt.Println()
		fmt.Println("📋 Pending Tasks:")
		fmt.Printf("  ⏳ Pending:   %d\n", pending)
		fmt.Printf("  ✅ Completed: %d\n", completed)
		fmt.Printf("  ⏭️  Skipped:   %d\n", skipped)
	}

	tasks, err := store.GetPendingTasks(profileID, "", "pending")
	if err == nil && len(tasks) > 0 {
		fmt.Println()
		fmt.Println("🎯 Action Required:")
		for _, task := range tasks {
			fmt.Printf("  • %s [%s] - %s\n", task.BrokerName, task.TaskType, task.FormURL)
		}
	}

	return nil
}
