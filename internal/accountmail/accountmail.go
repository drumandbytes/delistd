// Package accountmail writes and sends account deletion emails for the
// checklist entries that have a verified email route. Sending is always an
// explicit act (a click or --send); no unattended path calls it.
package accountmail

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
)

// Cooldown stops a second email to the same service soon after the first.
const Cooldown = 25 * 24 * time.Hour

// Sender is the part of email.SMTPSender that sending needs.
type Sender interface {
	Send(ctx context.Context, msg email.Message) email.Result
}

// Check says whether the profile may email this service now, returning the
// entry as it applies in the profile's country. The error is meant to be
// shown to the person.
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
	marks, err := store.AccountMarks(np.ID)
	if err != nil {
		return zero, err
	}
	if marks[p.ID] != history.AccountHave {
		return zero, fmt.Errorf("mark %s as an account you have before emailing it", p.Name)
	}
	reqs, err := store.AccountRequests(np.ID)
	if err != nil {
		return zero, err
	}
	if last, ok := reqs[p.ID]; ok && last.Status == "sent" && time.Since(last.SentAt) < Cooldown {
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
// recipient can't be changed) and records the request, sent or failed.
// A failed send is returned as an error and also stored.
func Send(ctx context.Context, cfg *config.Config, store *history.Store, sender Sender, np config.NamedProfile, p social.Platform, subject, body string) (*history.AccountRequest, error) {
	if cfg.Options.DryRun {
		return nil, errors.New("sending is disabled while options.dry_run is true")
	}
	from := cfg.EmailForProfile(np)
	if !from.Configured() {
		return nil, errors.New("no sending account is set up")
	}
	if limit := dailyLimit(cfg); limit > 0 {
		if n, err := store.CountSentSince(np.ID, time.Now().Add(-24*time.Hour)); err == nil && n >= limit {
			return nil, fmt.Errorf("daily limit of %d emails reached; try again later", limit)
		}
	}
	res := sender.Send(ctx, email.Message{To: p.Email.Address, From: from.From, Subject: subject, Body: body})
	rec := &history.AccountRequest{ProfileID: np.ID, PlatformID: p.ID, To: p.Email.Address, Subject: subject, Body: body,
		MessageID: res.MessageID, Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now()}
	if !res.Success {
		rec.Status, rec.Error = "failed", "unknown error"
		if res.Error != nil {
			rec.Error = res.Error.Error()
		}
	}
	if err := store.AddAccountRequest(rec); err != nil {
		return rec, err
	}
	if !res.Success {
		return rec, errors.New(rec.Error)
	}
	return rec, nil
}

// MarkSent records an email the person sent from their own mail app.
func MarkSent(store *history.Store, np config.NamedProfile, p social.Platform, subject, body string) (*history.AccountRequest, error) {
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

// Note says where an emailed request stands, in words.
func Note(r history.AccountRequest) string {
	switch r.ReplyType {
	case "":
		return "Emailed " + r.SentAt.Format("2 Jan") + ", waiting for a reply"
	case "success":
		return "They say it is deleted"
	case "no_data_held":
		return "They hold no data on you"
	case "confirmation_required":
		return "Needs you: they want a confirmation"
	case "form_required":
		return "Needs you: they want a form filled in"
	case "rejected":
		return "They refused"
	case "pending":
		return "They are working on it"
	case "bounced":
		return "The email bounced"
	}
	return "They replied; read it"
}
