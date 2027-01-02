// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package idrefusal

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
)

type fakeSender struct {
	got []email.Message
	res email.Result
}

func (f *fakeSender) Send(_ context.Context, m email.Message) email.Result {
	f.got = append(f.got, m)
	return f.res
}

func setup(t *testing.T, tmpl string) (*config.Config, *history.Store, config.NamedProfile, broker.Broker, *history.BrokerResponse) {
	t.Helper()
	s, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	sent := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	if tmpl != "" {
		if err := s.Add(&history.Record{ProfileID: "default", BrokerID: "acme", Template: tmpl, Status: history.StatusSent, SentAt: sent}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Email: config.EmailConfig{From: "jane@example.com", SMTP: config.SMTPConfig{Host: "smtp.example.com"}}}
	np := config.NamedProfile{ID: "default", Profile: config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Phone: "+49 30 1", Country: "DE"}}
	return cfg, s, np, broker.Broker{ID: "acme", Name: "Acme", Email: "privacy@acme.example", Website: "https://acme.example", Language: "de"},
		&history.BrokerResponse{ID: 1, ProfileID: "default", BrokerID: "acme", EmailFrom: "dpo@acme.example", EmailSubject: "AW: Antrag", AsksIDDoc: true, ReceivedAt: sent.Add(48 * time.Hour)}
}

func TestPlan(t *testing.T) {
	cfg, store, np, b, r := setup(t, "gdpr.de")
	d, err := Plan(cfg, store, np, r, b)
	if err != nil {
		t.Fatal(err)
	}
	if d.To != "dpo@acme.example" || d.Subject != "Re: Antrag" || d.Sent || !strings.Contains(d.Body, "2026-03-05") || !strings.Contains(d.Body, "Ausweisdokument") || strings.Contains(d.Body, "+49") {
		t.Errorf("draft: %+v", d)
	}
	r.Unverified = true
	if d, _ := Plan(cfg, store, np, r, b); !d.Unverified {
		t.Error("unverified reply not flagged")
	}

	// an AI provider's request was in English, so the refusal is too
	cfg, store, np, b, r = setup(t, "ai-provider")
	b.Category = "ai-provider"
	if d, err := Plan(cfg, store, np, r, b); err != nil || !strings.Contains(d.Body, "WHAT I ASK YOU TO DO") {
		t.Errorf("ai-provider: %v", err)
	}
}

func TestPlanRefusals(t *testing.T) {
	cfg, store, np, b, r := setup(t, "gdpr")
	not := *r
	not.AsksIDDoc = false
	other := *r
	other.ProfileID = "kid"
	for name, resp := range map[string]*history.BrokerResponse{"did not ask": &not, "another profile's": &other, "none": nil} {
		if _, err := Plan(cfg, store, np, resp, b); err == nil {
			t.Errorf("planned for: %s", name)
		}
	}
	foreign := *r
	foreign.EmailFrom = "x@elsewhere.example"
	noAddr := b
	noAddr.Email = ""
	if _, err := Plan(cfg, store, np, &foreign, noAddr); err == nil {
		t.Error("planned with no address of the broker's own")
	}
	for tmpl, want := range map[string]string{"": "no request", "ccpa": "ccpa"} {
		cfg, store, np, b, r := setup(t, tmpl)
		if _, err := Plan(cfg, store, np, r, b); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("template %q: %v", tmpl, err)
		}
	}
}

func TestSendOncePerRequest(t *testing.T) {
	cfg, store, np, b, r := setup(t, "gdpr")
	d, err := Plan(cfg, store, np, r, b)
	if err != nil {
		t.Fatal(err)
	}
	fs := &fakeSender{res: email.Result{Error: errors.New("smtp down")}}
	if _, err := Send(context.Background(), cfg, store, fs, np, d); err == nil {
		t.Fatal("failed send reported success")
	}
	fs.res = email.Result{Success: true, MessageID: "<1@x>"}
	if id, err := Send(context.Background(), cfg, store, fs, np, d); err != nil || id != "<1@x>" {
		t.Fatalf("retry after a failed send: %v", err)
	}
	if got := fs.got[1]; got.To != d.To || got.Body != d.Body || got.Subject != d.Subject {
		t.Errorf("sent something other than the preview: %+v", got)
	}
	if _, err := Send(context.Background(), cfg, store, fs, np, d); !errors.Is(err, history.ErrIDRefusalSent) {
		t.Errorf("second send: %v", err)
	}
	if d, _ := Plan(cfg, store, np, r, b); !d.Sent {
		t.Error("the preview does not say it was sent")
	}
	if err := Reset(store, d); err != nil {
		t.Fatal(err)
	}
	// may have been delivered: the slot stays taken
	fs.res = email.Result{Error: errors.New("no final reply"), Uncertain: true}
	if _, err := Send(context.Background(), cfg, store, fs, np, d); err == nil || !strings.Contains(err.Error(), "refuse-id <id> --reset") {
		t.Errorf("uncertain send: %v", err)
	}
	if d, _ := Plan(cfg, store, np, r, b); !d.Sent {
		t.Error("an uncertain send freed the slot")
	}
}
