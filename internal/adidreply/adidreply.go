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
	"net"
	"net/mail"
	"regexp"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/inbox"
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
	return "", fmt.Errorf("%s has no address this ID may be sent to (its listed one is missing or a no-reply)", b.Name)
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
	to, err := Recipient(b, resp.EmailFrom)
	if err != nil {
		return nil, err
	}
	d := &Draft{
		ResponseID: resp.ID, ProfileID: np.ID, BrokerID: b.ID, BrokerName: b.Name, To: to, Label: ad.Label,
		IDHash: history.AdIDHash(ad.ID), Unverified: resp.Unverified,
		Subject: subjectFor(resp.EmailSubject),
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

var rePrefix = regexp.MustCompile(`(?i)^\s*(re|aw|sv|vs|odp)\s*:\s*`)

func subjectFor(s string) string {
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

// Send mails d once. The history slot is claimed first, so a double click or a
// retry cannot send twice. A send that failed before anything left frees the
// slot; one that timed out or got no final reply may have gone out, so its
// slot stays until Reset.
func Send(ctx context.Context, cfg *config.Config, store *history.Store, sender email.Sender, np config.NamedProfile, d *Draft) (messageID string, err error) {
	if cfg.Options.DryRun {
		return "", errors.New("sending is disabled while options.dry_run is true")
	}
	from := cfg.EmailForProfile(np)
	if !from.Configured() {
		return "", errors.New("no sending account is set up")
	}
	if err := store.ClaimAdIDReply(history.AdIDReply{ProfileID: d.ProfileID, BrokerID: d.BrokerID, IDHash: d.IDHash, Label: d.Label, SentTo: d.To}); err != nil {
		return "", err
	}
	res := sender.Send(ctx, email.Message{To: d.To, From: from.From, Subject: d.Subject, Body: d.Body})
	if !res.Success {
		err := res.Error
		if err == nil {
			err = errors.New("unknown error")
		}
		var ne net.Error
		if res.Uncertain { // its error already says to check the Sent folder
			return "", fmt.Errorf("%w; if it is not there, free the slot with `pipeline reply-adid <id> --reset`", err)
		}
		if ctx.Err() != nil || errors.As(err, &ne) && ne.Timeout() {
			return "", fmt.Errorf("%w (it may still have been delivered: check your Sent folder, then free the slot with `pipeline reply-adid <id> --reset`)", err)
		}
		_ = store.ReleaseAdIDReply(d.ProfileID, d.BrokerID, d.IDHash)
		return "", err
	}
	// the claim already blocks a second send; losing the message id only loses the record of it
	_ = store.FinishAdIDReply(d.ProfileID, d.BrokerID, d.IDHash, res.MessageID)
	return res.MessageID, nil
}

// Reset frees d's slot after a timed-out send that was not delivered.
func Reset(store *history.Store, d *Draft) error {
	return store.ReleaseAdIDReply(d.ProfileID, d.BrokerID, d.IDHash)
}
