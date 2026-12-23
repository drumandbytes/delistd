// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package accountmail

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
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

func TestCooldownSurvivesFailedRetry(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	if _, err := Send(context.Background(), cfg, store, &fakeSender{}, np, p, "S", "B"); err != nil {
		t.Fatal(err)
	}
	// a later failed row must not lift the cooldown
	if err := store.AddAccountRequest(&history.AccountRequest{ProfileID: np.ID, PlatformID: "kick", To: p.Email.Address, Subject: "S", Body: "B",
		Method: history.AccountMailSMTP, Status: "failed", Error: "boom", SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Error("cooldown lifted by a failed retry")
	}
	if _, err := Send(context.Background(), cfg, store, &fakeSender{}, np, p, "S", "B"); err == nil {
		t.Error("Send went through inside the cooldown")
	}
}

func TestLostFinalReplyStartsTheCooldown(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	relay := smtptest.Start(t)
	relay.AfterData("")
	ec := relay.Email("me@example.org")
	rec, err := Send(context.Background(), cfg, store, email.NewSMTPSender(ec.SMTP, ec.From), np, p, "S", "B")
	if err == nil || rec.Status != string(history.StatusUnconfirmed) {
		t.Fatalf("got %+v, %v", rec, err)
	}
	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Error("a second email is allowed after a lost reply")
	}
}

type slowSender struct {
	mu sync.Mutex
	n  int
}

func (s *slowSender) Send(_ context.Context, _ email.Message) email.Result {
	time.Sleep(50 * time.Millisecond)
	s.mu.Lock()
	s.n++
	s.mu.Unlock()
	return email.Result{Success: true, MessageID: "<m@delistd>"}
}

func TestConcurrentSendSendsOnce(t *testing.T) {
	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	fs := &slowSender{}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = Send(context.Background(), cfg, store, fs, np, p, "S", "B")
		}()
	}
	wg.Wait()
	if fs.n != 1 || (errs[0] == nil) == (errs[1] == nil) {
		t.Errorf("sent %d times, errors %v", fs.n, errs)
	}
}

// closingSender sends fine, then loses the history store before Send can record it.
type closingSender struct{ store *history.Store }

func (c closingSender) Send(context.Context, email.Message) email.Result {
	_ = c.store.Close()
	return email.Result{Success: true, MessageID: "<sent@delistd>"}
}

func TestSentButNotRecordedIsDistinctAndStillBlocksASecondEmail(t *testing.T) {
	old := recordRetryDelay
	recordRetryDelay = time.Millisecond
	defer func() {
		recordRetryDelay = old
		unrecordedMu.Lock()
		clear(unrecorded)
		unrecordedMu.Unlock()
	}()

	cfg, store, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	_, err := Send(context.Background(), cfg, store, closingSender{store}, np, p, "S", "B")
	if !errors.Is(err, email.ErrSentNotRecorded) {
		t.Fatalf("want ErrSentNotRecorded, got %v", err)
	}

	// a fresh store knows nothing of the send; the in-process record must stop a retry
	fresh, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fresh.Close() }()
	_ = fresh.SetAccountMark(np.ID, "kick", history.AccountHave)
	fs := &fakeSender{}
	if _, err := Send(context.Background(), cfg, fresh, fs, np, p, "S", "B"); err == nil || len(fs.got) != 0 {
		t.Fatalf("second email went out: err=%v sent=%d", err, len(fs.got))
	}
}

// A restart forgets process memory; the journal must still refuse the second
// email, and reopening the store replays the send into the history.
func TestUnrecordedAccountSendSurvivesRestart(t *testing.T) {
	old := recordRetryDelay
	recordRetryDelay = time.Millisecond
	defer func() { recordRetryDelay = old }()
	path := filepath.Join(t.TempDir(), "history.db")
	store, err := history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, np := setup(t)
	_ = store.SetAccountMark(np.ID, "kick", history.AccountHave)
	p, _ := Check(cfg, store, np, "kick")
	if _, err := Send(context.Background(), cfg, store, closingSender{store}, np, p, "S", "B"); !errors.Is(err, email.ErrSentNotRecorded) {
		t.Fatalf("want ErrSentNotRecorded, got %v", err)
	}
	unrecordedMu.Lock()
	clear(unrecorded)
	unrecordedMu.Unlock()
	if _, err := Check(cfg, store, np, "kick"); err == nil {
		t.Error("journal ignored by Check")
	}

	reopened, err := history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	_ = reopened.SetAccountMark(np.ID, "kick", history.AccountHave)
	fs := &fakeSender{}
	if _, err := Send(context.Background(), cfg, reopened, fs, np, p, "S", "B"); err == nil || len(fs.got) != 0 {
		t.Fatalf("second email went out after a restart: err=%v sent=%d", err, len(fs.got))
	}
}
