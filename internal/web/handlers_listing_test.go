// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

type countingTransport struct{ n atomic.Int32 }

func (c *countingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.n.Add(1)
	return nil, http.ErrNotSupported
}

func listingServer(t *testing.T) *Server {
	t.Helper()
	s := smokeServer(t)
	s.brokers().Brokers[0].Website = "https://www.spokeo.com"
	s.brokers().Brokers[0].SearchURL = "https://www.spokeo.com/{first}-{last}"
	return s
}

func sendRecord(t *testing.T, s *Server, profile, id string, at time.Time) {
	t.Helper()
	if err := s.historyStore.Add(&history.Record{ProfileID: profile, BrokerID: id, BrokerName: id, Email: "x@example.com", Status: history.StatusSent, SentAt: at}); err != nil {
		t.Fatal(err)
	}
}

func getAs(t *testing.T, s *Server, method, target, profile string, form url.Values) string {
	t.Helper()
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	var req *http.Request
	if body != nil {
		req = loopbackRequest(method, target, body)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = loopbackRequest(method, target, nil)
	}
	req.AddCookie(profileCookie(profile))
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, req)
	return rec.Body.String()
}

func TestListingCheckRoute(t *testing.T) {
	s := listingServer(t)
	post := func(id string, form url.Values) int {
		return do(t, s, http.MethodPost, "/api/brokers/"+id+"/listing-check", true, form).Code
	}
	mark := func(result string) url.Values { return url.Values{"result": {result}} }

	if c := post("spokeo", mark("listed")); c != http.StatusBadRequest {
		t.Errorf("never contacted: %d", c)
	}
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	sendRecord(t, s, "default", "acme-eu", time.Now().Add(-40*24*time.Hour))

	if c := post("ghost", mark("listed")); c != http.StatusNotFound {
		t.Errorf("unknown broker: %d", c)
	}
	if c := post("acme-eu", mark("listed")); c != http.StatusBadRequest {
		t.Errorf("not a people-search broker: %d", c)
	}
	if c := post("spokeo", mark("gone")); c != http.StatusBadRequest {
		t.Errorf("bad result: %d", c)
	}
	if c := post("spokeo", url.Values{"result": {"listed"}, "note": {strings.Repeat("x", 201)}}); c != http.StatusBadRequest {
		t.Errorf("long note: %d", c)
	}
	if c := do(t, nilStoreServer(t), http.MethodPost, "/api/brokers/spokeo/listing-check", true, mark("listed")).Code; c != http.StatusInternalServerError {
		t.Errorf("no db: %d", c)
	}

	rec := do(t, s, http.MethodPost, "/api/brokers/spokeo/listing-check", true, url.Values{"result": {"listed"}, "note": {" seen on page\x07 1 "}})
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "Listed again") || !strings.Contains(body, "still listed") || !strings.Contains(body, `id="check-mobile-spokeo"`) {
		t.Fatalf("mark listed: %d %s", rec.Code, body)
	}
	got, _ := s.historyStore.ListingChecks("default", "spokeo")
	if len(got) != 1 || got[0].Result != history.CheckListed || got[0].Note != "seen on page 1" {
		t.Errorf("stored = %+v", got)
	}

	// not found replaces the badge: only the newest check counts
	body = do(t, s, http.MethodPost, "/api/brokers/spokeo/listing-check", true, mark("not_found")).Body.String()
	if strings.Contains(body, "Listed again") || !strings.Contains(body, ": not found") {
		t.Errorf("after not_found: %s", body)
	}
}

// The date sits inside a translated sentence, so it is ISO 8601: the same in every language.
func TestListingCheckDateIsISO(t *testing.T) {
	s := listingServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	_ = s.historyStore.AddListingCheck("default", "spokeo", history.CheckListed, "")
	day := time.Now().UTC().Format("2006-01-02") // the store keeps UTC
	for accept, want := range map[string]string{"": "Checked " + day + ": still listed", "de": "Geprüft am " + day + ": weiterhin gelistet"} {
		req := loopbackRequest(http.MethodGet, "/brokers?status=all", nil)
		req.Header.Set("Accept-Language", accept)
		rec := httptest.NewRecorder()
		s.setupRouter().ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("Accept-Language %q: missing %q", accept, want)
		}
	}
}

func TestListingCheckIsProfileScoped(t *testing.T) {
	s := listingServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	if c := do(t, s, http.MethodPost, "/api/brokers/spokeo/listing-check", true, url.Values{"result": {"listed"}}).Code; c != http.StatusOK {
		t.Fatalf("default: %d", c)
	}
	// the spouse never contacted Spokeo, so there is no check box, no mark, no count
	page := getAs(t, s, http.MethodGet, "/brokers?status=all", "spouse", nil)
	if strings.Contains(page, "Check if listed") || strings.Contains(page, "Listed again") {
		t.Error("spouse's page shows the default profile's check")
	}
	req := loopbackRequest(http.MethodPost, "/api/brokers/spokeo/listing-check", strings.NewReader("result=listed"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(profileCookie("spouse"))
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("spouse mark: %d", rec.Code)
	}
	if got, _ := s.historyStore.ListingChecks("spouse", ""); len(got) != 0 {
		t.Errorf("spouse has checks: %+v", got)
	}
}

func TestBrokersPageCheckLink(t *testing.T) {
	s := listingServer(t)
	s.brokers().Brokers = append(s.brokers().Brokers, s.brokers().Brokers[0])
	s.brokers().Brokers[3].ID, s.brokers().Brokers[3].Name, s.brokers().Brokers[3].SearchURL = "nolink", "No Link", ""
	s.brokers().Brokers[3].Website = "https://nolink.example.com"
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	sendRecord(t, s, "default", "nolink", time.Now().Add(-40*24*time.Hour))
	sendRecord(t, s, "default", "acme-eu", time.Now().Add(-40*24*time.Hour))

	page := do(t, s, http.MethodGet, "/brokers?status=all", false).Body.String()
	if !strings.Contains(page, `href="https://www.spokeo.com/Test-default" target="_blank" rel="noopener noreferrer"`) {
		t.Error("search link missing or without rel/target")
	}
	if !strings.Contains(page, `href="https://nolink.example.com" target="_blank" rel="noopener noreferrer"`) || !strings.Contains(page, "No search link for this broker") {
		t.Error("website fallback missing")
	}
	// two people-search brokers, each in the table and the phone cards; the marketing one gets none
	if n := strings.Count(page, `<details class="check">`); n != 4 {
		t.Errorf("%d check blocks, want 4", n)
	}

	// a never-contacted people-search broker gets none
	s2 := listingServer(t)
	if p := do(t, s2, http.MethodGet, "/brokers?status=all", false).Body.String(); strings.Contains(p, "Check if listed") {
		t.Error("check shown for a broker never contacted")
	}
}

func TestListingFlowMakesNoOutboundRequestOrLog(t *testing.T) {
	ct := &countingTransport{}
	oldT, oldC := http.DefaultTransport, http.DefaultClient
	http.DefaultTransport, http.DefaultClient = ct, &http.Client{Transport: ct}
	var logs bytes.Buffer
	oldLog := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { http.DefaultTransport, http.DefaultClient = oldT, oldC; log.SetOutput(oldLog) })

	s := listingServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	do(t, s, http.MethodGet, "/brokers?status=all", false)
	do(t, s, http.MethodPost, "/api/brokers/spokeo/listing-check", true, url.Values{"result": {"listed"}})
	do(t, s, http.MethodGet, "/", false)
	if n := ct.n.Load(); n != 0 {
		t.Errorf("%d outbound request(s)", n)
	}
	if strings.Contains(logs.String(), "Test-default") || strings.Contains(logs.String(), "spokeo.com/") {
		t.Errorf("the search link reached the log: %s", logs.String())
	}
	checks, _ := s.historyStore.ListingChecks("default", "")
	if len(checks) != 1 || strings.Contains(checks[0].Note, "http") {
		t.Errorf("stored = %+v", checks)
	}
}

func TestHomeListingLines(t *testing.T) {
	s := listingServer(t)
	if p := do(t, s, http.MethodGet, "/", false).Body.String(); strings.Contains(p, "Not found when checked") {
		t.Error("lines shown before any check")
	}
	sendRecord(t, s, "default", "spokeo", time.Now().Add(-40*24*time.Hour))
	_ = s.historyStore.AddListingCheck("default", "spokeo", history.CheckListed, "")
	p := do(t, s, http.MethodGet, "/", false).Body.String()
	if !strings.Contains(p, "Listed again") || strings.Contains(p, "Not found when checked") {
		t.Error("want the line with a count, and only that one")
	}
}

func profileCookie(id string) *http.Cookie {
	return &http.Cookie{Name: activeProfileCookie, Value: id, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}
