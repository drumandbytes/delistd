// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

// The number in "Email N companies now?" comes from the preview, so it has to
// be what the job then sends.
func TestSendPreviewCountEqualsWhatTheJobSends(t *testing.T) {
	cases := []struct {
		name  string
		limit int
		form  url.Values
		want  int
	}{
		{"everything", 0, nil, 2},
		{"daily limit", 1, nil, 1},
		{"daily limit ignored", 1, url.Values{"ignore_daily_limit": {"true"}}, 2},
		{"region", 0, url.Values{"region": {"eu"}}, 1},
		{"named broker", 0, url.Values{"broker_ids": {"spokeo"}}, 1},
		{"excluded broker", 0, url.Values{"exclude_ids": {"spokeo"}}, 1},
		{"retry failed", 0, url.Values{"status": {"failed"}}, 1},
		{"regardless of history", 0, url.Values{"status": {"all"}}, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			relay := smtptest.Start(t)
			s := sendServer(t, relay)
			cfg := *s.getConfig()
			cfg.Options.DailySendLimit = c.limit
			s.config.Store(&cfg)
			if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", Status: history.StatusFailed, SentAt: time.Now()}); err != nil {
				t.Fatal(err)
			}

			preview := jsonBody(t, post(t, s, "/api/send-preview", c.form))
			started := jsonBody(t, post(t, s, "/api/send-all", c.form))
			id, ok := started["job_id"].(string)
			if !ok {
				t.Fatalf("send-all = %v", started)
			}
			waitForJob(t, s.jobManager.Get(id))
			if got := len(relay.Recipients()); preview["send_now"] != float64(got) || got != c.want {
				t.Errorf("preview says %v, the job sent %d, want %d", preview["send_now"], got, c.want)
			}
		})
	}
}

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

func TestSendAsksFirstInRealBrowser(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	cfg := *s.getConfig()
	answered := true
	cfg.Social.Enabled = &answered // else the one-time social question covers the page
	cfg.Options.DailySendLimit = 1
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
	// click presses the button, answers its question and returns that question
	click := func(sel string, answer string) string {
		t.Helper()
		return eval(`new Promise((done) => {
			window.confirm = (q) => { setTimeout(() => done(q), 300); return ` + answer + `; };
			document.querySelector('` + sel + `').click();
		})`)
	}
	open := func(lang string) {
		t.Helper()
		if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/brokers"), chromedp.WaitVisible(`#send-all-btn`)); err != nil {
			t.Fatal(err)
		}
		if lang != "" {
			eval(`document.cookie = 'delistd_lang=` + lang + `; path=/'`)
			if err := chromedp.Do(ctx, chromedp.Navigate(srv.URL+"/brokers"), chromedp.WaitVisible(`#send-all-btn`)); err != nil {
				t.Fatal(err)
			}
		}
	}
	const row = `#actions-spokeo [data-send-one]`

	open("")
	if got := click(`#send-all-btn`, "false"); got != "Email Spokeo now? 1 more go out later." && got != "Email Acme EU now? 1 more go out later." {
		t.Errorf("Send to All asks %q", got)
	}
	cfg.Options.DailySendLimit = 0
	s.config.Store(&cfg)
	if got := click(`#send-all-btn`, "false"); got != "Email 2 companies now?" {
		t.Errorf("Send to All asks %q", got)
	}
	if got := click(row, "false"); got != "Email Spokeo now?" {
		t.Errorf("row Send asks %q", got)
	}
	open("de")
	if got := click(row, "false"); got != "Spokeo jetzt per E-Mail anschreiben?" {
		t.Errorf("row Send in German asks %q", got)
	}
	if got := relay.Recipients(); len(got) != 0 {
		t.Fatalf("mailed %v after every question was refused", got)
	}

	click(row, "true")
	eval(`new Promise((done) => { const i = setInterval(() => { if (!document.querySelector('[data-send-one="Spokeo"]')) { clearInterval(i); done('gone'); } }, 50); })`)
	if got := relay.Recipients(); !slices.Equal(got, []string{"privacy@spokeo.com"}) {
		t.Errorf("mailed %v, want only Spokeo", got)
	}

	// with the daily limit used up there is nothing to confirm or send
	cfg.Options.DailySendLimit = 1
	s.config.Store(&cfg)
	eval(`window.confirm = () => { document.title = 'asked'; return true; }; document.querySelector('#send-all-btn').click(); new Promise((done) => { const i = setInterval(() => { if (document.querySelector('#send-all-progress .alert-info')) { clearInterval(i); done(''); } }, 50); })`)
	if title := eval(`document.title`); title == "asked" || len(relay.Recipients()) != 1 {
		t.Errorf("over the limit: title %q, mailed %v", title, relay.Recipients())
	}
}
