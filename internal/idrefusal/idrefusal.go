// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package idrefusal answers a broker that asks for an identity document before
// it will act on an erasure request: it declines, and asks for a check that
// needs less data. A person sends it; nothing automatic calls Send.
package idrefusal

import (
	"context"
	"errors"
	"fmt"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/replymail"
	"github.com/drumandbytes/delistd/internal/template"
)

// Why Plan has no letter; the web UI words these itself.
var (
	ErrNoRequest = errors.New("history has no request to this broker that this reply could answer")
	ErrNoLetter  = errors.New("there is no such letter for this request yet, only for the EU and UK GDPR")
)

// Draft is exactly what Send will mail, for the preview.
type Draft struct {
	To, Subject, Body string
	Sent              bool // this request already had its letter; Send refuses a second
	Unverified        bool // the reply's sender is not vouched for, so it may not be from the broker
	slot              history.IDRefusal
	refs              []string // the request, then the reply
}

// Plan checks that resp asks for an identity document and builds the letter.
func Plan(cfg *config.Config, store *history.Store, np config.NamedProfile, resp *history.BrokerResponse, b broker.Broker) (*Draft, error) {
	if resp == nil || resp.ProfileID != np.ID {
		return nil, errors.New("no such reply for this profile")
	}
	if !resp.AsksIDDoc {
		return nil, errors.New("this reply does not ask for an identity document")
	}
	req, err := store.RequestAnsweredBy(np.ID, b.ID, resp.ReceivedAt)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, ErrNoRequest
	}
	name := template.IDRefusalName(req.Template)
	if name == "" {
		return nil, fmt.Errorf("%w (this request used %s)", ErrNoLetter, req.Template)
	}
	to, err := replymail.Recipient(b, resp.EmailFrom)
	if err != nil {
		return nil, err
	}
	engine, err := template.NewEngine()
	if err != nil {
		return nil, err
	}
	if err := engine.UseConfig(cfg); err != nil {
		return nil, err
	}
	if template.IsAIProvider(b) {
		b.Language = "" // its request was in English too
	}
	m, err := engine.RenderIDRefusal(name, np.Profile, b, req.SentAt)
	if err != nil {
		return nil, err
	}
	d := &Draft{To: to, Subject: replymail.Subject(resp.EmailSubject), Body: m.Body, Unverified: resp.Unverified,
		slot: history.IDRefusal{ProfileID: np.ID, BrokerID: b.ID, RequestID: req.ID, SentTo: to},
		refs: []string{req.MessageID, resp.MessageID}}
	d.Sent, err = store.IDRefusalSent(d.slot)
	return d, err
}

// Send mails d once per request (see replymail.Send).
func Send(ctx context.Context, cfg *config.Config, store *history.Store, sender email.Sender, np config.NamedProfile, d *Draft) (messageID string, err error) {
	return replymail.Send(ctx, cfg, sender, np, replymail.Mail{To: d.To, Subject: d.Subject, Body: d.Body, References: d.refs}, replymail.Slot{
		Claim:    func() error { return store.ClaimIDRefusal(d.slot) },
		Release:  func() error { return store.ReleaseIDRefusal(d.slot) },
		Finish:   func(id string) error { return store.FinishIDRefusal(d.slot, id) },
		ResetCmd: "pipeline refuse-id <id> --reset",
	})
}

// MarkSent records d as sent by hand, from the user's own mail app.
func MarkSent(store *history.Store, d *Draft) error {
	if err := store.ClaimIDRefusal(d.slot); err != nil {
		return err
	}
	return store.FinishIDRefusal(d.slot, "")
}

// Reset frees d's slot after a timed-out send that was not delivered.
func Reset(store *history.Store, d *Draft) error { return store.ReleaseIDRefusal(d.slot) }
