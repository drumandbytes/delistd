// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/oauth"
	"github.com/drumandbytes/delistd/internal/template"
)

// MaxAuthFailures in a row stop a batch: the account or password is wrong and
// every further attempt would only add to the provider's lockout counter.
const MaxAuthFailures = 3

// StopReason says why a batch ended before the list did.
type StopReason int

const (
	StopNone       StopReason = iota // the whole list was handled
	StopCancelled                    // the context ended
	StopDailyLimit                   // the budget was used up
	StopAuth                         // MaxAuthFailures authentication failures in a row
)

// Batch sends removal requests to a list of brokers one by one. The CLI's
// `send` and the web UI's "Send all" job both run on it, so they cannot drift
// apart on skipping, the daily budget, the auth cutoff or the pacing.
type Batch struct {
	Sender   *SMTPSender
	Engine   *template.Engine
	Template string // the configured request letter
	// FollowUp lets a broker whose last request went unanswered past its
	// deadline get a follow-up letter instead (options.followup); needs Store.
	FollowUp bool
	Profile  config.NamedProfile
	From     string

	// Store, when set, keeps a durable journal of sends that went out but
	// could not be recorded, and skips brokers it lists, across restarts.
	Store *history.Store
	// Record stores each attempt that produced a history record; nil stores nothing.
	Record func(*history.Record) error
	// RateLimit is the pause between attempts that sent or failed at the server.
	RateLimit time.Duration
	// SendTimeout bounds one attempt; zero means no bound beyond the context.
	SendTimeout time.Duration
	// Budget is how many emails may still be sent; negative means no limit.
	Budget int
	// Attempt replaces the real send (a dry run renders only); nil means SendRemoval.
	Attempt func(ctx context.Context, b broker.Broker) (*history.Record, error)

	// Before runs ahead of each attempt, Skipped for brokers with no email
	// address, After once an attempt is settled.
	Before  func(i int, b broker.Broker, sent, failed int)
	Skipped func(i int, b broker.Broker)
	After   func(Attempt)
}

// Attempt is what happened to one broker.
type Attempt struct {
	Index        int
	Broker       broker.Broker
	Record       *history.Record // nil when nothing was attempted (a render failure)
	Err          error           // the render failure, if any
	RecordErr    error           // storing the record failed
	Sent, Failed int             // running totals including this attempt
}

// BatchResult summarises a run. Failed includes the Unconfirmed sends.
type BatchResult struct {
	Sent, Failed, Skipped int
	Unconfirmed           int
	Stop                  StopReason
	Left                  int // brokers not handled when it stopped early
}

func (b *Batch) Run(ctx context.Context, brokers []broker.Broker) BatchResult {
	var res BatchResult
	authFails := 0
	// Sends that fail to record during this run are caught by
	// SentButUnrecorded, so the journal needs reading only once.
	var journaled map[string]time.Time
	if b.Store != nil {
		journaled = b.Store.UnrecordedSendsSince("broker", b.Profile.ID)
	}
	for i, br := range brokers {
		if ctx.Err() != nil {
			res.Stop, res.Left = StopCancelled, len(brokers)-i
			return res
		}
		// Nothing to send to (defunct, or "use the web form" in the notes):
		// skip rather than burn a daily slot on a guaranteed failure.
		if strings.TrimSpace(br.Email) == "" {
			res.Skipped++
			if b.Skipped != nil {
				b.Skipped(i, br)
			}
			continue
		}
		// sent earlier in this process but never recorded: the history would
		// let it go out again
		if SentButUnrecorded(b.Profile.ID, br.ID) || !journaled[br.ID].IsZero() {
			log.Printf("Skipping %s: already emailed, but the record could not be saved", br.Name)
			res.Skipped++
			continue
		}
		if b.Budget >= 0 && res.Sent+res.Unconfirmed >= b.Budget {
			res.Stop, res.Left = StopDailyLimit, len(brokers)-i
			return res
		}
		if b.Before != nil {
			b.Before(i, br, res.Sent, res.Failed)
		}

		rec, err := b.attempt(ctx, br)
		at := Attempt{Index: i, Broker: br, Record: rec, Err: err}
		if err != nil {
			res.Failed++
			at.Sent, at.Failed = res.Sent, res.Failed
			b.after(at)
			continue
		}
		if b.Record != nil {
			at.RecordErr = recordWithRetry(b.Profile.ID, rec, b.Record, b.Store)
		}
		if rec.Status == history.StatusSent {
			res.Sent++
			authFails = 0
		} else {
			res.Failed++
			if rec.Status == history.StatusUnconfirmed {
				res.Unconfirmed++ // it may have used a slot of the daily cap
			}
			if isAuthFailureText(rec.Error) {
				authFails++
			}
		}
		at.Sent, at.Failed = res.Sent, res.Failed
		b.after(at)
		if authFails >= MaxAuthFailures {
			res.Stop, res.Left = StopAuth, len(brokers)-i-1
			return res
		}
		if i < len(brokers)-1 && b.RateLimit > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(b.RateLimit):
			}
		}
	}
	return res
}

// isAuthFailureText is true for the stored error of a failed login (see
// sanitizeSMTPError), not for any text that happens to contain "auth": a
// broker's "not authorized to relay" says nothing about our account.
func isAuthFailureText(text string) bool {
	return text == authFailedText || text == authNeedsTLSText || text == oauth.ErrReauth.Error()
}

// ErrSentNotRecorded means the email went out but saving its history record
// failed, so it must not be treated as a failed send or be retried.
var ErrSentNotRecorded = errors.New("sent but not recorded")

var (
	unrecordedMu   sync.Mutex
	unrecordedSent = map[string]time.Time{}
	// recordRetryDelay is a var so tests need not wait.
	recordRetryDelay = 200 * time.Millisecond
)

// SentButUnrecorded reports whether this process sent profileID's request to
// brokerID within the resend cooldown without managing to record it. In
// memory only; Batch.Store adds the journal that survives a restart.
func SentButUnrecorded(profileID, brokerID string) bool {
	unrecordedMu.Lock()
	defer unrecordedMu.Unlock()
	at, ok := unrecordedSent[profileID+"\x00"+brokerID]
	return ok && time.Since(at) < history.ResendCooldown
}

// recordWithRetry saves rec, trying a few times (a locked database usually
// clears in moments). A sent email that still cannot be saved is remembered
// in memory and reported as ErrSentNotRecorded.
func recordWithRetry(profileID string, rec *history.Record, record func(*history.Record) error, store *history.Store) error {
	var err error
	for i := range 3 {
		if i > 0 {
			time.Sleep(recordRetryDelay * time.Duration(i))
		}
		if err = record(rec); err == nil {
			return nil
		}
	}
	if !rec.Status.MayHaveGone() {
		return err
	}
	unrecordedMu.Lock()
	unrecordedSent[profileID+"\x00"+rec.BrokerID] = time.Now()
	unrecordedMu.Unlock()
	// the journal replays as "sent", which an unconfirmed send is not
	if store != nil && rec.Status == history.StatusSent {
		if rec.ProfileID == "" {
			rec.ProfileID = profileID
		}
		// durable: a restart must not mail this broker again
		if jerr := store.JournalUnrecordedSend(rec); jerr != nil {
			log.Printf("could not journal the unrecorded send to %s: %v", rec.BrokerID, jerr)
		}
	}
	return fmt.Errorf("%w: %w", ErrSentNotRecorded, err)
}

func (b *Batch) after(a Attempt) {
	if b.After != nil {
		b.After(a)
	}
}

// Letter is what the batch sends to br.
func (b *Batch) Letter(br broker.Broker) Letter {
	return ChooseLetter(b.Store, b.FollowUp, b.Template, b.Profile.ID, br, time.Now())
}

func (b *Batch) attempt(ctx context.Context, br broker.Broker) (*history.Record, error) {
	if b.SendTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, b.SendTimeout)
		defer cancel()
	}
	if b.Attempt != nil {
		return b.Attempt(ctx, br)
	}
	return SendRemoval(ctx, b.Sender, b.Engine, b.Letter(br), b.Profile, b.From, br)
}
