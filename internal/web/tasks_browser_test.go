// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/testenv"
)

// The real htmx swap: click a row action, the row goes, tasks-changed fires,
// #tasks-live refetches and the empty state appears. Opt-in: needs a
// browser: the shared finder (testenv.ChromePath) or DELISTD_TEST_CHROME. A missing
// one skips locally and fails on GitHub's runners, like the internal/browser tests.
func TestTasksPageRefreshesInRealBrowser(t *testing.T) {
	chrome := testenv.ChromePath()
	if chrome == "" {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal("Chrome unavailable in CI")
		}
		t.Skip("no Chrome found; set DELISTD_TEST_CHROME to run the browser test")
	}
	s := smokeServer(t)
	cfg := *s.getConfig()
	answered := true
	cfg.Social.Enabled = &answered // else the one-time social question covers the page
	s.config.Store(&cfg)
	if err := s.historyStore.AddPendingTask(&history.PendingTask{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", TaskType: history.TaskManualForm, FormURL: "https://spokeo.com/optout"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.setupRouter())
	defer srv.Close()

	ctx := startChrome(t, chrome)
	ctx, cancelT := context.WithTimeout(ctx, 90*time.Second)
	defer cancelT()

	run := func(a ...chromedp.Action[chromedp.Void]) {
		t.Helper()
		if err := chromedp.Do(ctx, a...); err != nil {
			t.Fatal(err)
		}
	}
	run(chromedp.Navigate(srv.URL+"/tasks"), chromedp.WaitVisible(`#items-list button[hx-post]`))
	before, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`document.getElementById('empty-state') !== null`))
	if err != nil || before {
		t.Fatalf("empty state before the action: %v %v", before, err)
	}
	// the row action asks hx-confirm first
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`(window.confirm = () => true) && true`)); err != nil {
		t.Fatal(err)
	}
	// Click measures the button, then clicks that point, and WaitVisible does not
	// wait for .fade-in-up: until its first frames the page still sits 20px low,
	// more than half the button, so the click misses and nothing is posted.
	// Reduced motion only shortens the animation, it does not remove that jump.
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`Promise.all(document.querySelector('.fade-in-up').getAnimations().map(a => a.finished)).then(() => true)`, chromedp.EvalAwaitPromise)); err != nil {
		t.Fatal(err)
	}
	run(chromedp.Click(`#items-list button[hx-post]`), chromedp.WaitVisible(`#empty-state`))
}

// startChrome returns a context with Chrome already attached. Attaching can
// stall for minutes on a loaded runner (chromedp has no deadline for it), so
// each attempt is bounded and a new Chrome is tried. The browser belongs to the
// first context that runs an action, so the bound is a timer, not a timeout context.
func startChrome(t *testing.T, chrome string) context.Context {
	t.Helper()
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome), chromedp.NoSandbox)
	for attempt := 1; attempt <= 3; attempt++ {
		alloc, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
		ctx, cancel := chromedp.NewContext(alloc)
		done := make(chan error, 1)
		go func() { done <- chromedp.Do(ctx, chromedp.Navigate("about:blank")) }()
		select {
		case err := <-done:
			if err == nil {
				t.Cleanup(func() { cancel(); cancelAlloc() })
				return ctx
			}
			t.Logf("Chrome start attempt %d: %v", attempt, err)
		case <-time.After(30 * time.Second):
			t.Logf("Chrome start attempt %d: no answer in 30s", attempt)
		}
		cancel()
		cancelAlloc()
	}
	t.Fatal("Chrome did not start in three attempts")
	return nil
}
