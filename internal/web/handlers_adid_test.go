package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestProfileFormKeepsAdvertisingIDs(t *testing.T) {
	existing := config.Profile{FirstName: "A", AdvertisingIDs: []config.AdvertisingID{{Label: "phone", ID: "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"}}}

	// a form without the field (setup wizard, add profile) leaves them alone
	r := httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"first_name": {"B"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form, _ := buildProfileFromForm(r)
	if got := applyProfileForm(existing, form); len(got.AdvertisingIDs) != 1 {
		t.Errorf("IDs lost by a form with no such field: %+v", got.AdvertisingIDs)
	}

	// an empty field clears them, a bad one is an error
	r = httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"advertising_ids": {""}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form, _ = buildProfileFromForm(r)
	if got := applyProfileForm(existing, form); len(got.AdvertisingIDs) != 0 {
		t.Errorf("empty field did not clear: %+v", got.AdvertisingIDs)
	}
	r = httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"advertising_ids": {"phone=nope"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, errs := buildProfileFromForm(r); errs["advertising_ids"] == "" {
		t.Error("bad ID not reported")
	}
}

func TestReviewPageOffersAdIDReply(t *testing.T) {
	s := smokeServer(t)
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	cfg := s.getConfig()
	cfg.Profiles[0].AdvertisingIDs = []config.AdvertisingID{{Label: "phone", ID: id}}

	asks := &history.BrokerResponse{ProfileID: cfg.Profiles[0].ID, BrokerID: "acme-eu", BrokerName: "Acme EU", ResponseType: "no_data_held",
		EmailFrom: "DPO <dpo@acme.example>", EmailSubject: "Re: Erasure", AsksAdID: true}
	plain := &history.BrokerResponse{ProfileID: cfg.Profiles[0].ID, BrokerID: "acme-eu", BrokerName: "Acme EU", ResponseType: "success", EmailSubject: "Done"}
	for _, r := range []*history.BrokerResponse{asks, plain} {
		if err := s.historyStore.AddBrokerResponse(r); err != nil {
			t.Fatal(err)
		}
	}

	body := do(t, s, http.MethodGet, fmt.Sprintf("/pipeline/responses/%d", asks.ID), false).Body.String()
	for _, want := range []string{"Reply with advertising ID", "dpo@acme.example", id} {
		if !strings.Contains(body, want) {
			t.Errorf("review page lacks %q", want)
		}
	}
	if body := do(t, s, http.MethodGet, fmt.Sprintf("/pipeline/responses/%d", plain.ID), false).Body.String(); strings.Contains(body, id) || strings.Contains(body, "Reply with advertising ID") {
		t.Error("a reply that did not ask shows the advertising ID section")
	}

	// manual mode (the test config has no sending account): the page says so and nothing is claimed
	rec := post(t, s, fmt.Sprintf("/pipeline/responses/%d/reply-adid", asks.ID), url.Values{"label": {"phone"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "mail app") {
		t.Errorf("send without an account: %d", rec.Code)
	}
	if prior, _ := s.historyStore.AdIDReplies(cfg.Profiles[0].ID, "acme-eu"); len(prior) != 0 {
		t.Errorf("a refused send left a claim: %+v", prior)
	}
}

func TestAdIDReviewPageTwoDevicesAndEscaping(t *testing.T) {
	s := smokeServer(t)
	const phone, tablet = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b", "11111111-2222-3333-4444-555555555555"
	cfg := s.getConfig()
	cfg.Profiles[0].AdvertisingIDs = []config.AdvertisingID{{Label: `ph"><script>x</script>`, ID: phone}, {Label: "tablet", ID: tablet}}
	r := &history.BrokerResponse{ProfileID: cfg.Profiles[0].ID, BrokerID: "acme-eu", BrokerName: "Acme EU", ResponseType: "no_data_held",
		EmailFrom: "dpo@acme.example", EmailSubject: `Re: <img src=x onerror=alert(1)>`, AsksAdID: true, Unverified: true}
	if err := s.historyStore.AddBrokerResponse(r); err != nil {
		t.Fatal(err)
	}
	page := fmt.Sprintf("/pipeline/responses/%d", r.ID)

	body := do(t, s, http.MethodGet, page, false).Body.String()
	if !strings.Contains(body, phone) || strings.Contains(body, tablet) {
		t.Error("with two devices and no label the page should start on the first one")
	}
	if !strings.Contains(body, "could not be verified") {
		t.Error("an unverified reply shows no warning")
	}
	for _, raw := range []string{"<script>x</script>", "<img src=x"} {
		if strings.Contains(body, raw) {
			t.Errorf("unescaped %q in the review page", raw)
		}
	}
	if body := do(t, s, http.MethodGet, page+"?label=tablet", false).Body.String(); !strings.Contains(body, tablet) || strings.Contains(body, phone) {
		t.Error("?label=tablet did not switch the preview")
	}

	// the edit form shows the label escaped too
	edit := do(t, s, http.MethodGet, "/settings/profiles/"+cfg.Profiles[0].ID+"/edit", false).Body.String()
	if strings.Contains(edit, "<script>x</script>") {
		t.Error("unescaped label on the profile edit page")
	}
}
