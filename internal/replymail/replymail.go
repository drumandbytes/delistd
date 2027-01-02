// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package replymail sends the letters that answer a broker's reply: to the
// broker's own address only, and once.
package replymail

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"regexp"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/inbox"
)

var notAMailbox = regexp.MustCompile(`(?i)(^|[._+-])(no-?reply|do-?not-?reply|donotreply|mailer-daemon|postmaster|bounces?)([._+-]|$)`)

// Recipient picks where the reply goes: the sender of the broker's reply if
// that address is on the broker's own domain, else the broker's listed address.
// Other domains (ticketing systems, forwarders) and no-reply mailboxes are
// never used.
func Recipient(b broker.Broker, replyFrom string) (string, error) {
	listed, lerr := mail.ParseAddress(b.Email)
	domains := b.Domains()
	if lerr == nil {
		if d := domainOf(listed.Address); d != "" && !inbox.IsFreeMail(d) {
			domains = append(domains, d)
		}
	}
	if from, err := mail.ParseAddress(replyFrom); err == nil && !notAMailbox.MatchString(localOf(from.Address)) && onDomain(domainOf(from.Address), domains) {
		return from.Address, nil
	}
	if lerr == nil && !notAMailbox.MatchString(localOf(listed.Address)) {
		return listed.Address, nil
	}
	return "", fmt.Errorf("%s has no address a reply may be sent to (its listed one is missing or a no-reply)", b.Name)
}

func onDomain(host string, domains []string) bool {
	for _, d := range domains {
		if d = strings.TrimPrefix(strings.ToLower(d), "www."); host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func domainOf(addr string) string { return strings.ToLower(addr[strings.LastIndex(addr, "@")+1:]) }
func localOf(addr string) string  { return addr[:strings.LastIndex(addr, "@")] }

var rePrefix = regexp.MustCompile(`(?i)^\s*(re|aw|sv|vs|odp)\s*:\s*`)

// Subject is the "Re:" line for a reply to a mail with subject s.
func Subject(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
	for rePrefix.MatchString(s) {
		s = rePrefix.ReplaceAllString(s, "")
	}
	if s = strings.TrimSpace(s); s == "" {
		s = "Erasure request"
	}
	if r := []rune(s); len(r) > 150 {
		s = string(r[:150])
	}
	return "Re: " + s
}

// Mail is the letter to send.
type Mail struct {
	To, Subject, Body string
	References        []string // see email.Message
}

// Slot is the history row that allows one send.
type Slot struct {
	Claim    func() error // fails when the slot is taken
	Release  func() error
	Finish   func(messageID string) error
	ResetCmd string // the command that frees the slot by hand, for error texts
}

// Send mails m once. The slot is claimed first, so a double click or a retry
// cannot send twice. A send that failed before anything left frees the slot;
// one that timed out or got no final reply may have gone out, so its slot
// stays until it is reset by hand.
func Send(ctx context.Context, cfg *config.Config, sender email.Sender, np config.NamedProfile, m Mail, slot Slot) (messageID string, err error) {
	if cfg.Options.DryRun {
		return "", errors.New("sending is disabled while options.dry_run is true")
	}
	from := cfg.EmailForProfile(np)
	if !from.Configured() {
		return "", errors.New("no sending account is set up")
	}
	if err := slot.Claim(); err != nil {
		return "", err
	}
	res := sender.Send(ctx, email.Message{To: m.To, From: from.From, Subject: m.Subject, Body: m.Body, References: m.References})
	if !res.Success {
		err := res.Error
		if err == nil {
			err = errors.New("unknown error")
		}
		var ne net.Error
		if res.Uncertain { // its error already says to check the Sent folder
			return "", fmt.Errorf("%w; if it is not there, free the slot with `%s`", err, slot.ResetCmd)
		}
		if ctx.Err() != nil || errors.As(err, &ne) && ne.Timeout() {
			return "", fmt.Errorf("%w (it may still have been delivered: check your Sent folder, then free the slot with `%s`)", err, slot.ResetCmd)
		}
		_ = slot.Release()
		return "", err
	}
	// the claim already blocks a second send; losing the message id only loses the record of it
	_ = slot.Finish(res.MessageID)
	return res.MessageID, nil
}
