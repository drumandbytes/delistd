// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/adidreply"
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

func pipelineReplyAdIDCmd() *cobra.Command {
	var label string
	var send, reset bool
	cmd := &cobra.Command{
		Use:   "reply-adid <reply-id>",
		Short: "Answer a broker that asked for your mobile advertising ID",
		Long: `Some brokers answer an erasure request by saying they hold no names or
emails, only mobile advertising IDs (MAID, IDFA, AAID), and cannot act without
yours. 'pipeline replies' marks those replies "asks for an advertising ID".

This shows the reply to send, and with --send mails it after you confirm. The ID
comes from the profile's advertising_ids (add one with 'profile edit'). It goes
only to that broker's own address, never anywhere else, is sent once per broker
per ID, and is never in a removal request, a form or the MCP tools.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0], "reply")
			if err != nil {
				return err
			}
			return runReplyAdID(cmd, id, label, send, reset)
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "which device's ID to send (needed when the profile has more than one)")
	cmd.Flags().BoolVar(&send, "send", false, "send it after you confirm (default: only show it)")
	cmd.Flags().BoolVar(&reset, "reset", false, "free the slot after a send that timed out and was not delivered, so it can be sent again")
	return cmd
}

func runReplyAdID(cmd *cobra.Command, replyID int64, label string, send, reset bool) error {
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
		return fmt.Errorf("failed to open history: %w", err)
	}
	defer func() { _ = store.Close() }()

	resp, err := store.GetBrokerResponseByID(replyID, np.ID)
	if err != nil || resp == nil {
		return fmt.Errorf("no reply #%d for this profile", replyID)
	}
	brokerDB, err := broker.LoadList(brokerFile, cfg.Options.BrokerFile, cfg.Options.BrokerList)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	b := brokerDB.FindByID(resp.BrokerID)
	if b == nil {
		return fmt.Errorf("broker %q is not in the broker list", resp.BrokerID)
	}
	d, err := adidreply.Plan(store, np, resp, b.For(np.Country), label)
	if err != nil {
		return err
	}
	if reset {
		if !d.Sent {
			return errors.New("nothing was recorded as sent for this ID")
		}
		if err := adidreply.Reset(store, d); err != nil {
			return err
		}
		fmt.Println("Freed. It can be sent again.")
		return nil
	}
	from := cfg.EmailForProfile(np)
	fmt.Printf("To:      %s\nFrom:    %s\nSubject: %s\n\n%s\n", d.To, from.From, d.Subject, d.Body)
	if d.Unverified {
		fmt.Println("Warning: the sender of this reply could not be verified, so it may not come from the broker.")
	}
	switch {
	case d.Sent:
		return fmt.Errorf("already sent: the %s ID went to this broker before", d.Label)
	case !send:
		fmt.Println("Nothing sent. Add --send to send it.")
		return nil
	case cfg.IsManualSend() || !from.Configured():
		return errors.New("no sending account is set up (or send_mode is manual): send this from your mail app")
	}
	fmt.Printf("Send this to %s? [y/N] ", d.To)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Println("Not sent.")
		return nil
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
	defer cancel()
	if _, err := adidreply.Send(ctx, cfg, store, email.NewSMTPSender(from.SMTP, from.From), np, d); err != nil {
		return err
	}
	fmt.Println("Sent.")
	return nil
}
