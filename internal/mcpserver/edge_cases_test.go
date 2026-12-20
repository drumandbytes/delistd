// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

// smtpService returns a service whose config sends through relay.
func smtpService(t *testing.T, relay *smtptest.Relay) *Service {
	t.Helper()
	s := testService(t)
	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Options.SendMode, cfg.Options.DailySendLimit = "smtp", 10
	if relay != nil {
		cfg.Email = relay.Email("alice@example.com")
	} else {
		cfg.Email = config.EmailConfig{}
	}
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSendRefusesWithoutSendingAccount(t *testing.T) {
	s := smtpService(t, nil)
	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	if _, err := s.send(context.Background(), sendInput{id, "one"}); err == nil || !strings.Contains(err.Error(), "configure email") {
		t.Fatalf("send without an account: %v", err)
	}
}

func TestSendHonoursCancelWhileRateLimited(t *testing.T) {
	relay := smtptest.Start(t)
	s := smtpService(t, relay)
	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	s.active.Config.Options.RateLimitMs = 600000
	s.active.LastSend = time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.send(ctx, sendInput{id, "one"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if len(relay.Recipients()) != 0 {
		t.Fatal("mail sent while rate limited and cancelled")
	}
}

func TestSendRelayRejectionIsReportedAsUnknownNotSent(t *testing.T) {
	relay := smtptest.Start(t)
	relay.FailAuth()
	s := smtpService(t, relay)
	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	out, err := s.send(context.Background(), sendInput{id, "one"})
	if err != nil {
		t.Fatal(err)
	}
	if out["sent"] != false || out["outcome"] != "unknown" {
		t.Fatalf("failed delivery reported as %+v", out)
	}
	if len(relay.Recipients()) != 0 {
		t.Fatal("relay accepted a recipient")
	}
	// a failed send must not start the 25-day cooldown
	again, err := s.send(context.Background(), sendInput{id, "one"})
	if err != nil || again["skipped"] == "cooldown" {
		t.Fatalf("failure started a cooldown: %+v %v", again, err)
	}
}

func TestPrepareRefusals(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	// a web-form-only broker, for the "requires its web form" refusal
	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	db, err := broker.LoadList("", cfg.Options.BrokerFile, "")
	if err != nil {
		t.Fatal(err)
	}
	db.Brokers = append(db.Brokers, broker.Broker{ID: "formonly", Name: "Form", Website: "https://8.8.8.8", OptOutURL: "https://8.8.8.8/f", Region: "eu"})
	if err := db.Save(cfg.Options.BrokerFile); err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]prepareInput{
		"unknown broker":   {BrokerIDs: []string{"nope"}},
		"web form broker":  {BrokerIDs: []string{"formonly"}},
		"unknown task":     {TaskIDs: []string{"task:99999"}},
		"malformed task":   {TaskIDs: []string{"nocolon"}},
		"negative task id": {TaskIDs: []string{"task:-1"}},
		"no form url":      {TaskIDs: []string{"broker:two"}},
	} {
		if _, err := s.prepare(ctx, in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	cfg.Options.ExcludedBrokers = []string{"one"}
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); err == nil {
		t.Error("excluded broker accepted by email")
	}
	if _, err := s.prepare(ctx, prepareInput{TaskIDs: []string{"broker:one"}}); err == nil || !strings.Contains(err.Error(), "excluded") {
		t.Errorf("excluded broker accepted by task: %v", err)
	}
}

func TestPrepareDeduplicatesAndBeginExpires(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	out, err := s.prepare(ctx, prepareInput{TaskIDs: []string{"broker:one", "broker:one"}, BrokerIDs: []string{"one", "one"}})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(out["tasks"].([]Task)); n != 1 {
		t.Errorf("tasks = %d, want 1", n)
	}
	if n := len(out["emails"].([]map[string]any)); n != 1 {
		t.Errorf("emails = %d, want 1", n)
	}
	planID := out["batch_id"].(string)
	// unapproved
	if _, err := s.begin(ctx, beginInput{BatchID: planID}); err == nil {
		t.Fatal("begin without approval")
	}
	approveTestPlan(t, s, planID)
	s.plans[planID].Created = time.Now().Add(-16 * time.Minute)
	if _, err := s.begin(ctx, beginInput{BatchID: planID}); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired plan: %v", err)
	}
	if s.active != nil {
		t.Fatal("expired plan became active")
	}
}

func TestPrepareDropsStalePreviews(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	for range 3 {
		if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range s.plans {
		p.Created = time.Now().Add(-time.Hour)
	}
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); err != nil {
		t.Fatal(err)
	}
	if len(s.plans) != 1 {
		t.Errorf("stale previews kept: %d plans", len(s.plans))
	}
}

func TestOpenTaskRefusals(t *testing.T) {
	ctx := context.Background()
	s := testService(t)
	s.newPage = func(browser.BrowserConfig, *config.Profile, browser.URLPolicy) (pageSession, error) {
		return formPage(), nil
	}
	id := beginTestBatch(t, s, prepareInput{TaskIDs: []string{"broker:one"}})

	if _, err := s.openTask(ctx, openInput{id, "broker:two"}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("task outside the batch: %v", err)
	}

	task := s.active.Tasks["broker:one"]
	if err := s.store.ClaimAutomationAction("alice", "k1", subject(task)); err != nil {
		t.Fatal(err)
	}
	if err := s.store.FinishAutomationAction("alice", "k1", "unknown", "n"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.openTask(ctx, openInput{id, "broker:one"}); err == nil || !strings.Contains(err.Error(), "review it before reopening") {
		t.Errorf("reopen after unknown attempt: %v", err)
	}
	if len(s.pages) != 0 {
		t.Error("refused open still kept a page")
	}

	s.active.Config.Options.DryRun = true
	if _, err := s.openTask(ctx, openInput{id, "broker:one"}); err == nil || !strings.Contains(err.Error(), "dry-run") {
		t.Errorf("dry run: %v", err)
	}
	s.active.Config.Options.DryRun = false

	for _, k := range []string{"a", "b", "c", "d", "e"} {
		s.pages[k] = &taskPage{browser: &fakePage{}}
	}
	if _, err := s.openTask(ctx, openInput{id, "broker:one"}); err == nil || !strings.Contains(err.Error(), "five tasks") {
		t.Errorf("page cap: %v", err)
	}
}

func TestOpenTaskNewPageFailureLeavesNoPage(t *testing.T) {
	s := testService(t)
	s.newPage = func(browser.BrowserConfig, *config.Profile, browser.URLPolicy) (pageSession, error) {
		return nil, errors.New("chrome missing")
	}
	id := beginTestBatch(t, s, prepareInput{TaskIDs: []string{"broker:one"}})
	if _, err := s.openTask(context.Background(), openInput{id, "broker:one"}); err == nil || !strings.Contains(err.Error(), "chrome missing") {
		t.Fatalf("got %v", err)
	}
	if len(s.pages) != 0 {
		t.Error("page kept after a failed start")
	}
}

type observeFailPage struct{ fakePage }

func (f *observeFailPage) Observe(context.Context) (*browser.Snapshot, error) {
	return nil, errors.New("tab crashed")
}

func TestObserveErrorsAndCompletedTask(t *testing.T) {
	ctx := context.Background()
	s, id := openedBatch(t, &observeFailPage{*formPage()})
	in := openInput{id, "broker:one"}
	if _, err := s.observe(ctx, in); err == nil || !strings.Contains(err.Error(), "tab crashed") {
		t.Fatalf("observe error not surfaced: %v", err)
	}

	// finishing the task in Delistd's UI kills the live page
	tp := s.pages["broker:one"]
	if err := s.store.UpdateAutomationTask("alice", tp.storedID, "human", "", "done by hand", "", true); err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"observe":    func() error { _, err := s.observe(ctx, in); return err },
		"screenshot": func() error { _, err := s.screenshot(ctx, in); return err },
		"act": func() error {
			_, err := s.act(ctx, actionInput{BatchID: id, TaskID: "broker:one", SnapshotID: "before", Ref: "e1", Action: "click"})
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s worked on a completed task", name)
		}
	}
}

func TestOpenTaskNeedsPageFirst(t *testing.T) {
	s := testService(t)
	id := beginTestBatch(t, s, prepareInput{TaskIDs: []string{"broker:one"}})
	if _, err := s.observe(context.Background(), openInput{id, "broker:one"}); err == nil || !strings.Contains(err.Error(), "open this task first") {
		t.Fatalf("observe before open: %v", err)
	}
}

func TestRetryValidation(t *testing.T) {
	ctx := context.Background()
	s := testService(t)
	id := beginTestBatch(t, s, prepareInput{TaskIDs: []string{"broker:one"}, BrokerIDs: []string{"one"}})
	reason := "User verified that nothing was submitted."
	for name, in := range map[string]retryInput{
		"neither scope":   {BatchID: id, ActionKey: "k", Reason: reason},
		"both scopes":     {BatchID: id, TaskID: "broker:one", BrokerID: "one", ActionKey: "k", Reason: reason},
		"task outside":    {BatchID: id, TaskID: "broker:two", ActionKey: "k", Reason: reason},
		"short reason":    {BatchID: id, BrokerID: "one", ActionKey: "k", Reason: "short"},
		"unknown attempt": {BatchID: id, BrokerID: "one", ActionKey: "missing", Reason: reason},
		"wrong batch":     {BatchID: "other", BrokerID: "one", ActionKey: "k", Reason: reason},
	} {
		if out, err := s.retry(ctx, in); err == nil {
			t.Errorf("%s: accepted (%v)", name, out)
		}
	}
	// a bad approval id never releases the attempt
	if err := s.store.ClaimAutomationAction("alice", "k", "send:one"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.retry(ctx, retryInput{BatchID: id, BrokerID: "one", ActionKey: "k", Reason: reason, ApprovalID: "forged"}); err == nil {
		t.Error("forged approval id accepted")
	}
}

func TestRecordResultSubmittedNeedsReceipt(t *testing.T) {
	ctx := context.Background()
	s, id := openedBatch(t, formPage())
	tp := s.pages["broker:one"]
	rec := func(evidence string) error {
		_, err := s.recordResult(ctx, resultInput{id, "broker:one", tp.page.ID, "submitted", evidence})
		return err
	}
	// no click happened yet, so even a matching receipt is refused
	tp.page.Text = "Your request has been received."
	if err := rec("Your request has been received."); err == nil {
		t.Error("submitted accepted without a click")
	}
	tp.pendingAction = true
	if err := rec("Something not on the page"); err == nil {
		t.Error("submitted accepted with evidence not on the page")
	}
	tp.page.Text = "Your request was not received. Error."
	if err := rec("Your request was not received."); err == nil {
		t.Error("submitted accepted on a failure message")
	}
	tp.page.Text = "Your request has been received."
	if err := rec("Your request has been received."); err != nil {
		t.Fatalf("a real receipt was refused: %v", err)
	}
	if _, ok := s.pages["broker:one"]; ok {
		t.Error("page kept after a completed submission")
	}
}

// A negative receipt must never pass for a success, however it is worded.
func TestFailureRECatchesNegatedReceipts(t *testing.T) {
	for _, text := range []string{
		"Your request was not received.",
		"Your request has not been received.",
		"Your request has not yet been submitted.",
		"Your request was never confirmed.",
	} {
		if !receiptRE.MatchString(text) {
			t.Fatalf("%q no longer reads as a receipt: the test is not testing the guard", text)
		}
		if !failureRE.MatchString(text) {
			t.Errorf("%q reads as a receipt and is not caught as a failure", text)
		}
	}
	if failureRE.MatchString("Your request has been received. Thank you.") {
		t.Error("a plain receipt was read as a failure")
	}
}

func TestNewFailsWhenStoreCannotBeCreated(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "afile")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := New(Options{ConfigPath: filepath.Join(file, "config.yaml")}); err == nil {
		_ = s.Close()
		t.Fatal("New succeeded with the config dir under a regular file")
	}
}

func TestGetStatusReportsDemoConfigPath(t *testing.T) {
	s, cleanup, err := NewDemo(true, "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	defer func() { _ = os.RemoveAll(filepath.Dir(s.opts.ConfigPath)) }()
	defer func() { _ = s.Close() }()
	out, err := s.status(context.Background(), emptyInput{})
	if err != nil || out["demo"] != true || out["demo_config_path"] != s.opts.ConfigPath {
		t.Fatalf("status = %v, %v", out, err)
	}
	// the demo never sends mail, even with a valid batch
	id := beginTestBatch(t, s, prepareInput{TaskIDs: []string{"broker:demo-form"}})
	if _, err := s.send(context.Background(), sendInput{id, "demo-form"}); err == nil {
		t.Error("demo send of a broker outside the email batch")
	}
}

func TestDemoHandlerPages(t *testing.T) {
	srv := httptest.NewServer(demoHandler())
	defer srv.Close()
	get := func(method, path string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		buf := new(strings.Builder)
		b := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(b)
			buf.Write(b[:n])
			if err != nil {
				break
			}
		}
		return resp.StatusCode, buf.String()
	}
	for path, want := range map[string]string{
		"/form":         `name="first_name"`,
		"/steps":        "Step one",
		"/verification": "Simulated human verification",
		"/confirm":      "has been confirmed",
		"/error-form":   `action="/rejected"`,
		"/rejected":     "was not submitted",
	} {
		if code, body := get("GET", path); code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d, missing %q", path, code, want)
		}
	}
	if code, _ := get("GET", "/received"); code != http.StatusMethodNotAllowed {
		t.Errorf("GET /received = %d, want 405", code)
	}
	if code, body := get("POST", "/received"); code != 200 || !strings.Contains(body, "DEMO-123") {
		t.Errorf("POST /received: %d %q", code, body)
	}
}
