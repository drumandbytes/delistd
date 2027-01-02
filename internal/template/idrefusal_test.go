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

func TestIDRefusalName(t *testing.T) {
	for in, want := range map[string]string{
		"gdpr": "gdpr-idrefusal", "gdpr.de": "gdpr-idrefusal", "ai-provider": "gdpr-idrefusal", "ukgdpr": "ukgdpr-idrefusal",
		"ccpa": "", "generic": "", "custom": "", "lgpd": "", "gdpr-idrefusal": "",
	} {
		if got := IDRefusalName(in); got != want {
			t.Errorf("IDRefusalName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every language must name the request, the articles it leans on and how to
// check the person instead, and give away nothing beyond name and email.
func TestIDRefusalLetters(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Māris", LastName: "Popens", Email: "m@example.org", Phone: "+371 20000000", Address: "Brīvības iela 1",
		Country: "DE", DateOfBirth: "1980-01-01", NationalID: "123456-12345", AdditionalEmails: []string{"x@example.org"}, NameVariants: []string{"M. Popens"}}
	orig := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	check := func(name, lang, date string, want ...string) {
		t.Helper()
		got, err := e.RenderIDRefusal(name, p, broker.Broker{Name: "Acme", Language: lang}, orig)
		if err != nil {
			t.Fatalf("%s %s: %v", name, lang, err)
		}
		if lang != "" && got.Template != name+"."+lang {
			t.Errorf("%s: template %q", lang, got.Template)
		}
		for _, v := range append(want, "Acme", "Māris Popens", "m@example.org", date) {
			if !strings.Contains(got.Body, v) {
				t.Errorf("%s %s: body lacks %q", name, lang, v)
			}
		}
		for _, bad := range []string{"+371", "Brīvības", "1980", "123456", "x@example.org", "M. Popens", "<no value>", "{{"} {
			if strings.Contains(got.Body, bad) {
				t.Errorf("%s %s: body has %q", name, lang, bad)
			}
		}
	}
	articles := []string{"17", "12", "5", "77", "01/2022", "74", "75"}
	check("gdpr-idrefusal", "", "March 5, 2026", articles...)
	for l := range langSubjects {
		check("gdpr-idrefusal", l, "2026-03-05", articles...)
	}
	check("ukgdpr-idrefusal", "", "5 March 2026", "Article 12(6) UK GDPR", "Information Commission (ICO)")

	if _, err := e.Render("gdpr-idrefusal", p, broker.Broker{Name: "X"}); err == nil {
		t.Error("rendered without the date of the original request")
	}
	e.SetEnglishCopy(false, true)
	both, _ := e.RenderIDRefusal("gdpr-idrefusal", p, broker.Broker{Name: "Acme", Language: "de"}, orig)
	if !strings.Contains(both.Body, EnglishSeparator) || !strings.Contains(both.Body, "WHAT I ASK YOU TO DO") {
		t.Error("english_copy: [followup] did not add the English text")
	}
}
