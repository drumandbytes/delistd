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

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/spf13/cobra"
)

// replyContext is what a letter that answers a stored reply is built from.
type replyContext struct {
	cfg    *config.Config
	store  *history.Store
	np     config.NamedProfile
	resp   *history.BrokerResponse
	broker broker.Broker
}

// replyLetter is a planned answer to a broker's reply.
type replyLetter struct {
	to, subject, body string
	unverified, sent  bool
	sentText          string // why it is not sent again
	send              func(context.Context, email.Sender) error
	reset             func() error
}

// runReplyLetter shows the letter plan builds and, with send, mails it after
// the user confirms.
func runReplyLetter(cmd *cobra.Command, arg string, send, reset bool, plan func(replyContext) (*replyLetter, error)) error {
	replyID, err := parseID(arg, "reply")
	if err != nil {
		return err
	}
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
	l, err := plan(replyContext{cfg, store, np, resp, b.For(np.Country)})
	if err != nil {
		return err
	}
	if reset {
		if !l.sent {
			return errors.New("nothing was recorded as sent")
		}
		if err := l.reset(); err != nil {
			return err
		}
		fmt.Println("Freed. It can be sent again.")
		return nil
	}
	from := cfg.EmailForProfile(np)
	fmt.Printf("To:      %s\nFrom:    %s\nSubject: %s\n\n%s\n", l.to, from.From, l.subject, l.body)
	if l.unverified {
		fmt.Println("Warning: the sender of this reply could not be verified, so it may not come from the broker.")
	}
	switch {
	case l.sent:
		return fmt.Errorf("already sent: %s", l.sentText)
	case !send:
		fmt.Println("Nothing sent. Add --send to send it.")
		return nil
	case cfg.IsManualSend() || !from.Configured():
		return errors.New("no sending account is set up (or send_mode is manual): send this from your mail app")
	}
	fmt.Printf("Send this to %s? [y/N] ", l.to)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Println("Not sent.")
		return nil
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
	defer cancel()
	if err := l.send(ctx, email.NewSMTPSender(from.SMTP, from.From)); err != nil {
		return err
	}
	fmt.Println("Sent.")
	return nil
}
