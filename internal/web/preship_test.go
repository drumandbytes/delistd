// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/schedule"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

// failInserts gives s a store that reads fine but refuses inserts into table.
func failInserts(t *testing.T, s *Server, table string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.db")
	store, err := history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(`CREATE TRIGGER fail_ins BEFORE INSERT ON ` + table + ` BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil { //nolint:gosec // test query built from constants
		t.Fatal(err)
	}
	s.historyStore = store
}

// The row's Send must show the "sent but unsaved" answer: htmx only swaps
// the status codes the page opts into (4xx), so a 5xx would show nothing and
// invite a second click.
func TestSendOneUnrecordedIsSwappableAndClear(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	failInserts(t, s, "removal_requests")

	rec := post(t, s, "/api/send/spokeo", nil)
	if rec.Code < 400 || rec.Code >= 500 {
		t.Errorf("status = %d, want a 4xx the row swaps in", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "sent but could not be saved to history. Do not send it again.") {
		t.Errorf("body = %s", rec.Body.String())
	}
	if len(relay.Recipients()) != 1 {
		t.Errorf("recipients = %v", relay.Recipients())
	}
}

// Wrong guesses from one client must not lock the owner out; only failures
// fill the shared bucket.
func TestUnlockGlobalLimitCountsOnlyFailures(t *testing.T) {
	s := protectedServer(t)
	s.rateLimiter = NewRateLimiter(1000, time.Minute)
	for i := 0; i < 25; i++ {
		rec := post(t, s, "/unlock", url.Values{"passphrase": {"nope-nope"}})
		want := http.StatusUnauthorized
		if i >= 20 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("wrong guess %d = %d, want %d", i, rec.Code, want)
		}
	}
	if rec := post(t, s, "/unlock", url.Values{"passphrase": {"correct horse"}}); rec.Code != http.StatusTooManyRequests {
		t.Errorf("right passphrase while the shared bucket is full = %d (the bucket stays a brute-force guard)", rec.Code)
	}
}

func TestUnlockSuccessDoesNotUseGlobalBucket(t *testing.T) {
	s := protectedServer(t)
	for i := 0; i < 30; i++ {
		if s.unlockLimit.Full("unlock") {
			t.Fatalf("bucket full after %d checks without failures", i)
		}
	}
	rec := post(t, s, "/unlock", url.Values{"passphrase": {"correct horse"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("unlock = %d", rec.Code)
	}
	if s.unlockLimit.Full("unlock") || len(s.unlockLimit.hits["unlock"]) != 0 {
		t.Error("a successful unlock was counted against the shared bucket")
	}
}

// Cancel frees the job slot while the cancelled job still holds the lock.
func TestSendAllWhileCancelledJobStillFinishing(t *testing.T) {
	s := sendServer(t, smtptest.Start(t))
	release, locked, err := schedule.TryLock(s.dataDir)
	if err != nil || !locked {
		t.Fatalf("TryLock: %v %v", locked, err)
	}
	defer release()

	rec := post(t, s, "/api/send-all", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "previous send is still finishing") {
		t.Fatalf("lock held, no cycle: %d %s", rec.Code, rec.Body.String())
	}

	s.cycleMu.Lock()
	s.cycleRunning = true
	s.cycleMu.Unlock()
	rec = post(t, s, "/api/send-all", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "automatic run is sending") {
		t.Errorf("cycle running: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDraftsZipFailureNamesBrokerAndHowToProceed(t *testing.T) {
	s := smokeServer(t)
	cfg := *s.getConfig()
	cfg.Options.Template = "no-such-template"
	s.config.Store(&cfg)
	rec := do(t, s, http.MethodGet, "/export/drafts.zip", false)
	body := rec.Body.String()
	if rec.Code != http.StatusInternalServerError || !strings.Contains(body, "Spokeo") || !strings.Contains(body, "Exclude that broker") {
		t.Errorf("%d %s", rec.Code, body)
	}
}

func TestSetupProfileSessionCreationIsRateLimitedPerClient(t *testing.T) {
	s := newTestServer(t, nil)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := url.Values{"first_name": {"Ada"}, "last_name": {"Lovelace"}, "email": {"ada@outlook.com"}, "country": {"United Kingdom"}}
	send := func(addr string) int {
		req := loopbackRequest(http.MethodPost, "/setup/profile", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		s.setupRouter().ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 0; i < defaultRateLimit; i++ {
		if code := send("203.0.113.9:1"); code == http.StatusTooManyRequests {
			t.Fatalf("limited after %d", i)
		}
	}
	if code := send("203.0.113.9:2"); code != http.StatusTooManyRequests {
		t.Errorf("flooding client = %d, want 429", code)
	}
	if code := send("203.0.113.10:1"); code == http.StatusTooManyRequests {
		t.Error("another client is limited too")
	}
}

// A rendered page must not carry an OAuth ?code= (or any non-filter
// parameter) into its hidden redirect fields.
func TestCurrentPathKeepsOnlyFilterParams(t *testing.T) {
	s := smokeServer(t)
	rec := do(t, s, http.MethodGet, "/pipeline?view=requests&status=failed&code=SECRET&state=XYZ&q=a+b", false)
	body := rec.Body.String()
	if strings.Contains(body, "SECRET") || strings.Contains(body, "XYZ") {
		t.Error("non-filter query leaked into the page")
	}
	if !strings.Contains(body, `name="redirect" value="/pipeline?q=a&#43;b&amp;status=failed&amp;view=requests"`) {
		t.Errorf("filters not kept:\n%s", body[strings.Index(body, `name="redirect"`):][:200])
	}
}

func TestAccountEmailSentButNotRecorded(t *testing.T) {
	s := parityServer(t)
	relay := smtptest.Start(t)
	cfg := *s.getConfig()
	cfg.Email = relay.Email("jane@example.com")
	cfg.Social.Email = true
	s.config.Store(&cfg)
	failInserts(t, s, "account_requests")
	_ = s.historyStore.SetAccountMark("default", "kick", "have")

	rec := accountMailReq(s, s.handleAccountEmailSend, http.MethodPost, "kick", url.Values{"action": {"send"}, "subject": {"Delete me"}, "body": {"Please delete"}})
	body := rec.Body.String()
	if len(relay.Recipients()) != 1 {
		t.Fatalf("recipients = %v", relay.Recipients())
	}
	if !strings.Contains(body, "Sent. The history could not be saved; do not send it again.") {
		t.Errorf("no sent-but-unsaved notice:\n%s", body)
	}
	if strings.Contains(body, `value="send"`) || strings.Contains(body, "alert-error") {
		t.Error("the page still looks like an unsent draft or a failure")
	}
}

// Mark Reviewed on an unverified success reply applies its status (the
// review page says so), not just clears the flag.
func TestMarkReviewedAppliesSuccessReply(t *testing.T) {
	s := smokeServer(t)
	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", Email: "privacy@spokeo.com",
		Status: history.StatusSent, SentAt: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	resp := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "success",
		EmailFrom: "privacy@spokeo.com", EmailSubject: "Done", EmailBody: "Your data was removed.", Confidence: 0.9,
		NeedsReview: true, Unverified: true, HeldReason: history.HeldUnknownServer + "mx.other.example", ReceivedAt: time.Now()}
	if err := s.historyStore.AddBrokerResponse(resp); err != nil {
		t.Fatal(err)
	}
	const why = "The check results come from mx.other.example"
	path := fmt.Sprintf("/pipeline/responses/%d", resp.ID)
	if page := do(t, s, http.MethodGet, path, false).Body.String(); !strings.Contains(page, why) {
		t.Error("review page does not say why the reply was held")
	}
	if rec := do(t, s, http.MethodPost, fmt.Sprintf("/api/pipeline/responses/%d/reviewed", resp.ID), true); rec.Code != http.StatusOK {
		t.Fatalf("reviewed: %d %s", rec.Code, rec.Body.String())
	}
	if stats, _ := s.historyStore.GetPipelineStats("default"); stats[history.PipelineConfirmed] != 1 {
		t.Errorf("pipeline after review = %v, want the request confirmed", stats)
	}
	page := do(t, s, http.MethodGet, path, false).Body.String()
	if !strings.Contains(page, "Review Response") || strings.Contains(page, why) {
		t.Error("review page missing, or it still explains a cleared flag")
	}
}

// A person can set any reply's type from the review page: the type sticks,
// the flags clear, and the broker's request moves to the matching stage.
func TestSetReplyTypeFromReviewPage(t *testing.T) {
	for _, c := range []struct {
		typ   string
		stage history.PipelineStatus
	}{
		{"success", history.PipelineConfirmed},
		{"no_data_held", history.PipelineNoData},
		{"form_required", history.PipelineFormRequired},
		{"confirmation_required", history.PipelineAwaitingConfirmation},
		{"rejected", history.PipelineRejected},
	} {
		t.Run(c.typ, func(t *testing.T) {
			s := smokeServer(t)
			if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", Email: "privacy@spokeo.com",
				Status: history.StatusSent, SentAt: time.Now().Add(-time.Hour)}); err != nil {
				t.Fatal(err)
			}
			resp := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "unknown",
				EmailFrom: "privacy@spokeo.com", EmailSubject: "Re: request", EmailBody: "We hold nothing.", Confidence: 0.2,
				NeedsReview: true, ReceivedAt: time.Now()}
			if err := s.historyStore.AddBrokerResponse(resp); err != nil {
				t.Fatal(err)
			}
			rec := post(t, s, fmt.Sprintf("/api/pipeline/responses/%d/type", resp.ID), url.Values{"type": {c.typ}})
			if rec.Code != http.StatusFound {
				t.Fatalf("set type: %d %s", rec.Code, rec.Body.String())
			}
			got, err := s.historyStore.GetBrokerResponseByID(resp.ID, "default")
			if err != nil || got == nil || got.ResponseType != c.typ || got.NeedsReview || !got.Reviewed || got.Confidence != 1 {
				t.Errorf("stored reply = %+v, %v", got, err)
			}
			if stats, _ := s.historyStore.GetPipelineStats("default"); stats[c.stage] != 1 {
				t.Errorf("pipeline after %s = %v, want one %s", c.typ, stats, c.stage)
			}
		})
	}
}

func TestSetReplyTypeRejectsBadInput(t *testing.T) {
	s := smokeServer(t)
	resp := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "unknown",
		EmailFrom: "privacy@spokeo.com", EmailSubject: "Hi", NeedsReview: true, ReceivedAt: time.Now()}
	if err := s.historyStore.AddBrokerResponse(resp); err != nil {
		t.Fatal(err)
	}
	// no type is preselected: a stray click must not record an outcome
	page := do(t, s, http.MethodGet, fmt.Sprintf("/pipeline/responses/%d", resp.ID), false).Body.String()
	if !strings.Contains(page, `name="type" class="input w-full" required>`) || !strings.Contains(page, `<option value="" selected disabled>Choose a type</option>`) {
		t.Error("the type select has no required placeholder")
	}
	path := fmt.Sprintf("/api/pipeline/responses/%d/type", resp.ID)
	for _, typ := range []string{"", "bounced", "unknown", "nonsense"} {
		if rec := post(t, s, path, url.Values{"type": {typ}}); rec.Code != http.StatusBadRequest {
			t.Errorf("type %q: %d, want 400", typ, rec.Code)
		}
	}
	if rec := post(t, s, "/api/pipeline/responses/999/type", url.Values{"type": {"success"}}); rec.Code != http.StatusNotFound {
		t.Errorf("missing reply: %d, want 404", rec.Code)
	}
	if got, _ := s.historyStore.GetBrokerResponseByID(resp.ID, "default"); got.ResponseType != "unknown" || got.Reviewed {
		t.Errorf("a rejected request changed the reply: %+v", got)
	}
}
