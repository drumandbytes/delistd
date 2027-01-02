// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package adidreply answers a broker that asks for a mobile advertising ID
// (MAID, IDFA, AAID) before it will act on an erasure request. The ID links a
// person to a device, so it stays on the profile and goes only in reply to a
// broker that asked, to that broker's own address, once.
package adidreply

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/replymail"
)

// Draft is exactly what Send will mail, for the preview.
type Draft struct {
	ResponseID int64
	ProfileID  string
	BrokerID   string
	BrokerName string
	To         string
	Subject    string
	Body       string
	Label      string
	IDHash     string
	Sent       bool // this ID already went to this broker; Send refuses it
	Unverified bool // the reply's sender is not vouched for, so it may not be from the broker
}

// Plan checks that resp is a reply that asks for an ID, and builds the mail.
// label picks the device; it may be empty when the profile has just one ID.
func Plan(store *history.Store, np config.NamedProfile, resp *history.BrokerResponse, b broker.Broker, label string) (*Draft, error) {
	if resp == nil || resp.ProfileID != np.ID {
		return nil, errors.New("no such reply for this profile")
	}
	if !resp.AsksAdID {
		return nil, errors.New("this reply does not ask for an advertising ID")
	}
	ad, err := pick(np.AdvertisingIDs, label)
	if err != nil {
		return nil, err
	}
	to, err := replymail.Recipient(b, resp.EmailFrom)
	if err != nil {
		return nil, err
	}
	d := &Draft{
		ResponseID: resp.ID, ProfileID: np.ID, BrokerID: b.ID, BrokerName: b.Name, To: to, Label: ad.Label,
		IDHash: history.AdIDHash(ad.ID), Unverified: resp.Unverified,
		Subject: replymail.Subject(resp.EmailSubject),
		Body: "Hello,\n\nYou asked for a mobile advertising ID before acting on my erasure request. Here it is (" + ad.Label + "):\n\n    " + ad.ID +
			"\n\nPlease erase all data you hold under this ID, and confirm when it is done. This is a request under Article 17 GDPR. " +
			"Please use the ID only for this purpose and do not link it to any other data.\n\nThank you.\n",
	}
	prior, err := store.AdIDReplies(np.ID, b.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range prior {
		if r.IDHash == d.IDHash {
			d.Sent = true
		}
	}
	return d, nil
}

func pick(ids []config.AdvertisingID, label string) (config.AdvertisingID, error) {
	switch {
	case len(ids) == 0:
		return config.AdvertisingID{}, errors.New("this profile has no advertising ID; add one in Settings or with `delistd profile edit`")
	case label == "" && len(ids) == 1:
		return ids[0], nil
	case label == "":
		var names []string
		for _, a := range ids {
			names = append(names, a.Label)
		}
		return config.AdvertisingID{}, fmt.Errorf("pick a device: %s", strings.Join(names, ", "))
	}
	for _, a := range ids {
		if strings.EqualFold(a.Label, label) {
			return a, nil
		}
	}
	return config.AdvertisingID{}, fmt.Errorf("no advertising ID labelled %q", label)
}

// Send mails d once (see replymail.Send).
func Send(ctx context.Context, cfg *config.Config, store *history.Store, sender email.Sender, np config.NamedProfile, d *Draft) (messageID string, err error) {
	return replymail.Send(ctx, cfg, sender, np, replymail.Mail{To: d.To, Subject: d.Subject, Body: d.Body}, replymail.Slot{
		Claim: func() error {
			return store.ClaimAdIDReply(history.AdIDReply{ProfileID: d.ProfileID, BrokerID: d.BrokerID, IDHash: d.IDHash, Label: d.Label, SentTo: d.To})
		},
		Release:  func() error { return store.ReleaseAdIDReply(d.ProfileID, d.BrokerID, d.IDHash) },
		Finish:   func(id string) error { return store.FinishAdIDReply(d.ProfileID, d.BrokerID, d.IDHash, id) },
		ResetCmd: "pipeline reply-adid <id> --reset",
	})
}

// Reset frees d's slot after a timed-out send that was not delivered.
func Reset(store *history.Store, d *Draft) error {
	return store.ReleaseAdIDReply(d.ProfileID, d.BrokerID, d.IDHash)
}
