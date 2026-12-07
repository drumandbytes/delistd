package accountmail

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
)

type fakeSender struct {
	got []email.Message
	err error
}

func (f *fakeSender) Send(_ context.Context, m email.Message) email.Result {
	f.got = append(f.got, m)
	if f.err != nil {
		return email.Result{Error: f.err}
	}
	return email.Result{Success: true, MessageID: "<sent@delistd>"}
}

func setup(t *testing.T) (*config.Config, *history.Store, config.NamedProfile) {
	t.Helper()
	s, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	on := true
	cfg := &config.Config{Social: config.SocialPrefs{Enabled: &on, Email: true},
		Email: config.EmailConfig{From: "jane@example.com", SMTP: config.SMTPConfig{Host: "smtp.example.com"}}}
	np := config.NamedProfile{ID: "default", Profile: config.Profile{FirstName: "Jane", LastName: "Doe", Country: "LV"}}
	return cfg, s, np
}

func TestCheckAndSend(t *testing.T) {
	cfg, store, np := setup(t)

	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Fatal("allowed to email an account that isn't marked")
	}
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, err := Check(cfg, store, np, "kick")
	if err != nil || p.Email == nil {
		t.Fatalf("Check: %v", err)
	}
	cfg.Social.Email = false
	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Fatal("allowed while social.email is off")
	}
	cfg.Social.Email = true
	if _, err := Check(cfg, store, np, "facebook"); err == nil {
		t.Fatal("allowed for an entry without an email route")
	}

	fs := &fakeSender{}
	rec, err := Send(context.Background(), cfg, store, fs, np, p, "Subject", "Body")
	if err != nil || rec.MessageID != "<sent@delistd>" || len(fs.got) != 1 || fs.got[0].To != p.Email.Address {
		t.Fatalf("Send: %+v %v %v", rec, err, fs.got)
	}
	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Error("second email allowed inside the cooldown")
	}

	cfg.Options.DryRun = true
	if _, err := Send(context.Background(), cfg, store, fs, np, p, "S", "B"); err == nil {
		t.Error("sent during dry run")
	}
}

func TestSendFailureIsStoredAndReturned(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	rec, err := Send(context.Background(), cfg, store, &fakeSender{err: errors.New("550 rejected")}, np, p, "S", "B")
	if err == nil || rec.Status != "failed" {
		t.Fatalf("got %+v, %v", rec, err)
	}
	if _, err := Check(cfg, store, np, "kick"); err != nil {
		t.Errorf("a failed send must not start the cooldown: %v", err)
	}
}
