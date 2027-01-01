// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestFollowUpName(t *testing.T) {
	for in, want := range map[string]string{
		"gdpr": "gdpr-followup", "gdpr.de": "gdpr-followup", "ukgdpr": "ukgdpr-followup", "privacyau": "privacyau-followup",
		"ccpa": "", "cpa": "", "generic": "", "custom": "", "lgpd": "", "gdpr-followup": "",
	} {
		if got := FollowUpName(in); got != want {
			t.Errorf("FollowUpName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFollowUpNeedsOriginalDate(t *testing.T) {
	e, _ := NewEngine()
	if _, err := e.Render("gdpr-followup", config.Profile{Email: "a@example.org"}, broker.Broker{Name: "X"}); err == nil {
		t.Fatal("a follow-up rendered without the original date")
	}
}

// Every language of the follow-up must carry what identifies the person, the
// original date, the 14-day ask, the complaint right and no unset field.
func TestLocalizedFollowUp(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{
		FirstName: "Māris", LastName: "Popens", Email: "m@example.org", Phone: "+371 20000000",
		Address: "Brīvības iela 1", Country: "DE", AdditionalEmails: []string{"x@example.org"}, NameVariants: []string{"M. Popens"},
	}
	orig := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	english, err := e.RenderFollowUpAt("gdpr-followup", p, broker.Broker{Name: "Acme"}, orig, time.Now(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(english.Body, "March 5, 2026") || !strings.Contains(english.Body, "14 days") || english.Template != "gdpr-followup" {
		t.Errorf("english follow-up:\n%s", english.Body)
	}
	var langs []string
	for name := range e.byName {
		if l, ok := strings.CutPrefix(name, "gdpr-followup."); ok {
			langs = append(langs, l)
		}
	}
	if len(langs) != 23 {
		t.Fatalf("%d localized follow-ups, want 23: %v", len(langs), langs)
	}
	// every language that has a gdpr letter has a follow-up, and the other way round
	for name := range e.byName {
		if l, ok := strings.CutPrefix(name, "gdpr."); ok {
			if _, has := e.byName["gdpr-followup."+l]; !has {
				t.Errorf("gdpr.%s has no follow-up", l)
			}
		}
	}
	for _, lang := range langs {
		got, err := e.RenderFollowUpAt("gdpr-followup", p, broker.Broker{Name: "Acme", Language: lang}, orig, time.Now(), false)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if got.Template != "gdpr-followup."+lang {
			t.Errorf("%s: template %q", lang, got.Template)
		}
		if got.Subject == english.Subject || got.Subject == defaultSubject {
			t.Errorf("%s: subject not localized: %q", lang, got.Subject)
		}
		for _, v := range []string{"Acme", "Māris Popens", "m@example.org", "x@example.org", "M. Popens", "2026-03-05", "14"} {
			if !strings.Contains(got.Body, v) {
				t.Errorf("%s: body missing %q", lang, v)
			}
		}
		// the full details block is not restated
		for _, bad := range []string{"+371 20000000", "Brīvības", "Germany", "<no value>", "{{"} {
			if strings.Contains(got.Body, bad) {
				t.Errorf("%s: body has %q", lang, bad)
			}
		}
		for _, art := range []string{"17", "12", "77"} {
			if !strings.Contains(got.Body, art) {
				t.Errorf("%s: missing article %s", lang, art)
			}
		}
	}
	// no language variant: English
	fb, _ := e.RenderFollowUpAt("gdpr-followup", p, broker.Broker{Name: "Acme", Language: "xx"}, orig, time.Now(), false)
	if fb.Template != "gdpr-followup" {
		t.Errorf("fallback template %q", fb.Template)
	}
}

func TestUKGDPRFollowUp(t *testing.T) {
	e, _ := NewEngine()
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "GB"}
	m, err := e.RenderFollowUpAt("ukgdpr-followup", p, broker.Broker{Name: "Acme"}, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"10 February 2026", "1 April 2026", "Article 12A", "relevant time", "Information Commission (ICO)", "14 days", "United Kingdom"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("missing %q:\n%s", want, m.Body)
		}
	}
	if m.Template != "ukgdpr-followup" || strings.Contains(m.Body, "<no value>") {
		t.Errorf("template %q", m.Template)
	}
}

// The OAIC needs a complaint to the company first (s 40(1A)), so the
// Australian follow-up must say that it is one.
func TestPrivacyAUFollowUp(t *testing.T) {
	e, _ := NewEngine()
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Phone: "+61 400 000 000", Country: "AU"}
	m, err := e.RenderFollowUpAt("privacyau-followup", p, broker.Broker{Name: "Acme"}, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"10 February 2026", "1 April 2026", "This is a privacy complaint to you", "section 40(1A)", "within 30 days of this email", "APP 7.7", "APP 12.4", "APP 11.2", "Country: Australia"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("missing %q:\n%s", want, m.Body)
		}
	}
	for _, bad := range []string{"GDPR", "14 days", "+61", "<no value>"} {
		if strings.Contains(m.Body, bad) {
			t.Errorf("body has %q", bad)
		}
	}
	if m.Template != "privacyau-followup" || m.Subject != subjects["privacyau-followup"] {
		t.Errorf("template %q subject %q", m.Template, m.Subject)
	}
}

// The OAIC complaint says, when no follow-up went out, that the request asked
// the company to treat it as a complaint (s 40(1A)). Keep the letter true to that.
func TestPrivacyAURequestInvitesComplaint(t *testing.T) {
	e, _ := NewEngine()
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "AU"}
	m, err := e.Render("privacyau", p, broker.Broker{Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Body, "treat this letter as my complaint to you") {
		t.Errorf("request no longer asks to be treated as a complaint:\n%s", m.Body)
	}
}

func TestFollowUpHonorsMinimal(t *testing.T) {
	e, _ := NewEngine()
	p := config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.org", Country: "DE", AdditionalEmails: []string{"other@example.org"}, NameVariants: []string{"J. Doe"}}
	orig := time.Now().AddDate(0, -2, 0)
	e.SetMinimal(true)
	m, err := e.RenderFollowUpAt("gdpr-followup", p, broker.Broker{Name: "Acme"}, orig, time.Now(), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"other@example.org", "J. Doe"} {
		if strings.Contains(m.Body, bad) {
			t.Errorf("minimal follow-up has %q", bad)
		}
	}
	for _, want := range []string{"Jane Doe", "jane@example.org", "Germany"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("minimal follow-up lost %q", want)
		}
	}
	// the evidence rebuild keeps the full profile
	r, err := e.RenderFollowUpAt("gdpr-followup", p, broker.Broker{Name: "Acme"}, orig, time.Now(), false)
	if err != nil || !strings.Contains(r.Body, "other@example.org") {
		t.Errorf("RenderFollowUpAt must ignore minimal: %v", err)
	}
}

func TestKVKKFollowUp(t *testing.T) {
	if got := FollowUpName("kvkk"); got != "kvkk-followup" {
		t.Fatalf("FollowUpName(kvkk) = %q", got)
	}
	e, _ := NewEngine()
	p := config.Profile{FirstName: "Ayşe", LastName: "Demir", Email: "ayse@example.com", Country: "TR", NationalID: "12345678901"}
	m, err := e.RenderFollowUpAt("kvkk-followup", p, broker.Broker{Name: "Acme"}, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"2026-02-10", "2026-04-01", "6698", "13. madde", "14. madde", "Acme", "Ayşe Demir", "12345678901", "Türkiye", "talebimi", "kimlik veya pasaport numarası"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("missing %q:\n%s", want, m.Body)
		}
	}
	if m.Template != "kvkk-followup" || m.Subject != subjects["kvkk-followup"] || strings.Contains(m.Body, "<no value>") {
		t.Errorf("template %q subject %q", m.Template, m.Subject)
	}
	if strings.Contains(m.Body, "Adres:") {
		t.Error("address line printed with no address set")
	}
	p.Address, p.City, p.ZipCode = "Atatürk Cd. 1", "Çankaya", "06420"
	m, _ = e.RenderFollowUpAt("kvkk-followup", p, broker.Broker{Name: "Acme"}, time.Now(), time.Now(), false)
	for _, want := range []string{"- Adres: Atatürk Cd. 1", "- İlçe/şehir: Çankaya", "- Posta kodu: 06420"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("missing %q:\n%s", want, m.Body)
		}
	}
	p.NationalID = ""
	m, _ = e.RenderFollowUpAt("kvkk-followup", p, broker.Broker{Name: "Acme"}, time.Now(), time.Now(), false)
	if strings.Contains(m.Body, "kimlik veya pasaport") {
		t.Error("ID line printed with no ID set")
	}
}
