// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

// ScanOptions picks what ScanAndStore reads and how it treats replies it
// has seen before.
type ScanOptions struct {
	Days int
	// IncludeArchive also reads the archive folder, where earlier scans
	// moved replies (the web UI's scans; `delistd monitor` reads INBOX only).
	IncludeArchive bool
	// Reclassify re-runs the classifier on replies already stored and
	// updates them in place (the web UI's rescan).
	Reclassify bool
}

// ScanResult is what one ScanAndStore found.
type ScanResult struct {
	Summary  Summary              // every broker reply found, by type
	New      []ClassifiedResponse // replies stored for the first time
	Updated  int                  // stored replies reclassified (Reclassify only)
	Archived int
	// AccountReplies counts new replies to account deletion emails.
	AccountReplies int
}

// ScanAndStore fetches broker replies from a connected inbox, classifies
// them and stores new ones in the history, attributing each to the profile
// that emailed that broker (a shared inbox serves several profiles). New
// replies also advance the broker's pipeline status; replies seen before
// don't, so a re-scan can't undo progress made since. With AutoArchive, the
// INBOX replies are moved to the archive folder afterwards.
func (m *Monitor) ScanAndStore(ctx context.Context, store *history.Store, opt ScanOptions) (ScanResult, error) {
	var res ScanResult
	m.LoadThreads(store)
	// One fetch of the configured folder serves both scans: it keeps mail from
	// a broker or matching an account request, then each scan takes its share.
	matcher, err := loadAccountMatcher(store, opt.Days)
	if err != nil {
		log.Printf("Warning: failed to scan account replies: %v", err)
	}
	keep := fromBroker
	if matcher != nil {
		keep = func(e Email) bool { return fromBroker(e) || matcher.matches(e) }
	}
	fetched, err := m.fetchMatching(ctx, m.config.Folder, opt.Days, keep)
	if err != nil {
		return res, fmt.Errorf("failed to fetch emails from %s: %w", m.config.Email, err)
	}
	var emails, accountMail []Email
	for _, e := range fetched {
		if fromBroker(e) {
			emails = append(emails, e)
		}
		if matcher != nil && matcher.matches(e) {
			accountMail = append(accountMail, e)
		}
	}
	// Only INBOX UIDs are archived: ArchiveEmails applies them to INBOX,
	// where an archive-folder UID would name some other message.
	nInbox := len(emails)
	if opt.IncludeArchive && m.config.ArchiveFolder != "" {
		archived, err := m.FetchBrokerEmailsFromFolder(ctx, m.config.ArchiveFolder, opt.Days)
		if err != nil {
			log.Printf("Warning: failed to fetch from archive folder %s: %v", m.config.ArchiveFolder, err)
		}
		emails = append(emails, archived...)
	}

	var all []ClassifiedResponse
	var inboxUIDs []uint32
	for i := range emails {
		classified, outcome, err := RecordReply(store, &emails[i], opt.Reclassify)
		if err != nil {
			log.Printf("Warning: failed to store broker response for %s: %v", emails[i].BrokerID, err)
		} else if i < nInbox && emails[i].UID > 0 {
			// a reply that failed to store stays in INBOX for the next scan,
			// which `delistd monitor` reads and the archive folder isn't
			inboxUIDs = append(inboxUIDs, emails[i].UID)
		}
		all = append(all, classified)
		switch outcome {
		case ReplyNew:
			res.New = append(res.New, classified)
		case ReplyUpdated:
			res.Updated++
		}
	}
	res.Summary = SummarizeResponses(all)

	if m.config.AutoArchive && len(inboxUIDs) > 0 {
		if err := m.EnsureFolderExists(m.config.ArchiveFolder); err != nil {
			log.Printf("Warning: could not create archive folder %s: %v", m.config.ArchiveFolder, err)
		} else if err := m.ArchiveEmails(inboxUIDs, m.config.ArchiveFolder); err != nil {
			log.Printf("Warning: could not archive emails: %v", err)
		} else {
			res.Archived = len(inboxUIDs)
			// archived mail has left the folder; the account scan used to
			// fetch afterwards and never saw it, and still must not tidy a
			// message that now lives elsewhere (UIDs of the rest stay valid)
			moved := make(map[uint32]bool, len(inboxUIDs))
			for _, u := range inboxUIDs {
				moved[u] = true
			}
			accountMail = slices.DeleteFunc(accountMail, func(e Email) bool { return moved[e.UID] })
		}
	}
	if matcher != nil {
		res.AccountReplies = m.recordAccountReplies(store, matcher, accountMail)
	}
	return res, nil
}

// ReplyOutcome is what RecordReply did with a reply.
type ReplyOutcome int

const (
	ReplySeen    ReplyOutcome = iota // already stored, left as is
	ReplyNew                         // stored for the first time
	ReplyUpdated                     // already stored, reclassified
)

// RecordReply classifies one broker reply and stores it (see ScanAndStore).
func RecordReply(store *history.Store, e *Email, reclassify bool) (ClassifiedResponse, ReplyOutcome, error) {
	profileID, err := store.ResolveProfileForReply(e.BrokerID, append([]string{e.InReplyTo}, e.References...))
	if err != nil {
		profileID = history.DefaultProfileID
	}
	return RecordReplyForProfile(store, e, profileID, reclassify)
}

// RecordReplyForProfile stores a reply under an already resolved owner. Scoped
// callers must resolve/validate ownership first; this avoids resolving it again
// after a concurrent send by another profile.
func RecordReplyForProfile(store *history.Store, e *Email, profileID string, reclassify bool) (ClassifiedResponse, ReplyOutcome, error) {
	classified := ClassifyResponse(e)
	unverified := markUnverified(store, profileID, e, &classified)
	body := e.Body
	if body == "" {
		body = e.HTMLBody
	}

	if reclassify {
		existing, err := store.FindBrokerResponseBySubject(profileID, e.BrokerID, e.Subject, e.ReceivedAt)
		if err != nil {
			return classified, ReplySeen, err
		}
		if existing != nil && existing.Reviewed {
			// a person already accepted this one: don't flag it again, but
			// it may predate the two "asks for" flags
			return classified, ReplySeen, store.SetBrokerResponseAsks(existing.ID, existing.ProfileID, classified.AsksForAdID, classified.AsksForIDDoc)
		}
		if existing != nil {
			if err := store.UpdateBrokerResponseClassification(existing.ID, existing.ProfileID, string(classified.Type),
				classified.FormURL, classified.ConfirmURL, classified.Confidence, classified.NeedsReview); err != nil {
				return classified, ReplySeen, err
			}
			if err := store.SetBrokerResponseUnverified(existing.ID, existing.ProfileID, unverified, classified.HeldReason); err != nil {
				return classified, ReplySeen, err
			}
			if err := store.SetBrokerResponseAsks(existing.ID, existing.ProfileID, classified.AsksForAdID, classified.AsksForIDDoc); err != nil {
				return classified, ReplySeen, err
			}
			if existing.EmailBody == "" && body != "" {
				if err := store.UpdateBrokerResponseBody(existing.ID, existing.ProfileID, body); err != nil {
					return classified, ReplyUpdated, err
				}
			}
			if settles(classified.Type) {
				if err := store.ResolveFinalReply(profileID, e.BrokerID, true); err != nil {
					return classified, ReplyUpdated, err
				}
			}
			return classified, ReplyUpdated, nil
		}
	}

	inserted, err := store.AddBrokerResponseIfNew(&history.BrokerResponse{
		ProfileID:    profileID,
		BrokerID:     e.BrokerID,
		BrokerName:   e.BrokerName,
		ResponseType: string(classified.Type),
		EmailFrom:    e.From,
		EmailSubject: e.Subject,
		EmailBody:    body,
		FormURL:      classified.FormURL,
		ConfirmURL:   classified.ConfirmURL,
		Confidence:   classified.Confidence,
		NeedsReview:  classified.NeedsReview,
		Unverified:   unverified,
		HeldReason:   classified.HeldReason,
		AsksAdID:     classified.AsksForAdID,
		AsksIDDoc:    classified.AsksForIDDoc,
		MessageID:    e.MessageID,
		ReceivedAt:   e.ReceivedAt,
	})
	if err != nil {
		return classified, ReplySeen, err
	}
	if !inserted {
		if settles(classified.Type) {
			err = store.ResolveFinalReply(profileID, e.BrokerID, true)
		}
		return classified, ReplySeen, err
	}
	// No matching request row is fine: the reply still counts.
	if settles(classified.Type) {
		if err := store.ResolveFinalReply(profileID, e.BrokerID, false); err != nil {
			return classified, ReplyNew, err
		}
	}
	if classified.Type == ResponseNoData {
		return classified, ReplyNew, nil
	}
	if bs, err := store.GetBrokerStatus(profileID, e.BrokerID); err == nil && !unverified &&
		!e.ReceivedAt.Before(bs.LastSent.Truncate(time.Second)) {
		// a reply older than the latest send answers an earlier request, not
		// the re-sent one (mail dates have whole seconds, hence the truncate)
		_ = store.UpdatePipelineStatus(profileID, e.BrokerID, pipelineStatusFor(classified.Type))
	}
	return classified, ReplyNew, nil
}

// settles: the reply ends the request, so older open tasks for it are done.
func settles(t ResponseType) bool { return t == ResponseSuccess || t == ResponseNoData }

func pipelineStatusFor(t ResponseType) history.PipelineStatus {
	switch t {
	case ResponseSuccess:
		return history.PipelineConfirmed
	case ResponseNoData:
		return history.PipelineNoData
	case ResponseFormRequired:
		return history.PipelineFormRequired
	case ResponseConfirmationRequired:
		return history.PipelineAwaitingConfirmation
	case ResponseRejected:
		return history.PipelineRejected
	default:
		return history.PipelineAwaitingResponse
	}
}
