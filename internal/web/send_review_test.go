// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

var (
	reviewedField = regexp.MustCompile(`name="reviewed" value="([^"]*)"`)
	summaryNow    = regexp.MustCompile(`<span class="big">(\d+)</span>`)
)

func reviewQuery(form url.Values) url.Values {
	q := url.Values{"answered": {"1"}}
	for k, v := range form {
		q[k] = v
	}
	return q
}

// sendReviewed does what a person does: opens the review page with the choices
// in form, then presses Send on it.
func sendReviewed(t *testing.T, s *Server, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	q := reviewQuery(form)
	page := get(t, s, "/send?"+q.Encode()).Body.String()
	m := reviewedField.FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no review form:\n%s", page)
	}
	q.Set("reviewed", m[1])
	rec := post(t, s, "/send", q)
	if _, id, ok := strings.Cut(rec.Header().Get("Location"), "/brokers?job="); ok {
		// A job that outlives its test cannot record its sends, and the process
		// then skips those brokers in every later test.
		t.Cleanup(func() { waitForJob(t, s.jobManager.Get(id)) })
	}
	return rec
}

// sentJob is the job a sendReviewed response started.
func sentJob(t *testing.T, s *Server, rec *httptest.ResponseRecorder) *Job {
	t.Helper()
	_, id, ok := strings.Cut(rec.Header().Get("Location"), "/brokers?job=")
	if rec.Code != http.StatusSeeOther || !ok {
		t.Fatalf("no job started: %d %s", rec.Code, rec.Body.String())
	}
	return s.jobManager.Get(id)
}

// The number on the Send button has to be what the job then sends.
func TestReviewCountEqualsWhatTheJobSends(t *testing.T) {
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
			page := get(t, s, "/send?"+reviewQuery(c.form).Encode()).Body.String()
			if len(relay.Recipients()) != 0 {
				t.Fatal("opening the page sent mail")
			}
			waitForJob(t, sentJob(t, s, sendReviewed(t, s, c.form)))
			got := len(relay.Recipients())
			if m := summaryNow.FindStringSubmatch(page); m == nil || m[1] != fmt.Sprint(got) || got != c.want {
				t.Errorf("the page says %v, the job sent %d, want %d", m, got, c.want)
			}
		})
	}
}

func TestReviewWithCopiesToSelf(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	cfg := *s.getConfig()
	cfg.Options.DailySendLimit, cfg.Options.BCCSelf = 2, true
	s.config.Store(&cfg)
	page := get(t, s, "/send?"+reviewQuery(url.Values{}).Encode()).Body.String()
	if m := summaryNow.FindStringSubmatch(page); m == nil || m[1] != "1" || !strings.Contains(page, "You also get a copy of each email") {
		t.Errorf("the page does not show the halved limit: %v", m)
	}
	waitForJob(t, sentJob(t, s, sendReviewed(t, s, url.Values{})))
	if got := relay.Recipients(); len(got) != 2 || got[1] != cfg.Email.From {
		t.Errorf("recipients = %q, want one broker and the sender", got)
	}
}

func TestReviewScopesAreSavedOnlyBySend(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)

	page := get(t, s, "/send").Body.String()
	if !strings.Contains(page, `value="eu" checked`) || !strings.Contains(page, "Recommended for your country.") {
		t.Error("a first send from Latvia does not start from the European scope")
	}
	get(t, s, "/send?answered=1&scope=verified&minimal_details=1")
	if o := s.getConfig().Options; o.BrokerList != "" || o.MinimalDetails || len(o.Regions) != 0 || len(o.NoticesSeen) != 0 {
		t.Fatalf("looking changed the settings: %+v", o)
	}

	before := len(s.brokers().Brokers)
	waitForJob(t, sentJob(t, s, sendReviewed(t, s, url.Values{"scope": {"verified"}, "minimal_details": {"1"}, "first_batch": {"1"}})))
	o := s.getConfig().Options
	if o.BrokerList != "verified" || !slices.Equal(o.Regions, []string{"eu"}) || !o.MinimalDetails || len(s.brokers().Brokers) == before {
		t.Errorf("saved %+v with %d brokers loaded", o, len(s.brokers().Brokers))
	}
	if n := len(relay.Recipients()); n != firstBatchSize {
		t.Errorf("the first batch sent %d, want %d", n, firstBatchSize)
	}
	saved, err := config.Load(s.configPath)
	if err != nil || saved.Options.BrokerList != "verified" {
		t.Errorf("config.yaml: %v %+v", err, saved)
	}

	// back to the full list, from the verified one
	page = get(t, s, "/send").Body.String()
	if !strings.Contains(page, `value="verified" checked`) || strings.Contains(page, `name="first_batch" value="1" checked`) {
		t.Error("the second visit does not start from the saved choices")
	}
}

func TestReviewOffersCurrentSettingsWhenNoChoiceMatches(t *testing.T) {
	s := gatedServer(t, smtptest.Start(t))
	cfg := *s.getConfig()
	cfg.Options.Regions = []string{"us"}
	s.config.Store(&cfg)
	if page := get(t, s, "/send").Body.String(); !strings.Contains(page, `value="current" checked`) {
		t.Error("hand-written regions are not offered as they are")
	}
	waitForJob(t, sentJob(t, s, sendReviewed(t, s, url.Values{"scope": {"current"}})))
	if r := s.getConfig().Options.Regions; !slices.Equal(r, []string{"us"}) {
		t.Errorf("regions = %v", r)
	}
}

func TestReviewBrokerFileHasNoListChoice(t *testing.T) {
	s := gatedServer(t, smtptest.Start(t))
	s.BrokerOverride = "/some/brokers.yaml"
	page := get(t, s, "/send").Body.String()
	if strings.Contains(page, `value="verified"`) || !strings.Contains(page, `value="eu" checked`) {
		t.Error("--brokers replaces the lists, so only the regions can be picked")
	}
	shared := sendServer(t, smtptest.Start(t)) // two profiles
	page = get(t, shared, "/send?scope=eu&minimal_details=1&answered=1").Body.String()
	if strings.Contains(page, `name="scope"`) || strings.Contains(page, `name="minimal_details"`) {
		t.Error("settings shared by several profiles are offered as this send's choice")
	}
}

func TestSendRefusesWhatWasNotReviewed(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)
	q := reviewQuery(url.Values{"scope": {"all"}})
	q.Set("reviewed", reviewedField.FindStringSubmatch(get(t, s, "/send?"+q.Encode()).Body.String())[1])

	for name, change := range map[string]func(url.Values){
		"details": func(v url.Values) { v.Set("minimal_details", "1") },
		"scope":   func(v url.Values) { v.Set("scope", "eu") },
		"brokers": func(v url.Values) { v.Set("exclude_ids", "spokeo") },
	} {
		f := reviewQuery(q)
		change(f)
		if rec := post(t, s, "/send", f); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "changed since this page was shown") {
			t.Errorf("%s changed after the review: %d", name, rec.Code)
		}
	}
	shown := s.getConfig()
	for name, change := range map[string]func(*config.Config){
		"address": func(c *config.Config) { c.Profiles[0].Address = "New Street 99" },
		"sender":  func(c *config.Config) { c.Email.From = "other@example.com" },
		"letter":  func(c *config.Config) { c.Options.Template = "generic" },
		"copy":    func(c *config.Config) { c.Options.BCCSelf = true },
	} {
		cfg := *shown
		cfg.Profiles = slices.Clone(cfg.Profiles)
		change(&cfg)
		s.config.Store(&cfg)
		if rec := post(t, s, "/send", q); rec.Code != http.StatusConflict {
			t.Errorf("%s changed in another tab: %d", name, rec.Code)
		}
	}
	s.config.Store(shown)
	s.brokers().Brokers = append(s.brokers().Brokers, broker.Broker{ID: "new", Name: "New", Email: "x@new.example", Region: "eu"})
	if rec := post(t, s, "/send", q); rec.Code != http.StatusConflict {
		t.Errorf("a longer list: %d", rec.Code)
	}
	if len(relay.Recipients()) != 0 || !s.sendGated(s.getConfig(), config.DefaultProfileID) {
		t.Errorf("mailed %v", relay.Recipients())
	}
}

func TestReviewShowsLetterDetailsAndWhoIsLeftOut(t *testing.T) {
	s := gatedServer(t, smtptest.Start(t))
	cfg := *s.getConfig()
	cfg.Profiles = slices.Clone(cfg.Profiles)
	cfg.Profiles[0].Address = "Secret Street 1"
	cfg.Options.ExcludedBrokers = []string{"spokeo"}
	s.config.Store(&cfg)
	s.brokers().Brokers = append(s.brokers().Brokers, broker.Broker{ID: "de", Name: "German only", Email: "x@de.example", Region: "eu", Countries: []string{"DE"}})

	page := html.UnescapeString(get(t, s, "/send?answered=1&scope=all").Body.String())
	for _, want := range []string{"<dd translate=\"no\">Secret Street 1</dd>", "- Street address: Secret Street 1", "1 with no email address", "1 that only handle other countries", "1 that your settings exclude", "<li>Acme EU</li>"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(get(t, s, "/send?answered=1&scope=all&minimal_details=1").Body.String(), "Secret Street") {
		t.Error("minimal details still show the address")
	}
}

func TestSendBadFormSaveFailureAndManualMode(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)
	req := loopbackRequest(http.MethodPost, "/send", strings.NewReader("%zz"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad form: %d", rec.Code)
	}

	path := s.configPath
	s.configPath = unwritableConfigPath(t)
	if rec := sendReviewed(t, s, url.Values{"scope": {"all"}}); rec.Code != http.StatusInternalServerError {
		t.Errorf("unwritable config: %d", rec.Code)
	}
	if !s.sendGated(s.getConfig(), config.DefaultProfileID) || len(relay.Recipients()) != 0 {
		t.Error("a failed save must send nothing")
	}
	s.configPath = path

	manual := *s.getConfig()
	manual.Options.SendMode = "manual"
	s.config.Store(&manual)
	if rec := get(t, s, "/send"); rec.Code != http.StatusSeeOther {
		t.Errorf("manual mode opens the page: %d", rec.Code)
	}
	if rec := post(t, s, "/send", nil); rec.Header().Get("Location") != "/brokers" {
		t.Errorf("manual mode sends: %d", rec.Code)
	}
}
