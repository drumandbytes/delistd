// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/testenv"
)

// The real htmx swap: click a row action, the row goes, tasks-changed fires,
// #tasks-live refetches and the empty state appears.
func TestTasksPageRefreshesInRealBrowser(t *testing.T) {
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

	ctx := startChrome(t)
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

// "Show more" belongs to the chosen filter, and pressing it keeps that filter.
func TestTasksShowMoreInRealBrowser(t *testing.T) {
	s := smokeServer(t)
	cfg := *s.getConfig()
	answered := true
	cfg.Social.Enabled = &answered
	s.config.Store(&cfg)
	add := func(n int, kind history.TaskType) {
		for i := range n {
			if err := s.historyStore.AddPendingTask(&history.PendingTask{ProfileID: "default", BrokerID: fmt.Sprintf("%s-%d", kind, i), BrokerName: "Broker", TaskType: kind, FormURL: "https://x.example/f"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	add(taskPageSize+5, history.TaskCaptcha)
	add(1, history.TaskManualForm)
	srv := httptest.NewServer(s.setupRouter())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(startChrome(t), 90*time.Second)
	defer cancel()

	// the state is read as "visible captcha rows, visible other rows, button shown"
	const state = `(() => {
		const seen = [...document.querySelectorAll('.action-item:not(.hidden)')];
		const more = document.querySelector('#more-items:not(.hidden)');
		return [seen.filter((e) => e.dataset.type === 'captcha').length, seen.filter((e) => e.dataset.type !== 'captcha').length > 0, more !== null].join();
	})()`
	pick := func(filter string) string {
		return `document.querySelector('.filter-btn[data-filter="` + filter + `"]').click(), ` + state
	}
	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/tasks"), chromedp.WaitVisible(`#more-items button`)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, js, want string }{
		{"all", state, "50,true,true"},
		{"form", pick("form"), "0,true,false"},
		{"completed", pick("completed"), "0,false,false"},
		{"captcha", pick("captcha"), "50,false,true"},
	} {
		if got, err := chromedp.Run(ctx, chromedp.Evaluate[string](c.js)); err != nil || got != c.want {
			t.Fatalf("%s: %q, want %q (%v)", c.name, got, c.want, err)
		}
	}
	more := `new Promise((done) => {
		document.body.addEventListener('htmx:afterSettle', () => setTimeout(() => done(` + state + `), 0), {once: true});
		document.querySelector('#more-items button').click();
	})`
	if got, err := chromedp.Run(ctx, chromedp.Evaluate[string](more, chromedp.EvalAwaitPromise)); err != nil || got != "55,false,false" {
		t.Fatalf("after Show more: %q, want all 55 captchas, still filtered, no button (%v)", got, err)
	}
}

// startChrome returns a context with Chrome already attached. A missing Chrome
// skips the test locally and fails it on GitHub's runners. Attaching can
// stall for minutes on a loaded runner (chromedp has no deadline for it), so
// each attempt is bounded and a new Chrome is tried. The browser belongs to the
// first context that runs an action, so the bound is a timer, not a timeout context.
func startChrome(t *testing.T) context.Context {
	t.Helper()
	chrome := testenv.ChromePath()
	if chrome == "" {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal("Chrome unavailable in CI")
		}
		t.Skip("no Chrome found; set DELISTD_TEST_CHROME to run the browser test")
	}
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
