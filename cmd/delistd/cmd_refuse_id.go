// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"context"

	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/idrefusal"
	"github.com/spf13/cobra"
)

func pipelineRefuseIDCmd() *cobra.Command {
	var send, reset bool
	cmd := &cobra.Command{
		Use:   "refuse-id <reply-id>",
		Short: "Answer a broker that asked for a copy of your ID: decline, and ask for a lighter check",
		Long: `Some brokers won't act on an erasure request without an identity document.
'pipeline replies' marks those replies "asks for an ID document".

This shows a letter that declines and asks the broker to check its records, or
send a confirmation link, instead. With --send it is mailed after you confirm:
only to that broker's own address, and once per removal request. It exists for
requests under the EU and UK GDPR. A broker may still be entitled to more proof
when it has reasonable doubts about who you are, so read its reply first.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runReplyLetter(cmd, args[0], send, reset, func(c replyContext) (*replyLetter, error) {
				d, err := idrefusal.Plan(c.cfg, c.store, c.np, c.resp, c.broker)
				if err != nil {
					return nil, err
				}
				return &replyLetter{
					to: d.To, subject: d.Subject, body: d.Body, unverified: d.Unverified, sent: d.Sent,
					sentText: "this letter went out for the same request before",
					send: func(ctx context.Context, s email.Sender) error {
						_, err := idrefusal.Send(ctx, c.cfg, c.store, s, c.np, d)
						return err
					},
					reset: func() error { return idrefusal.Reset(c.store, d) },
				}, nil
			})
		},
	}
	cmd.Flags().BoolVar(&send, "send", false, "send it after you confirm (default: only show it)")
	cmd.Flags().BoolVar(&reset, "reset", false, "free the slot after a send that timed out and was not delivered, so it can be sent again")
	return cmd
}
