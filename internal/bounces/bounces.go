// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package bounces finds broker addresses that bounced, and clears them. `delistd
// bounces clear` and the web UI's bounce check share it.
package bounces

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/inbox"
)

// Kind says what a scanned bounce turned out to be.
type Kind int

const (
	// Dead is a bounce for a broker address we really emailed.
	Dead Kind = iota
	// NoRecipient: the bounce didn't name an address we could extract.
	NoRecipient
	// NotInList: the bounced address isn't any broker's.
	NotInList
	// NeverSent: a bounce for an address we never emailed, so likely spoofed or misfiled.
	NeverSent
	// Unverified: a bounce for a real broker address that no receiving server
	// vouched for (no passing DMARC/DKIM) and whose quoted original is not a
	// message we sent, so it could be forged to get a
	// working address dead-listed. Never cleared automatically.
	Unverified
)

// Item is one bounce mail, in the order it was found.
type Item struct {
	Kind       Kind
	Email      string // bounced recipient ("" for NoRecipient)
	Broker     broker.Broker
	Subject    string
	ReceivedAt time.Time
}

type Report struct {
	Total int
	Items []Item
}

// Dead returns the addresses worth clearing, one per broker address.
func (r *Report) Dead() []Item {
	var out []Item
	seen := map[string]bool{}
	for _, it := range r.Items {
		if it.Kind != Dead || seen[strings.ToLower(it.Email)] {
			continue
		}
		seen[strings.ToLower(it.Email)] = true
		out = append(out, it)
	}
	return out
}

// scanTimeout bounds one inbox, so a hung server cannot stall the caller.
const scanTimeout = 5 * time.Minute

// Option tunes Scan.
type Option func(*scanOpts)

type scanOpts struct {
	sent              func(brokerID string, ids []string) bool
	includeUnverified bool
	own               []string
}

// WithSentLookup lets a bounce count as verified when the original it quotes
// carries a Message-ID we recorded for that broker: only the receiving MTA
// that saw our mail can quote it. Needed for ordinary MTAs, whose NDRs carry no
// passing DMARC/DKIM.
func WithSentLookup(f func(brokerID string, ids []string) bool) Option {
	return func(o *scanOpts) { o.sent = f }
}

// WithOwnAddresses names the user's addresses besides the inbox login.
func WithOwnAddresses(own []string) Option { return func(o *scanOpts) { o.own = own } }

// IncludeUnverified treats an unverified bounce as dead too (the user vouches).
func IncludeUnverified() Option { return func(o *scanOpts) { o.includeUnverified = true } }

// SentLookup answers WithSentLookup from the history of every profile.
func SentLookup(cfg *config.Config, store *history.Store) func(string, []string) bool {
	return func(brokerID string, ids []string) bool {
		for _, p := range cfg.GetProfiles() {
			if store.HasMessageID(p.ID, brokerID, ids) {
				return true
			}
		}
		return false
	}
}

// Scan reads bounce mails from every inbox and sorts them. everSent holds the
// broker IDs that were ever really emailed: a bounce for any other address is
// not trusted.
func Scan(ctx context.Context, inboxes []config.InboxConfig, brokerDB *broker.BrokerDatabase, everSent map[string]bool, days int, opts ...Option) (*Report, error) {
	var o scanOpts
	for _, f := range opts {
		f(&o)
	}
	rep := &Report{}
	for _, inboxCfg := range inboxes {
		monitor := inbox.NewMonitor(inboxCfg, brokerDB.Brokers, o.own...)
		inboxCtx, cancel := context.WithTimeout(ctx, scanTimeout)
		if err := monitor.Connect(inboxCtx); err != nil {
			cancel()
			return nil, fmt.Errorf("failed to connect to inbox: %w", err)
		}
		emails, err := monitor.FetchBounceEmails(inboxCtx, days)
		_ = monitor.Disconnect()
		cancel()
		if err != nil {
			return nil, fmt.Errorf("failed to fetch bounce emails: %w", err)
		}
		rep.Total += len(emails)
		for _, email := range emails {
			it := Item{Subject: email.Subject, ReceivedAt: email.ReceivedAt}
			recipient := inbox.ExtractBouncedRecipient(&email)
			it.Email = recipient
			switch b := brokerDB.FindByEmail(recipient); {
			case recipient == "":
				it.Kind = NoRecipient
			case b == nil:
				it.Kind = NotInList
			case !everSent[b.ID]:
				it.Kind, it.Broker = NeverSent, *b
			case !email.Authenticated() && !o.includeUnverified && (o.sent == nil || !o.sent(b.ID, email.QuotedMessageIDs())):
				it.Kind, it.Broker = Unverified, *b
			default:
				it.Kind, it.Broker = Dead, *b
			}
			rep.Items = append(rep.Items, it)
		}
	}
	return rep, nil
}

// Clear empties the dead addresses (never deleting the broker) and notes the
// old address. With listPath set (a list being maintained, --brokers) that file
// is edited in place with a .bak; otherwise the addresses go on the user's dead
// list (broker.AddDeadEmails), which every load applies, so the rest of the
// entry keeps following list updates. Returns the cleared items.
func Clear(listPath string, items []Item) ([]Item, error) {
	var db *broker.BrokerDatabase
	var err error
	if listPath != "" {
		db, err = broker.LoadFromFile(listPath)
	} else {
		db, err = broker.Load("")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load brokers: %w", err)
	}
	var cleared []Item
	var dead []broker.DeadEmail
	today := time.Now().Format("2006-01-02")
	for _, it := range items {
		if db.MarkEmailUnreachable(it.Email, it.Subject) == nil {
			continue
		}
		dead = append(dead, broker.DeadEmail{Email: it.Email, Reason: it.Subject, Date: today})
		cleared = append(cleared, it)
	}
	if listPath == "" {
		if err := broker.AddDeadEmails(dead...); err != nil {
			return nil, fmt.Errorf("failed to save dead addresses: %w", err)
		}
	} else if err := db.SaveWithBackup(listPath); err != nil {
		return nil, fmt.Errorf("failed to save broker database: %w", err)
	}
	return cleared, nil
}

// EverSent is the set of broker IDs any profile has successfully emailed.
func EverSent(cfg *config.Config, store *history.Store) map[string]bool {
	everSent := map[string]bool{}
	for _, p := range cfg.GetProfiles() {
		times, err := store.LastSuccessfulSendTimes(p.ID)
		if err != nil {
			continue // don't fail the whole scan over one profile's history
		}
		for id := range times {
			everSent[id] = true
		}
	}
	return everSent
}
