// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"

	"github.com/drumandbytes/delistd/internal/adidreply"
	"github.com/drumandbytes/delistd/internal/email"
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
			return runReplyLetter(cmd, args[0], send, reset, func(c replyContext) (*replyLetter, error) {
				d, err := adidreply.Plan(c.store, c.np, c.resp, c.broker, label)
				if err != nil {
					return nil, err
				}
				return &replyLetter{
					to: d.To, subject: d.Subject, body: d.Body, unverified: d.Unverified, sent: d.Sent,
					sentText: fmt.Sprintf("the %s ID went to this broker before", d.Label),
					send: func(ctx context.Context, s email.Sender) error {
						_, err := adidreply.Send(ctx, c.cfg, c.store, s, c.np, d)
						return err
					},
					reset: func() error { return adidreply.Reset(c.store, d) },
				}, nil
			})
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "which device's ID to send (needed when the profile has more than one)")
	cmd.Flags().BoolVar(&send, "send", false, "send it after you confirm (default: only show it)")
	cmd.Flags().BoolVar(&reset, "reset", false, "free the slot after a send that timed out and was not delivered, so it can be sent again")
	return cmd
}
