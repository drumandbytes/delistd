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

func copyEngine(t *testing.T, removal, followUp bool) *Engine {
	t.Helper()
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	e.SetEnglishCopy(removal, followUp)
	return e
}

var copyProfile = config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.org", Phone: "+371 20000000", Country: "DE"}

func TestEnglishCopyRemoval(t *testing.T) {
	de := broker.Broker{Name: "Acme", Language: "de"}
	en, err := copyEngine(t, false, false).Render("gdpr", copyProfile, broker.Broker{Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	local, err := copyEngine(t, false, false).Render("gdpr", copyProfile, de)
	if err != nil {
		t.Fatal(err)
	}
	both, err := copyEngine(t, true, false).Render("gdpr", copyProfile, de)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimRight(local.Body, "\n") + "\n\n" + EnglishSeparator + "\n\n" + en.Body; strings.TrimRight(both.Body, "\n") != strings.TrimRight(want, "\n") {
		t.Errorf("combined body wrong:\n%s", both.Body)
	}
	if both.Subject != local.Subject+" / "+en.Subject {
		t.Errorf("subject = %q", both.Subject)
	}
	if both.Template != "gdpr.de" {
		t.Errorf("template recorded = %q, want gdpr.de", both.Template)
	}
	if local.Body == both.Body {
		t.Error("kind off must not add the copy")
	}
	// the follow-up switch does not affect a removal letter
	if x, _ := copyEngine(t, false, true).Render("gdpr", copyProfile, de); x.Body != local.Body {
		t.Error("followup setting leaked into the removal letter")
	}
}

func TestEnglishCopyFollowUp(t *testing.T) {
	de := broker.Broker{Name: "Acme", Language: "de"}
	orig := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	on := copyEngine(t, false, true)
	got, err := on.RenderFollowUp("gdpr-followup", copyProfile, de, orig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Body, EnglishSeparator) || !strings.Contains(got.Body, "March 5, 2026") || !strings.Contains(got.Body, "2026-03-05") {
		t.Errorf("follow-up copy missing:\n%s", got.Body)
	}
	if !strings.Contains(got.Subject, " / Follow-up:") {
		t.Errorf("subject = %q", got.Subject)
	}
	if got.Template != "gdpr-followup.de" {
		t.Errorf("template = %q", got.Template)
	}
	// rebuilt from history (RenderFollowUpAt) carries it too
	at, err := on.RenderFollowUpAt("gdpr-followup.de", copyProfile, de, orig, orig.AddDate(0, 1, 0), false)
	if err != nil || !strings.Contains(at.Body, EnglishSeparator) {
		t.Errorf("RenderFollowUpAt: %v\n%s", err, at.Body)
	}
	off, _ := copyEngine(t, true, false).RenderFollowUp("gdpr-followup", copyProfile, de, orig)
	if strings.Contains(off.Body, EnglishSeparator) {
		t.Error("followup kind off still added the copy")
	}
}

func TestEnglishCopySkipsEnglishAndLocalLaw(t *testing.T) {
	e := copyEngine(t, true, true)
	for name, b := range map[string]broker.Broker{
		"gdpr":    {Name: "Acme"},                 // English letter
		"ukgdpr":  {Name: "Acme", Language: "de"}, // English letter, language ignored
		"ccpa":    {Name: "Acme", Language: "de"}, // not localizable
		"lgpd":    {Name: "Acme", Language: "pt"}, // local-law letter in its own language
		"lfpdppp": {Name: "Acme"},
		"lpdp":    {Name: "Acme"},
		"popia":   {Name: "Acme"},
		"gdpr.xx": {Name: "Acme", Language: "de"},
	} {
		got, err := e.Render(name, copyProfile, b)
		if name == "gdpr.xx" { // unknown template
			if err == nil {
				t.Errorf("%s: want an error", name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(got.Body, EnglishSeparator) || strings.Contains(got.Subject, " / ") {
			t.Errorf("%s was duplicated:\n%s", name, got.Body)
		}
	}
	// a language with no variant falls back to the English letter: no copy either
	if got, _ := e.Render("gdpr", copyProfile, broker.Broker{Name: "Acme", Language: "xx"}); strings.Contains(got.Body, EnglishSeparator) {
		t.Error("unknown language got a copy")
	}
}

func TestEnglishCopyEveryLanguageAndMinimal(t *testing.T) {
	e := copyEngine(t, true, true)
	p := config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.org", Phone: "+371 20000000", Address: "Brivibas iela 1", Country: "DE"}
	e.SetMinimal(true)
	orig := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	for _, lang := range []string{"da", "de", "es", "et", "fi", "fr", "it", "nl", "no", "pl", "pt", "sk", "sv"} {
		b := broker.Broker{Name: "Acme", Language: lang}
		for _, followUp := range []bool{false, true} {
			var got *Email
			var err error
			if followUp {
				got, err = e.RenderFollowUp("gdpr-followup", p, b, orig)
			} else {
				got, err = e.Render("gdpr", p, b)
			}
			if err != nil {
				t.Fatalf("%s: %v", lang, err)
			}
			local, english, ok := strings.Cut(got.Body, EnglishSeparator)
			if !ok || strings.Count(got.Body, EnglishSeparator) != 1 {
				t.Fatalf("%s followUp=%v: separator missing or repeated", lang, followUp)
			}
			if strings.Contains(local, "English version") || !strings.Contains(english, "Jane Doe") || !strings.Contains(english, "erasure") {
				t.Errorf("%s: halves wrong\n%s", lang, got.Body)
			}
			if strings.Contains(got.Body, "Brivibas") || strings.Contains(got.Body, "+371") {
				t.Errorf("%s: minimal_details not applied to both halves", lang)
			}
			if strings.Contains(got.Body, "<no value>") {
				t.Errorf("%s: unrendered field", lang)
			}
		}
	}
}

func TestUseConfigEnglishCopy(t *testing.T) {
	de := broker.Broker{Name: "Acme", Language: "de"}
	cases := []struct {
		name string
		kind config.KindList
		want bool
	}{
		{"absent is the default (on)", nil, true},
		{"explicit empty is off", config.KindList{}, false},
		{"removal listed", config.KindList{"removal"}, true},
		{"only complaint", config.KindList{"complaint"}, false},
	}
	for _, c := range cases {
		e, _ := NewEngine()
		cfg := &config.Config{}
		cfg.Options.EnglishCopy = c.kind
		if err := e.UseConfig(cfg); err != nil {
			t.Fatal(err)
		}
		got, _ := e.Render("gdpr", copyProfile, de)
		if has := strings.Contains(got.Body, EnglishSeparator); has != c.want {
			t.Errorf("%s: copy = %v, want %v", c.name, has, c.want)
		}
	}
}
