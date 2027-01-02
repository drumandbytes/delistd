// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/drumandbytes/delistd/internal/history"
)

// privacyPlatforms answer data requests on a company's behalf from their own
// domain, so their mail names no broker.
var privacyPlatforms = []string{
	"onetrust.com", "zendesk.com", "freshdesk.com", "atlassian.net", "atlassian.com", "transcend.io",
	"datagrail.io", "trustarc.com", "securiti.ai", "ketch.com", "osano.com",
}

var privacySubject = regexp.MustCompile(`(?i)privacy|data (subject|request|protection|deletion)|erasure|delet|opt.?out|gdpr|ccpa|dsar|your request|ticket|case #`)

// looksLikeReply is a cheap envelope check for mail that may answer a request
// but matched no broker: a privacy platform's domain or a privacy-ish subject.
// It only decides what is offered to a person, never what is stored.
func looksLikeReply(e Email) bool {
	for _, p := range privacyPlatforms {
		if hostIs(e.FromDomain, p) {
			return true
		}
	}
	return privacySubject.MatchString(e.Subject)
}

func (m *Monitor) unmatchedKeep(store *history.Store, days int) (func(Email) bool, error) {
	matcher, err := loadAccountMatcher(store, days)
	if err != nil {
		return nil, err
	}
	return func(e Email) bool {
		_, filed := m.threads[history.NormalizeMessageID(e.MessageID)] // attached before and left in INBOX
		return !e.Own && !fromBroker(e) && e.MessageID != "" && !filed && looksLikeReply(e) && (matcher == nil || !matcher.matches(e))
	}, nil
}

// Unmatched returns recent INBOX mail that looks like a reply to a request but
// matched no broker, with bodies, for a person to attach to one (AttachReply).
// Nothing is stored.
func (m *Monitor) Unmatched(ctx context.Context, store *history.Store, days int) ([]Email, error) {
	m.LoadThreads(store)
	keep, err := m.unmatchedKeep(store, days)
	if err != nil {
		return nil, err
	}
	return m.fetchMatching(ctx, m.config.Folder, days, keep)
}

// ErrNoSuchReply is AttachReply finding no unmatched message with that id.
var ErrNoSuchReply = errors.New("no unmatched message with that Message-ID")

// AttachReply files the message with this Message-ID under brokerID as if that
// broker had sent it. A person chose the broker, so the sender counts as
// vouched for; the reply's own Message-ID is kept so its thread matches later.
func (m *Monitor) AttachReply(ctx context.Context, store *history.Store, days int, messageID, brokerID string) (ClassifiedResponse, error) {
	var target string
	for _, b := range m.brokers {
		if b.ID == brokerID {
			target = b.Name
			break
		}
	}
	if target == "" {
		return ClassifiedResponse{}, fmt.Errorf("unknown broker %q", brokerID)
	}
	m.LoadThreads(store)
	keep, err := m.unmatchedKeep(store, days)
	if err != nil {
		return ClassifiedResponse{}, err
	}
	want := history.NormalizeMessageID(messageID)
	emails, err := m.fetchMatching(ctx, m.config.Folder, days, func(e Email) bool {
		return history.NormalizeMessageID(e.MessageID) == want && keep(e)
	})
	if err != nil {
		return ClassifiedResponse{}, err
	}
	if len(emails) == 0 {
		return ClassifiedResponse{}, ErrNoSuchReply
	}
	e := emails[0]
	e.BrokerID, e.BrokerName, e.ManualMatch = brokerID, target, true
	profileID, err := store.ResolveProfileForReply(brokerID, append([]string{e.InReplyTo}, e.References...))
	if err != nil {
		profileID = history.DefaultProfileID
	}
	classified, _, err := RecordReplyForProfile(store, &e, profileID, false)
	if err != nil {
		return classified, err
	}
	// a later --reclassify cannot know a person vouched for it, so pin the verdict
	if classified.Type == ResponseSuccess || classified.Type == ResponseNoData {
		if r, err := store.FindBrokerResponseBySubject(profileID, brokerID, e.Subject, e.ReceivedAt); err == nil && r != nil {
			_ = store.MarkBrokerResponseReviewed(r.ID, profileID)
		}
	}
	if m.config.AutoArchive && e.UID > 0 {
		err := m.EnsureFolderExists(m.config.ArchiveFolder)
		if err == nil {
			err = m.ArchiveEmails([]uint32{e.UID}, m.config.ArchiveFolder)
		}
		if err != nil {
			log.Printf("Warning: could not archive the attached reply: %v", err)
		}
	}
	return classified, nil
}

// Snippet is the start of a mail's text on one line, n characters at most.
func Snippet(e Email, n int) string {
	body := strings.Join(strings.Fields(e.Body), " ")
	if r := []rune(body); len(r) > n {
		return string(r[:n]) + "…"
	}
	return body
}
