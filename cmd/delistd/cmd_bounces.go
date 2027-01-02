// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"

	"github.com/drumandbytes/delistd/internal/bounces"
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

func bouncesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:        "bounces",
		SuggestFor: []string{"mark-bounced", "cleanup-bounces"}, // names until 4.0
		Short:      "Handle broker email addresses that bounced",
	}
	cmd.AddCommand(bouncesMarkCmd(), bouncesClearCmd())
	return cmd
}

func bouncesClearCmd() *cobra.Command {
	var (
		remove            bool
		days              int
		includeUnverified bool
	)

	cmd := &cobra.Command{
		Use:   "clear",
		Short: "Find and clear bounced broker email addresses",
		Long: `Looks through your inbox for delivery-failure notices and finds the broker
addresses that no longer work.

A bounce usually means the company moved its privacy address, not that it is
gone. So the broker stays in the list: only the dead address is cleared (name,
category, website and opt-out link are kept) and the old address is noted on
the entry. 'brokers list --missing-email' then shows what needs a new one.

Nothing is changed unless you pass --remove; without it you only see what
would be cleared.

Examples:
  delistd bounces clear                 # Show bounced emails (dry run)
  delistd bounces clear --remove        # Clear bounced addresses
  delistd bounces clear --days 30       # Look back 30 days

A bounce counts only when your mail server vouched for it (passing DMARC/DKIM)
or it quotes a message Delistd sent. --include-unverified also accepts the
rest, for a mail host that does neither.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCleanupBounces(remove, days, includeUnverified)
		},
	}

	cmd.Flags().BoolVar(&remove, "remove", false, "Clear the dead addresses (without it this only lists them)")
	cmd.Flags().IntVar(&days, "days", 30, "How many days back to look")
	cmd.Flags().BoolVar(&includeUnverified, "include-unverified", false, "Also clear bounces nobody vouched for (no passing DMARC/DKIM, no quote of a message we sent)")

	return cmd
}

func runCleanupBounces(remove bool, days int, includeUnverified bool) error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	inboxes := cfg.ConfiguredInboxes()
	if len(inboxes) == 0 {
		return fmt.Errorf("inbox monitoring not configured. Run 'delistd init' to set up")
	}

	brokerPath, maintaining := listFileWritePath()
	var brokerDB *broker.BrokerDatabase
	if maintaining {
		brokerDB, err = broker.LoadFromFile(brokerPath)
	} else {
		brokerDB, err = broker.Load("") // dead addresses go to broker.DeadEmailsPath, below
	}
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}

	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	fmt.Println("🔍 Scanning inbox for bounced emails...")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	// Bounces are classified from unauthenticated From/Subject text and every
	// broker address is public, so anyone could forge an NDR and have --remove
	// clear a real contact. Limiting to brokers we've actually emailed shrinks
	// that to the user's own contacts.
	opts := []bounces.Option{bounces.WithSentLookup(bounces.SentLookup(cfg, store)), bounces.WithOwnAddresses(cfg.OwnAddresses())}
	if includeUnverified {
		opts = append(opts, bounces.IncludeUnverified())
	}
	rep, err := bounces.Scan(context.Background(), inboxes, brokerDB, bounces.EverSent(cfg, store), days, opts...)
	if err != nil {
		return err
	}
	if rep.Total == 0 {
		fmt.Println("✓ No bounced emails found!")
		return nil
	}

	fmt.Printf("Found %d bounced email(s):\n\n", rep.Total)
	for _, it := range rep.Items {
		switch it.Kind {
		case bounces.NoRecipient:
			fmt.Printf("⚠️  Could not extract bounced address from: %s\n", it.Subject)
		case bounces.NotInList:
			fmt.Printf("⚠️  %s - not found in broker database\n", it.Email)
		case bounces.NeverSent:
			fmt.Printf("⚠️  %s - looks like a bounce for %s (%s), but there's no record of ever emailing them - skipping as a likely misclassified or spoofed message\n", it.Email, it.Broker.Name, it.Broker.ID)
		case bounces.Unverified:
			fmt.Printf("⚠️  %s - bounce for %s (%s) was not verified (no passing DMARC/DKIM, no quote of our message) - not clearing it; --include-unverified overrides\n", it.Email, it.Broker.Name, it.Broker.ID)
		case bounces.Dead:
			fmt.Printf("❌ %s\n", it.Email)
			fmt.Printf("   Broker: %s (%s)\n", it.Broker.Name, it.Broker.ID)
			fmt.Printf("   Subject: %s\n", truncate(it.Subject, 60))
			fmt.Printf("   Date: %s\n", it.ReceivedAt.Format("2006-01-02"))
			fmt.Println()
		}
	}

	dead := rep.Dead()
	if len(dead) == 0 {
		fmt.Println("✓ No broker email addresses need to be removed")
		return nil
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if !remove {
		fmt.Printf("\n📊 Found %d broker(s) with invalid email addresses\n", len(dead))
		fmt.Println("Run with --remove to clear these addresses in the database")
		return nil
	}

	// Clear the dead addresses (the broker entries themselves are kept)
	fmt.Printf("\n🧹 Clearing %d broker email address(es)...\n\n", len(dead))
	listPath := ""
	if maintaining {
		listPath = brokerPath
	}
	cleared, err := bounces.Clear(listPath, dead)
	for _, it := range cleared {
		fmt.Printf("✓ Cleared %s (%s)\n", it.Broker.Name, it.Email)
	}
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("✓ Cleared %d broker email address(es) - entries kept, ready for a new address\n", len(cleared))
	fmt.Println("  Run 'delistd brokers list --missing-email' to see them")
	if maintaining {
		fmt.Printf("  Backup saved to: %s.bak\n", brokerPath)
	} else {
		fmt.Printf("  Recorded in: %s\n", broker.DeadEmailsPath())
	}

	return nil
}

func bouncesMarkCmd() *cobra.Command {
	var note string

	cmd := &cobra.Command{
		Use:   "mark <broker-id> [<broker-id>...]",
		Short: "Correct the record for broker(s) whose email actually bounced",
		Long: `'send' records a broker as sent the moment your SMTP provider accepts
the message for delivery - that's the only signal a normal send gets. A
bounce is a separate email that arrives later (sometimes minutes, sometimes
longer), and without inbox monitoring configured, nothing links it back to
that history record automatically.

If you've spotted a bounce yourself - by reading your inbox, or now that a
mail connector lets an assistant read it for you - use this to correct the
record once you're done acting on it (e.g. after fixing the broker's contact
info in data/brokers.yaml). Use it too for a "may have been sent" record that
is not in your Sent folder. It flips that broker's most recent "sent" or
"may have been sent" record to "failed", which:

  - removes it from the resend wait, so the next 'delistd send'
    retries it automatically (no need for --resend)
  - makes 'delistd pipeline' reflect what actually happened, instead of
    claiming a delivery that didn't succeed

This only corrects history - it doesn't resend anything by itself.

Example:
  delistd bounces mark crawlbee ivy-tech-re jverify --note "contact fixed 2026-08-20"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMarkBounced(args, note)
		},
	}

	cmd.Flags().StringVar(&note, "note", "", "Optional note recorded with the correction (why/when it bounced)")

	return cmd
}

func runMarkBounced(brokerIDs []string, note string) error {
	cfg, err := config.Load(resolveConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	activeProfile, err := resolveProfile(cfg)
	if err != nil {
		return err
	}

	store, err := openHistoryStore(history.DBPathFor(resolveConfigPath()))
	if err != nil {
		return fmt.Errorf("failed to initialize history: %w", err)
	}
	defer func() { _ = store.Close() }()

	errMsg := "bounced - manually confirmed"
	if note != "" {
		errMsg = errMsg + ": " + note
	}

	updated, skipped := 0, 0
	for _, id := range brokerIDs {
		n, err := store.MarkFailed(activeProfile.ID, id, errMsg)
		if err != nil {
			return fmt.Errorf("failed to mark %s: %w", id, err)
		}
		if n == 0 {
			fmt.Printf("⚠️  %s - no \"sent\" record found to correct (never sent, or already marked failed)\n", id)
			skipped++
			continue
		}
		fmt.Printf("✓ %s - marked failed, will be retried on next 'delistd send'\n", id)
		updated++
	}

	fmt.Println()
	if skipped > 0 {
		fmt.Printf("Updated %d broker(s), %d skipped.\n", updated, skipped)
	} else {
		fmt.Printf("Updated %d broker(s).\n", updated)
	}
	return nil
}
