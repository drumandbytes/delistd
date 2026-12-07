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
	byAddr   map[string]history.AccountRequest
	byDomain map[string]history.AccountRequest
}

func messageKey(id string) string { return strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>")) }

func newAccountMatcher(reqs []history.AccountRequest) *accountMatcher {
	m := &accountMatcher{map[string]history.AccountRequest{}, map[string]history.AccountRequest{}, map[string]history.AccountRequest{}}
	for _, r := range reqs { // oldest first, so the newest request wins a shared address
		if r.MessageID != "" {
			m.byID[messageKey(r.MessageID)] = r
		}
		to := strings.ToLower(r.To)
		m.byAddr[to] = r
		if _, host, ok := strings.Cut(to, "@"); ok && !freeMail[host] {
			m.byDomain[host] = r
		}
	}
	return m
}

func (m *accountMatcher) match(e Email) (history.AccountRequest, bool) {
	r, _, ok := m.matchHow(e)
	return r, ok
}

// matchHow also says whether the match is certain (the thread, or the very
// address we wrote to). A domain match is a guess: the service's newsletters
// come from the same domain, so those are stored but never moved or marked.
func (m *accountMatcher) matchHow(e Email) (r history.AccountRequest, certain, ok bool) {
	for _, id := range append([]string{e.InReplyTo}, e.References...) {
		if id == "" {
			continue
		}
		if r, ok = m.byID[messageKey(id)]; ok {
			break
		}
	}
	if !ok {
		r, ok = m.byAddr[strings.ToLower(e.From)]
	}
	certain = ok
	if !ok && !freeMail[e.FromDomain] {
		r, ok = m.byDomain[e.FromDomain]
	}
	// mail dated before the request answers something else
	if ok && e.ReceivedAt.Before(r.SentAt.Truncate(time.Second)) {
		return r, false, false
	}
	return r, certain, ok
}

// ScanAccountReplies stores replies to account deletion emails and tidies
// them as inbox.account_replies says: move to the archive folder (default),
// mark read, or leave. It does nothing, and sends no IMAP command, when no
// request is waiting. It returns the number of new replies.
func (m *Monitor) ScanAccountReplies(ctx context.Context, store *history.Store, days int) (int, error) {
	reqs, err := store.SentAccountRequestsSince(time.Now().AddDate(0, 0, -max(days, 1)))
	if err != nil || len(reqs) == 0 {
		return 0, err
	}
	matcher := newAccountMatcher(reqs)
	emails, err := m.fetchMatching(ctx, m.config.Folder, days, func(e Email) bool { _, ok := matcher.match(e); return ok })
	if err != nil {
		return 0, err
	}

	fresh := 0
	var uids []uint32
	for i := range emails {
		e := &emails[i]
		req, certain, ok := matcher.matchHow(*e)
		if !ok {
			continue
		}
		c := ClassifyResponse(e)
		if !certain && c.Type == ResponseUnknown {
			continue // a domain guess that says nothing about a request: a newsletter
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
	return fresh, nil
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
	switch m.config.AccountRepliesMode() {
	case config.AccountRepliesLeave:
		return nil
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
