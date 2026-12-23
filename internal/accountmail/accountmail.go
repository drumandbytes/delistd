// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package accountmail writes and sends account deletion emails for the
// checklist entries that have a verified email route. Sends only on a click
// or --send; nothing unattended calls it.
package accountmail

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
)

// Cooldown stops a second email to the same service soon after the first.
const Cooldown = 25 * 24 * time.Hour

// mu serializes check-then-record, so two clicks (or the CLI and the web UI)
// can't both pass the cooldown before either is stored.
// ponytail: one process-wide lock, held across the SMTP call; per-profile if sends ever queue up.
var mu sync.Mutex

// unrecorded holds sends whose history row could not be saved, so Check can
// still refuse a second email to the same service. Check runs without mu.
// The store's journal covers a restart.
var (
	unrecordedMu sync.Mutex
	unrecorded   = map[string]time.Time{}
)

// Check says whether the profile may email this service now, returning the
// entry as it applies in the profile's country. The error text is user-facing.
func Check(cfg *config.Config, store *history.Store, np config.NamedProfile, platformID string) (social.Platform, error) {
	var zero social.Platform
	if cfg == nil || !cfg.Social.On() || !cfg.Social.Email {
		return zero, errors.New("account emails are turned off (set social.email, or tick it in Settings)")
	}
	if store == nil {
		return zero, errors.New("history store unavailable")
	}
	p, ok := social.ByID(platformID)
	if !ok {
		return zero, fmt.Errorf("no checklist entry %q", platformID)
	}
	code, _ := country.Code(np.Country)
	p, ok = p.For(code)
	if !ok || p.Email == nil {
		return zero, fmt.Errorf("%s has no email route for your country", p.Name)
	}
	unrecordedMu.Lock()
	at, ok := unrecorded[np.ID+"\x00"+p.ID]
	unrecordedMu.Unlock()
	if ok && time.Since(at) < Cooldown {
		return zero, fmt.Errorf("%s was emailed on %s but the record could not be saved; wait for a reply or 25 days", p.Name, at.Format("2006-01-02"))
	}
	if at, ok := store.UnrecordedSendSince("account", np.ID, p.ID); ok {
		return zero, fmt.Errorf("%s was emailed on %s but the record could not be saved; wait for a reply or 25 days", p.Name, at.Format("2006-01-02"))
	}
	marks, err := store.AccountMarks(np.ID)
	if err != nil {
		return zero, err
	}
	if marks[p.ID] != history.AccountHave {
		return zero, fmt.Errorf("mark %s as an account you have before emailing it", p.Name)
	}
	reqs, err := store.SentAccountRequests(np.ID)
	if err != nil {
		return zero, err
	}
	if last, ok := reqs[p.ID]; ok && time.Since(last.SentAt) < Cooldown {
		return zero, fmt.Errorf("%s was emailed on %s; wait for a reply or 25 days", p.Name, last.SentAt.Format("2006-01-02"))
	}
	return p, nil
}

// Person describes the profile for a draft, with the login stored for it.
func Person(np config.NamedProfile, login string) social.Person {
	code, _ := country.Code(np.Country)
	name := np.FirstName
	if np.LastName != "" {
		name += " " + np.LastName
	}
	return social.Person{Name: name, Login: login, Phone: np.Phone, Country: code}
}

// Send mails subject and body to the entry's verified address (the
// recipient can't be changed) and records the request: sent, failed or
// unconfirmed. The last two are returned as errors and also stored. A send that
// went out, or may have, but could not be recorded returns the record and
// email.ErrSentNotRecorded.
func Send(ctx context.Context, cfg *config.Config, store *history.Store, sender email.Sender, np config.NamedProfile, p social.Platform, subject, body string) (*history.AccountRequest, error) {
	if cfg.Options.DryRun {
		return nil, errors.New("sending is disabled while options.dry_run is true")
	}
	from := cfg.EmailForProfile(np)
	if !from.Configured() {
		return nil, errors.New("no sending account is set up")
	}
	mu.Lock()
	defer mu.Unlock()
	if _, err := Check(cfg, store, np, p.ID); err != nil {
		return nil, err
	}
	if limit := dailyLimit(cfg); limit > 0 {
		n, err := store.CountSentSinceProfiles(cfg.MailboxProfileIDs(np), time.Now().Add(-24*time.Hour))
		if err != nil {
			return nil, err
		}
		if n >= limit {
			return nil, fmt.Errorf("daily limit of %d emails reached; try again later", limit)
		}
	}
	res := sender.Send(ctx, email.Message{To: p.Email.Address, From: from.From, Subject: subject, Body: body})
	rec := &history.AccountRequest{ProfileID: np.ID, PlatformID: p.ID, To: p.Email.Address, Subject: subject, Body: body,
		MessageID: res.MessageID, Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now()}
	if !res.Success {
		rec.Status, rec.Error = "failed", "unknown error"
		if res.Uncertain {
			rec.Status = string(history.StatusUnconfirmed)
		}
		if res.Error != nil {
			rec.Error = res.Error.Error()
		}
	}
	err := addWithRetry(store, rec)
	// ponytail: an unconfirmed send that cannot be stored is held in memory only
	definitelyNotSent := !res.Success && !res.Uncertain
	// an unconfirmed send that was stored is still an error to the caller
	if definitelyNotSent || (!res.Success && err == nil) {
		return rec, errors.New(rec.Error) // the send failure matters more than a lost failure row
	}
	if err != nil {
		// The mail is out. Remember it here so the cooldown holds even though
		// the history does not know, and say so distinctly: a retry would mail twice.
		unrecordedMu.Lock()
		unrecorded[np.ID+"\x00"+p.ID] = rec.SentAt
		unrecordedMu.Unlock()
		if res.Success {
			if jerr := store.JournalUnrecordedAccount(rec); jerr != nil {
				log.Printf("could not journal the unrecorded send to %s: %v", p.ID, jerr)
			}
		}
		return rec, fmt.Errorf("%w: %w", email.ErrSentNotRecorded, err)
	}
	return rec, nil
}

// recordRetryDelay is a var so tests need not wait.
var recordRetryDelay = 200 * time.Millisecond

func addWithRetry(store *history.Store, rec *history.AccountRequest) (err error) {
	for i := range 3 {
		if i > 0 {
			time.Sleep(recordRetryDelay * time.Duration(i))
		}
		if err = store.AddAccountRequest(rec); err == nil {
			return nil
		}
	}
	return err
}

// MarkSent records an email the person sent from their own mail app.
func MarkSent(cfg *config.Config, store *history.Store, np config.NamedProfile, p social.Platform, subject, body string) (*history.AccountRequest, error) {
	mu.Lock()
	defer mu.Unlock()
	if _, err := Check(cfg, store, np, p.ID); err != nil {
		return nil, err
	}
	rec := &history.AccountRequest{ProfileID: np.ID, PlatformID: p.ID, To: p.Email.Address, Subject: subject, Body: body,
		Method: history.AccountMailManual, Status: "sent", SentAt: time.Now()}
	return rec, store.AddAccountRequest(rec)
}

func dailyLimit(cfg *config.Config) int {
	if cfg.Options.DailySendLimit > 0 {
		return cfg.Options.DailySendLimit
	}
	return config.DefaultDailySendLimit
}
