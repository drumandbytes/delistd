// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package accountmail

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
)

func mustPlatform(t *testing.T, id string) social.Platform {
	t.Helper()
	p, ok := social.ByID(id)
	if !ok {
		t.Fatalf("no entry %q", id)
	}
	return p
}

func TestCheckRefusals(t *testing.T) {
	cfg, store, np := setup(t)
	if _, err := Check(nil, store, np, "kick"); err == nil {
		t.Error("nil config allowed")
	}
	if _, err := Check(cfg, nil, np, "kick"); err == nil || !strings.Contains(err.Error(), "store") {
		t.Errorf("nil store: %v", err)
	}
	if _, err := Check(cfg, store, np, "no-such-entry"); err == nil || !strings.Contains(err.Error(), "no checklist entry") {
		t.Errorf("unknown id: %v", err)
	}
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	if _, err := Check(cfg, store, np, "kick"); err != nil {
		t.Fatal(err)
	}
	// a stale in-process record holds the cooldown even with no stored row
	key := np.ID + "\x00kick"
	unrecordedMu.Lock()
	unrecorded[key] = time.Now()
	unrecordedMu.Unlock()
	defer func() {
		unrecordedMu.Lock()
		delete(unrecorded, key)
		unrecordedMu.Unlock()
	}()
	if _, err := Check(cfg, store, np, "kick"); err == nil || !strings.Contains(err.Error(), "could not be saved") {
		t.Errorf("unrecorded cooldown ignored: %v", err)
	}
}

func TestPerson(t *testing.T) {
	np := config.NamedProfile{Profile: config.Profile{FirstName: "Jane", LastName: "Doe", Phone: "123", Country: "LV"}}
	p := Person(np, "jane_login")
	if p.Name != "Jane Doe" || p.Login != "jane_login" || p.Phone != "123" || p.Country != "LV" {
		t.Errorf("got %+v", p)
	}
	np.LastName = ""
	if got := Person(np, "x").Name; got != "Jane" {
		t.Errorf("name without last = %q", got)
	}
}

func TestSendPreconditions(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")

	cfg.Email = config.EmailConfig{}
	fs := &fakeSender{}
	if _, err := Send(context.Background(), cfg, store, fs, np, p, "S", "B"); err == nil || !strings.Contains(err.Error(), "no sending account") {
		t.Errorf("unconfigured: %v", err)
	}
	if len(fs.got) != 0 {
		t.Error("mail sent without an account")
	}
}

func TestSendDailyLimit(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	cfg.Options.DailySendLimit = 1
	if err := store.Add(&history.Record{ProfileID: np.ID, BrokerID: "b", BrokerName: "B", Email: "x@example.com",
		Status: history.StatusSent, SentAt: time.Now(), CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	fs := &fakeSender{}
	_, err := Send(context.Background(), cfg, store, fs, np, p, "S", "B")
	if err == nil || !strings.Contains(err.Error(), "daily limit of 1") {
		t.Fatalf("got %v", err)
	}
	if len(fs.got) != 0 {
		t.Error("mail sent over the daily limit")
	}
}

func TestMarkSent(t *testing.T) {
	cfg, store, np := setup(t)
	if _, err := MarkSent(cfg, store, np, mustPlatform(t, "kick"), "S", "B"); err == nil {
		t.Fatal("MarkSent allowed for an unmarked account")
	}
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, err := Check(cfg, store, np, "kick")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := MarkSent(cfg, store, np, p, "Subj", "Body")
	if err != nil || rec.Method != history.AccountMailManual || rec.Status != "sent" || rec.To != p.Email.Address {
		t.Fatalf("MarkSent: %+v %v", rec, err)
	}
	reqs, err := store.SentAccountRequests(np.ID)
	if err != nil || reqs["kick"].Subject != "Subj" || reqs["kick"].Method != history.AccountMailManual {
		t.Errorf("stored: %+v %v", reqs, err)
	}
	if _, err := MarkSent(cfg, store, np, p, "S", "B"); err == nil {
		t.Error("second MarkSent allowed inside the cooldown")
	}
}

func TestDailyLimitDefault(t *testing.T) {
	if got := dailyLimit(&config.Config{}); got != config.DefaultDailySendLimit {
		t.Errorf("default = %d", got)
	}
	c := &config.Config{}
	c.Options.DailySendLimit = 7
	if got := dailyLimit(c); got != 7 {
		t.Errorf("custom = %d", got)
	}
}
