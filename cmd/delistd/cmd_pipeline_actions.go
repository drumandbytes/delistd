// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

// withProfileStore runs fn against the active profile's history, the way every
// `pipeline` action works: same config, profile and database as the web UI.
func withProfileStore(fn func(cfg *config.Config, profileID string, store *history.Store) error) error {
	cfg, err := config.LoadWithoutPasswords(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	profile, err := resolveProfile(cfg)
	if err != nil {
		return err
	}
	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = store.Close() }()
	return fn(cfg, profile.ID, store)
}

func parseID(s, what string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%q is not a %s id (a number)", s, what)
	}
	return id, nil
}

// pipelineActionCmds are the web UI's Action Needed page and reply review, as commands.
func pipelineActionCmds() []*cobra.Command {
	return []*cobra.Command{pipelineRequestsCmd(), pipelineRepliesCmd(), pipelineReviewCmd(), pipelineReplyAdIDCmd(), pipelineRefuseIDCmd(), pipelineTasksCmd(), pipelineTaskCmd(), pipelineFormCmd()}
}

func pipelineRepliesCmd() *cobra.Command {
	var (
		replyType   string
		needsReview bool
		search      string
		limit       int
	)
	cmd := &cobra.Command{
		Use:   "replies",
		Short: "List stored broker replies (the web UI's pipeline page)",
		Long: `List the broker replies the inbox scan stored, newest first, with the id
'pipeline review' takes. --needs-review shows only the replies held back for
you: unverified senders and low-confidence classifications.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				rows, total, err := store.QueryBrokerResponses(profileID, history.ResponseQuery{Type: replyType, NeedsReview: needsReview, Search: search, Limit: limit})
				if err != nil {
					return fmt.Errorf("failed to load replies: %w", err)
				}
				if len(rows) == 0 {
					fmt.Println("No replies match.")
					return nil
				}
				for _, r := range rows {
					flag := ""
					switch {
					case r.NeedsReview || r.Unverified:
						flag = "  [needs review]"
					case r.Reviewed:
						flag = "  [reviewed]"
					}
					if r.AsksAdID {
						flag += "  [asks for an advertising ID]"
					}
					if r.AsksIDDoc {
						flag += "  [asks for an ID document]"
					}
					fmt.Printf("#%-5d %-26s %-22s %s%s\n", r.ID, r.BrokerName, r.ResponseType, r.ReceivedAt.Format("2006-01-02"), flag)
					if r.EmailSubject != "" {
						fmt.Printf("       %s\n", r.EmailSubject)
					}
					if why := history.HeldText(r.HeldReason); r.Unverified && why != "" {
						fmt.Printf("       Sender not verified: %s\n", why)
					}
				}
				if total > len(rows) {
					fmt.Printf("\nShowing %d of %d. Raise --limit to see more.\n", len(rows), total)
				}
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&replyType, "type", "", "only this reply type (success, no_data_held, form_required, confirmation_required, rejected, bounced, unknown ...)")
	cmd.Flags().BoolVar(&needsReview, "needs-review", false, "only replies held for your review")
	cmd.Flags().StringVar(&search, "search", "", "only replies whose broker or subject contains this text")
	cmd.Flags().IntVar(&limit, "limit", 50, "most replies to list")
	return cmd
}

func pipelineReviewCmd() *cobra.Command {
	var replyType string
	cmd := &cobra.Command{
		Use:   "review <reply-id>",
		Short: "Accept a held reply, or set its type",
		Long: `Accept the reply as classified (clears its review flags; a success or "no
data held" reply then takes effect), or with --type decide what it is yourself.
The type is stored with full confidence, a rescan leaves it alone, and the
broker's request moves to the matching stage.

Types you can set: ` + strings.Join(history.ManualReplyTypes(), ", ") + `.

Find the id with 'delistd pipeline replies --needs-review'.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0], "reply")
			if err != nil {
				return err
			}
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				if replyType == "" {
					err = store.MarkBrokerResponseReviewed(id, profileID)
				} else {
					err = store.SetBrokerResponseType(id, profileID, replyType)
				}
				switch {
				case errors.Is(err, sql.ErrNoRows):
					return fmt.Errorf("no reply #%d for this profile", id)
				case errors.Is(err, history.ErrBadReplyType):
					return fmt.Errorf("--type must be one of: %s", strings.Join(history.ManualReplyTypes(), ", "))
				case err != nil:
					return err
				}
				if replyType == "" {
					fmt.Printf("✅ Reply #%d marked reviewed\n", id)
				} else {
					fmt.Printf("✅ Reply #%d set to %s\n", id, replyType)
				}
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&replyType, "type", "", "set the reply's type instead of accepting the classification")
	return cmd
}

func pipelineTasksCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "tasks",
		Short: "List what needs you: forms to fill, links to confirm, tasks, replies to review (the web UI's Action Needed page)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				items, err := store.GetActionItems(profileID)
				if err != nil {
					return fmt.Errorf("failed to load action items: %w", err)
				}
				if items.Total() == 0 {
					fmt.Println("Nothing needs you right now.")
				}
				if len(items.Forms) > 0 {
					fmt.Println("📝 Forms to fill (finish with `delistd pipeline form <broker-id> complete|skip`):")
					for _, f := range items.Forms {
						fmt.Printf("  %-24s %s\n", f.BrokerID, f.FormURL)
					}
				}
				if len(items.Confirms) > 0 {
					fmt.Println("🔗 Links to confirm (open one with `delistd confirm --broker <broker-id>`, or finish with `delistd pipeline form <broker-id> complete|skip`):")
					for _, r := range items.Confirms {
						fmt.Printf("  %-24s %s\n", r.BrokerID, r.ConfirmURL)
					}
				}
				if len(items.Tasks) > 0 {
					fmt.Println("🎯 Tasks (finish with `delistd pipeline task <id> complete|skip`):")
					for _, t := range items.Tasks {
						fmt.Printf("  #%-5d %-24s %-14s %s\n", t.ID, t.BrokerName, t.TaskType, t.FormURL)
						if t.ReviewReason != "" {
							fmt.Printf("         needs you: %s\n", t.ReviewReason)
						}
					}
				}
				if len(items.Reviews) > 0 {
					fmt.Println("👀 Replies to review (`delistd pipeline review <id> [--type T]`):")
					for _, r := range items.Reviews {
						fmt.Printf("  #%-5d %-24s %s\n", r.ID, r.BrokerName, r.ResponseType)
					}
				}
				if all {
					for _, status := range []string{"completed", "skipped"} {
						done, err := store.GetPendingTasks(profileID, "", status)
						if err != nil || len(done) == 0 {
							continue
						}
						fmt.Printf("✔ %s tasks:\n", strings.ToUpper(status[:1])+status[1:])
						for _, t := range done {
							fmt.Printf("  #%-5d %-24s %s\n", t.ID, t.BrokerName, t.TaskType)
						}
					}
				}
				return nil
			})
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "also list completed and skipped tasks")
	return cmd
}

func pipelineTaskCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "task <task-id> <complete|skip>",
		Short: "Mark a task done, or skip it",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0], "task")
			if err != nil {
				return err
			}
			status, err := settleWord(args[1], "completed", "skipped")
			if err != nil {
				return err
			}
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				if t, _ := store.GetPendingTaskByID(id, profileID); t == nil {
					return fmt.Errorf("no task #%d for this profile", id)
				}
				if err := store.CompletePendingTask(id, profileID, status); err != nil {
					return fmt.Errorf("could not update task #%d: %w", id, err)
				}
				fmt.Printf("✅ Task #%d %s\n", id, status)
				return nil
			})
		},
	}
}

func pipelineFormCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "form <broker-id> <complete|skip>",
		Short: "Mark a broker's opt-out form as submitted, or skip it",
		Long: `After you filled a broker's form yourself, 'complete' moves the broker to
confirmed; 'skip' moves it to rejected. The web UI's Forms to Fill buttons do the same.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			stage := history.PipelineConfirmed
			switch w, err := settleWord(args[1], "completed", "skipped"); {
			case err != nil:
				return err
			case w == "skipped":
				stage = history.PipelineRejected
			}
			return withProfileStore(func(_ *config.Config, profileID string, store *history.Store) error {
				if bs, err := store.GetBrokerStatus(profileID, args[0]); err != nil || bs.TotalSent == 0 {
					return fmt.Errorf("no request to %s on record for this profile", args[0])
				}
				if err := store.OverridePipelineStatus(profileID, args[0], stage); err != nil {
					return fmt.Errorf("could not update %s: %w", args[0], err)
				}
				fmt.Printf("✅ %s set to %s\n", args[0], stage)
				return nil
			})
		},
	}
}

// settleWord maps complete/skip (and their past tenses) to the stored words.
func settleWord(word, done, skipped string) (string, error) {
	switch strings.ToLower(word) {
	case "complete", "completed", "done":
		return done, nil
	case "skip", "skipped":
		return skipped, nil
	}
	return "", fmt.Errorf("say complete or skip, not %q", word)
}
