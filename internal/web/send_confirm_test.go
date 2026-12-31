// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestRowSendNamesTheBrokerAndHidesDuringTheWait(t *testing.T) {
	const button = `hx-post="/api/send/spokeo"`
	s := sendServer(t, smtptest.Start(t))
	list := func() string { return do(t, s, http.MethodGet, "/api/brokers?search=spokeo", true).Body.String() }

	body := list()
	if strings.Count(body, button) != 2 || strings.Count(body, `hx-confirm="Email Spokeo now?"`) != 2 {
		t.Fatalf("want a confirmed Send in the table row and the mobile card:\n%s", body)
	}

	sent := post(t, s, "/api/send/spokeo", nil).Body.String()
	for _, id := range []string{"actions-spokeo", "actions-mobile-spokeo"} {
		if !strings.Contains(sent, `<div id="`+id+`" hx-swap-oob="innerHTML">`) {
			t.Errorf("the send response does not refresh #%s", id)
		}
	}
	if strings.Contains(sent, button) || strings.Contains(list(), button) {
		t.Error("Send is still offered right after a send")
	}

	// a bounce ends the wait
	if body := post(t, s, "/api/brokers/spokeo/mark-bounced", nil).Body.String(); strings.Count(body, button) != 2 {
		t.Errorf("Send is not back after a bounce:\n%s", body)
	}
}

func TestRowSendAsksFirstInRealBrowser(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	cfg := *s.getConfig()
	answered := true
	cfg.Social.Enabled = &answered // else the one-time social question covers the page
	s.config.Store(&cfg)
	srv := httptest.NewServer(s.setupRouter())
	defer srv.Close()

	ctx, cancel := context.WithTimeout(startChrome(t), 90*time.Second)
	defer cancel()
	eval := func(js string) string {
		t.Helper()
		got, err := chromedp.Run(ctx, chromedp.Evaluate[string](js, chromedp.EvalAwaitPromise))
		if err != nil {
			t.Fatalf("%s: %v", js, err)
		}
		return got
	}
	const row = `#actions-spokeo [data-send-one]`
	// click presses the row's Send, answers its question and returns that question
	click := func(answer string) string {
		t.Helper()
		return eval(`new Promise((done) => {
			window.confirm = (q) => { setTimeout(() => done(q), 300); return ` + answer + `; };
			document.querySelector('` + row + `').click();
		})`)
	}
	open := func(path, wait string) {
		t.Helper()
		if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+path), chromedp.WaitVisible(wait)); err != nil {
			t.Fatal(err)
		}
	}

	open("/brokers", `#send-btn`)
	if got := click("false"); got != "Email Spokeo now?" {
		t.Errorf("row Send asks %q", got)
	}
	eval(`document.cookie = 'delistd_lang=de; path=/'`)
	open("/brokers", `#send-btn`)
	if got := click("false"); got != "Spokeo jetzt per E-Mail anschreiben?" {
		t.Errorf("row Send in German asks %q", got)
	}
	if got := relay.Recipients(); len(got) != 0 {
		t.Fatalf("mailed %v after every question was refused", got)
	}
	click("true")
	eval(`new Promise((done) => { const i = setInterval(() => { if (!document.querySelector('[data-send-one="Spokeo"]')) { clearInterval(i); done('gone'); } }, 50); })`)
	if got := relay.Recipients(); !slices.Equal(got, []string{"privacy@spokeo.com"}) {
		t.Errorf("mailed %v, want only Spokeo", got)
	}
}

// Changing a choice recounts in place, and Send lands on the Brokers page with
// the finished job's result even when it was over before the page loaded.
func TestReviewAndSendInRealBrowser(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)
	cfg := *s.getConfig()
	answered := true
	cfg.Social.Enabled = &answered
	s.config.Store(&cfg)
	srv := httptest.NewServer(s.setupRouter())
	defer srv.Close()

	ctx, cancel := context.WithTimeout(startChrome(t), 90*time.Second)
	defer cancel()
	eval := func(js string) string {
		t.Helper()
		got, err := chromedp.Run(ctx, chromedp.Evaluate[string](js, chromedp.EvalAwaitPromise))
		if err != nil {
			t.Fatalf("%s: %v", js, err)
		}
		return got
	}
	// asked anew each time: a click that navigates destroys the page a script waits in
	until := func(js string) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`Boolean(`+js+`)`)); err == nil && ok {
				return
			}
		}
		t.Fatalf("never happened: %s\n%s", js, eval(`document.querySelector('main').innerText`))
	}
	const now = `document.querySelector('.send-summary .big').textContent`

	if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/brokers"), chromedp.WaitVisible(`#send-btn`)); err != nil {
		t.Fatal(err)
	}
	eval(`document.querySelector('#broker-search').value = 'e'; document.querySelector('#send-btn').click(); ''`)
	until(`location.pathname === '/send' && location.search === '?search=e' && document.readyState === 'complete'`)
	if got := eval(now); got != "1" {
		t.Fatalf("the recommended scope sends %s, want 1 (Acme EU)", got)
	}
	eval(`document.querySelector('#send-letter').open = true; document.querySelector('#scope-all').click(); ''`)
	until(now + ` === '2'`)
	until(`document.querySelector('#send-letter').open`)
	if len(relay.Recipients()) != 0 {
		t.Fatal("recounting sent mail")
	}
	eval(`document.querySelector('#send-now').click(); ''`)
	until(`location.pathname === '/brokers' && location.search === '' && document.querySelector('#send-progress .alert-success')`)
	if got := relay.Recipients(); len(got) != 2 {
		t.Errorf("mailed %v, want both", got)
	}
}
