// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/emersion/go-imap"
)

// accountMatcher pairs replies with the account deletion emails we sent. A
// service often answers from a help-desk domain, so the In-Reply-To header
// (our Message-ID) comes first; the address we wrote to, then its domain,
// catch the replies that lost the thread.
type accountMatcher struct {
	byID     map[string]history.AccountRequest
	byAddr   map[string][]history.AccountRequest
	byDomain map[string][]history.AccountRequest
}

type matchKind int

const (
	matchThread matchKind = iota // In-Reply-To/References names our message
	matchAddr                    // from the address we wrote to
	matchDomain                  // from that address's domain
)

func messageKey(id string) string { return strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>")) }

func newAccountMatcher(reqs []history.AccountRequest) *accountMatcher {
	m := &accountMatcher{map[string]history.AccountRequest{}, map[string][]history.AccountRequest{}, map[string][]history.AccountRequest{}}
	for _, r := range reqs { // oldest first, so the newest request wins a shared address
		if r.MessageID != "" {
			m.byID[messageKey(r.MessageID)] = r
		}
		to := strings.ToLower(r.To)
		m.byAddr[to] = append(m.byAddr[to], r)
		if _, host, ok := strings.Cut(to, "@"); ok && !freeMail[host] {
			m.byDomain[host] = append(m.byDomain[host], r)
		}
	}
	return m
}

// newest picks the latest request, but gives up when the candidates belong to
// different profiles: with no thread to go on, the reply could be anyone's.
func newest(c []history.AccountRequest) (history.AccountRequest, bool) {
	if len(c) == 0 {
		return history.AccountRequest{}, false
	}
	for _, r := range c {
		if r.ProfileID != c[0].ProfileID {
			return history.AccountRequest{}, false
		}
	}
	return c[len(c)-1], true
}

// arrival is when the mail reached the inbox. The server's INTERNALDATE is
// trusted over the Date header, which the sender writes; zero means unknown.
func (e Email) arrival() time.Time {
	if !e.Arrived.IsZero() {
		return e.Arrived
	}
	return e.ReceivedAt
}

// matchHow says how the reply was matched. Only the thread is proof: the
// address and domain are guesses (newsletters, forged senders), so the caller
// decides what a guess may do.
func (m *accountMatcher) matchHow(e Email) (r history.AccountRequest, kind matchKind, ok bool) {
	for _, id := range append([]string{e.InReplyTo}, e.References...) {
		if id == "" {
			continue
		}
		if r, ok = m.byID[messageKey(id)]; ok {
			return r, matchThread, true
		}
	}
	kind = matchAddr
	r, ok = newest(m.byAddr[strings.ToLower(e.From)])
	if !ok && !freeMail[e.FromDomain] {
		kind = matchDomain
		r, ok = newest(m.byDomain[e.FromDomain])
	}
	// mail that arrived before the request answers something else
	if ok {
		if at := e.arrival(); !at.IsZero() && at.Before(r.SentAt.Truncate(time.Second)) {
			return r, kind, false
		}
	}
	return r, kind, ok
}

// uncertainTypes are the only outcomes a guessed match may store: each asks
// the person to look, none claims the account is gone.
var uncertainTypes = map[ResponseType]bool{
	ResponseConfirmationRequired: true, ResponseFormRequired: true, ResponseRejected: true, ResponseBounced: true,
}

// ScanAccountReplies stores replies to account deletion emails and handles them per inbox.account_replies (archive folder by default, mark read, label or leave).
// It does nothing, and sends no IMAP command, when no request is waiting.
// It returns the number of new replies. ScanAndStore does the same work off its
// own fetch; this one fetches for itself.
func (m *Monitor) ScanAccountReplies(ctx context.Context, store *history.Store, days int) (int, error) {
	matcher, err := loadAccountMatcher(store, days)
	if err != nil || matcher == nil {
		return 0, err
	}
	emails, err := m.fetchMatching(ctx, m.config.Folder, days, matcher.matches)
	if err != nil {
		return 0, err
	}
	return m.recordAccountReplies(store, matcher, emails), nil
}

// loadAccountMatcher is nil when no account request is waiting.
func loadAccountMatcher(store *history.Store, days int) (*accountMatcher, error) {
	reqs, err := store.SentAccountRequestsSince(time.Now().AddDate(0, 0, -max(days, 1)))
	if err != nil || len(reqs) == 0 {
		return nil, err
	}
	return newAccountMatcher(reqs), nil
}

func (m *accountMatcher) matches(e Email) bool { _, _, ok := m.matchHow(e); return ok }

// recordAccountReplies stores the replies among emails (mail of the configured
// folder) and tidies the certain ones. It returns the number of new replies.
func (m *Monitor) recordAccountReplies(store *history.Store, matcher *accountMatcher, emails []Email) int {
	fresh := 0
	var uids []uint32
	for i := range emails {
		e := &emails[i]
		req, kind, ok := matcher.matchHow(*e)
		if !ok {
			continue
		}
		c := ClassifyResponse(e)
		// the thread proves it; an address alone does once the text reads as a reply
		certain := kind == matchThread || (kind == matchAddr && c.Type != ResponseUnknown)
		if !certain && !uncertainTypes[c.Type] {
			continue // a newsletter, or a guess claiming success
		}
		body := e.Body
		if body == "" {
			body = e.HTMLBody
		}
		isNew, err := store.AddAccountReplyIfNew(&history.AccountReply{RequestID: req.ID, MessageID: replyKey(e), From: e.From,
			Subject: e.Subject, Body: body, Type: string(c.Type), ConfirmURL: c.ConfirmURL, FormURL: c.FormURL, ReceivedAt: e.ReceivedAt})
		if err != nil {
			log.Printf("Warning: failed to store reply to %s: %v", req.PlatformID, err)
			continue // stays in the inbox for the next scan
		}
		if isNew {
			fresh++
		}
		if certain && e.UID > 0 {
			uids = append(uids, e.UID)
		}
	}
	if len(uids) > 0 {
		if err := m.tidyAccountReplies(uids); err != nil {
			log.Printf("Warning: could not tidy account replies: %v", err)
		}
	}
	return fresh
}

// replyKey identifies a reply for the dedupe: its Message-ID, or a hash when
// the sender left it out.
func replyKey(e *Email) string {
	if e.MessageID != "" {
		return e.MessageID
	}
	sum := sha256.Sum256([]byte(e.From + "\x00" + e.Subject + "\x00" + e.ReceivedAt.UTC().String()))
	return "sha256:" + hex.EncodeToString(sum[:16])
}

func (m *Monitor) tidyAccountReplies(uids []uint32) error {
	if m.config.AccountRepliesMode() == config.AccountRepliesLeave {
		return nil
	}
	if m.client == nil {
		return errNotConnected
	}
	switch m.config.AccountRepliesMode() {
	case config.AccountRepliesLabel:
		if ok, _ := m.client.Support("X-GM-EXT-1"); ok {
			set := new(imap.SeqSet)
			set.AddNum(uids...)
			if _, err := m.client.Select(m.config.Folder, false); err != nil {
				return fmt.Errorf("failed to select mailbox: %w", err)
			}
			// Gmail makes the label if it is missing; the mail stays in the inbox
			return m.client.UidStore(set, imap.StoreItem("+X-GM-LABELS"), []interface{}{m.config.ArchiveFolder}, nil)
		}
		fallthrough // not Gmail: marking read is the closest thing
	case config.AccountRepliesRead:
		set := new(imap.SeqSet)
		set.AddNum(uids...)
		if _, err := m.client.Select(m.config.Folder, false); err != nil {
			return fmt.Errorf("failed to select mailbox: %w", err)
		}
		return m.client.UidStore(set, imap.FormatFlagsOp(imap.AddFlags, true), []interface{}{imap.SeenFlag}, nil)
	}
	if err := m.EnsureFolderExists(m.config.ArchiveFolder); err != nil {
		return err
	}
	return m.ArchiveEmails(uids, m.config.ArchiveFolder)
}
