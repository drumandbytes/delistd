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
)

// The real htmx swap: click a row action, the row goes, tasks-changed fires,
// #tasks-live refetches and the empty state appears. Opt-in: needs a
// browser, e.g. DELISTD_TEST_CHROME="/Applications/Brave Browser.app/Contents/MacOS/Brave Browser".
func TestTasksPageRefreshesInRealBrowser(t *testing.T) {
	chrome := os.Getenv("DELISTD_TEST_CHROME")
	if chrome == "" {
		t.Skip("set DELISTD_TEST_CHROME to run the browser test")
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

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome), chromedp.NoSandbox)
	alloc, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()
	ctx, cancel := chromedp.NewContext(alloc)
	defer cancel()
	ctx, cancelT := context.WithTimeout(ctx, 30*time.Second)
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
	run(chromedp.Click(`#items-list button[hx-post]`), chromedp.WaitVisible(`#empty-state`))
}
