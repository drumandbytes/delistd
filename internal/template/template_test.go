// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestSetCustomRemovesTemplate(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetCustom("Hello {{.BrokerName}}"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(CustomName, config.Profile{}, broker.Broker{Name: "X"}); err != nil {
		t.Fatal(err)
	}
	if err := e.SetCustom(""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(CustomName, config.Profile{}, broker.Broker{}); err == nil {
		t.Error("custom template still renders after removal")
	}
	if err := e.SetCustom("Subject: only a subject\n"); err == nil {
		t.Error("empty body accepted")
	}
}

func TestUseConfigAndRenderErrors(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.UseConfig(nil); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Options: config.Options{CustomTemplate: "Hi {{.BrokerName}}"}}
	if err := e.UseConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(CustomName, config.Profile{}, broker.Broker{Name: "X"}); err != nil {
		t.Fatal(err)
	}
	cfg.Options.CustomTemplate = "{{index .FullName 99}}"
	if err := e.UseConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(CustomName, config.Profile{}, broker.Broker{}); err == nil {
		t.Error("runtime template error not reported")
	}
	if err := e.SetCustom("{{.Unclosed"); err == nil {
		t.Error("syntax error accepted")
	}
}

func TestCheckCustom(t *testing.T) {
	if err := CheckCustom("Hi {{.FullName}}"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "Hi {{.Nope}}", "{{.Unclosed"} {
		if err := CheckCustom(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCustomSubjectLine(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetCustom("Subject: Erase me\r\n\r\nBody for {{.BrokerName}}"); err != nil {
		t.Fatal(err)
	}
	mail, err := e.Render(CustomName, config.Profile{}, broker.Broker{Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if mail.Subject != "Erase me" || mail.Body != "Body for Acme" {
		t.Errorf("got %q / %q", mail.Subject, mail.Body)
	}

	// the subject line is a template too
	if err := e.SetCustom("Subject: Erasure for {{.BrokerName}}\n\nBody"); err != nil {
		t.Fatal(err)
	}
	if mail, err = e.Render(CustomName, config.Profile{}, broker.Broker{Name: "Acme"}); err != nil || mail.Subject != "Erasure for Acme" {
		t.Errorf("subject = %q, err %v", mail.Subject, err)
	}
	for _, bad := range []string{"Subject: {{.Nope}}\n\nBody", "Subject: hi\rBcc: x\n\nBody", "Body\rmore"} {
		if err := CheckCustom(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestLocalizedGDPR(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{
		FirstName: "Māris", LastName: "Popens", Email: "m@example.org", Phone: "+371 20000000",
		Address: "Brīvības iela 1", City: "Rīga", State: "Vidzeme", ZipCode: "LV-1010", Country: "DE",
		DateOfBirth: "1990-01-02", AdditionalEmails: []string{"x@example.org"}, AdditionalPhones: []string{"+371 21111111"},
		NameVariants: []string{"M. Popens"}, PreviousAddresses: []string{"Tartu mnt 15"},
	}
	english, err := e.Render("gdpr", p, broker.Broker{Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	var langs []string
	for name := range e.byName {
		if l, ok := strings.CutPrefix(name, "gdpr."); ok {
			langs = append(langs, l)
		}
	}
	if len(langs) < 10 {
		t.Fatalf("only %d localized templates: %v", len(langs), langs)
	}
	for _, lang := range langs {
		got, err := e.Render("gdpr", p, broker.Broker{Name: "Acme", Language: lang})
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if got.Subject == english.Subject || got.Subject == defaultSubject {
			t.Errorf("%s: subject not localized: %q", lang, got.Subject)
		}
		// every profile field the English letter shows must appear here too
		for _, v := range []string{"Acme", "Māris Popens", "m@example.org", "+371 20000000", "Brīvības iela 1", "Rīga", "Vidzeme",
			"LV-1010", "1990-01-02", "x@example.org", "+371 21111111", "M. Popens", "Tartu mnt 15"} {
			if !strings.Contains(got.Body, v) {
				t.Errorf("%s: body missing %q", lang, v)
			}
		}
		if strings.Contains(got.Body, "Germany") || strings.Contains(got.Body, "<no value>") {
			t.Errorf("%s: country not localized or unset field leaked:\n%s", lang, got.Body)
		}
		if !strings.Contains(got.Body, "17") || !strings.Contains(got.Body, "12") {
			t.Errorf("%s: missing article references", lang)
		}
	}
}

func TestLocalizationFallsBackToEnglish(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "A", LastName: "B", Email: "a@example.org"}
	en, _ := e.Render("gdpr", p, broker.Broker{Name: "X"})
	for _, b := range []broker.Broker{{Name: "X", Language: "xx"}, {Name: "X", Language: " EN "}} {
		got, err := e.Render("gdpr", p, b)
		if err != nil || got.Body != en.Body || got.Subject != en.Subject {
			t.Errorf("language %q did not fall back to English (%v)", b.Language, err)
		}
	}
	// only gdpr is localized
	for _, name := range []string{"ccpa", "generic"} {
		a, _ := e.Render(name, p, broker.Broker{Name: "X"})
		b, _ := e.Render(name, p, broker.Broker{Name: "X", Language: "de"})
		if a.Body != b.Body {
			t.Errorf("%s changed with broker language", name)
		}
	}
}

// Every language tagged in the shipped broker lists must have a template.
func TestBrokerLanguagesHaveTemplates(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range [][]byte{data.BrokersYAML, data.BrokersVerifiedYAML} {
		var f struct {
			Brokers []broker.Broker `yaml:"brokers"`
		}
		if err := yaml.Unmarshal(src, &f); err != nil {
			t.Fatal(err)
		}
		for _, b := range f.Brokers {
			if _, ok := e.byName["gdpr."+b.Language]; b.Language != "" && !ok {
				t.Errorf("%s: language %q has no gdpr.%s template", b.ID, b.Language, b.Language)
			}
		}
	}
}

func TestResolveNameAndEmailTemplate(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "A", LastName: "B", Email: "a@example.org"}
	for _, c := range []struct {
		name string
		b    broker.Broker
		want string
	}{
		{"gdpr", broker.Broker{Language: "de"}, "gdpr.de"},
		{"gdpr", broker.Broker{Language: " FR "}, "gdpr.fr"},
		{"gdpr", broker.Broker{Language: "xx"}, "gdpr"},
		{"gdpr", broker.Broker{}, "gdpr"},
		{"ccpa", broker.Broker{Language: "de"}, "ccpa"},
		{"gdpr.de", broker.Broker{Language: "fr"}, "gdpr.de"},
	} {
		if got := ResolveName(c.name, c.b); got != c.want {
			t.Errorf("ResolveName(%q, %q) = %q, want %q", c.name, c.b.Language, got, c.want)
		}
		m, err := e.Render(c.name, p, c.b)
		if err != nil || m.Template != c.want {
			t.Errorf("Render(%q, %q).Template = %q (%v), want %q", c.name, c.b.Language, m.Template, err, c.want)
		}
	}
}

func TestLocalLawTemplatesRender(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "BR"}
	for name, cite := range map[string]string{"lgpd": "13.709", "lfpdppp": "LFPDPPP", "lpdp": "25.326", "popia": "POPIA", "appi": "個人情報保護法", "pipa": "개인정보 보호법", "kvkk": "6698", "fz152": "152-ФЗ", "pipl": "个人信息保护法", "uupdp": "UU PDP", "pdplvn": "Luật BVDLCN", "pdplsa": "م/19", "pdpatw": "個人資料保護法", "pdpams": "Akta 709", "pdplae": "لسنة 2021", "pdpleg": "151 لسنة 2020", "pdpasg": "Personal Data Protection Act 2012", "pdpohk": "Cap. 486", "privacyau": "Privacy Act 1988"} {
		m, err := e.Render(name, p, broker.Broker{Name: "Acme"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(m.Body, cite) || !strings.Contains(m.Body, "Acme") || strings.Contains(m.Body, "<no value>") {
			t.Errorf("%s: body missing citation or broker:\n%s", name, m.Body)
		}
		if m.Subject == defaultSubject || m.Template != name {
			t.Errorf("%s: subject %q template %q", name, m.Subject, m.Template)
		}
	}
}

// The Act has no general erasure right and does not cover every recipient, so
// the letter must keep the limits it states next to the requests.
func TestPrivacyAURender(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", State: "VIC", ZipCode: "3000", Country: "Australia"}
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	m, err := e.RenderAt("privacyau", p, broker.Broker{Name: "Acme"}, at, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"no general right to erasure", "to the extent the Act applies to you",
		"APP 7.6(e)", "APP 12.1", "APP 6.1(a)", "APP 3.3(a)", "APP 8.2(b)", "APP 11.2", "section 6D(4)(c) and (d)", "section 5B", "section 20A(2)",
		"set no number of days", "treats 30 days as a reasonable period in most cases", "must not be excessive (APP 12.8)", "treat this letter as my complaint", "State or territory: VIC", "Postcode: 3000", "2 January 2026",
	} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q:\n%s", want, m.Body)
		}
	}
	for _, bad := range []string{"GDPR", "Phone:", "Date of birth:"} {
		if strings.Contains(m.Body, bad) {
			t.Errorf("body contains %q", bad)
		}
	}
}

func TestUKGDPRRender(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "GB"}
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	m, err := e.RenderAt("ukgdpr", p, broker.Broker{Name: "Acme"}, at, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"UK General Data Protection Regulation", "Article 12A", "Article 21(2)", "Article 19", "Article 17(3)", "Information Commission", "2 January 2026", "United Kingdom"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q:\n%s", want, m.Body)
		}
	}
	if strings.Contains(m.Body, "<no value>") || m.Template != "ukgdpr" {
		t.Errorf("template %q body:\n%s", m.Template, m.Body)
	}
}

func TestMinimalDetails(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{
		FirstName: "Jane", LastName: "Doe", Email: "jane@example.org", Phone: "+371 20000000",
		Address: "Brivibas iela 1", City: "Riga", State: "Vidzeme", ZipCode: "LV-1010", Country: "DE",
		DateOfBirth: "1990-01-02", AdditionalEmails: []string{"other@example.org"}, AdditionalPhones: []string{"+371 21111111"},
		NameVariants: []string{"J. Doe"}, PreviousAddresses: []string{"Tartu mnt 15"},
	}
	extras := []string{"+371", "Brivibas", "Riga", "Vidzeme", "LV-1010", "1990", "other@example.org", "J. Doe", "Tartu"}
	b := broker.Broker{Name: "Acme"}
	for _, name := range []string{"gdpr", "ccpa", "generic"} {
		full, err := e.Render(name, p, b)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(full.Body, "Brivibas") || !strings.Contains(full.Body, "1990") {
			t.Fatalf("%s: default letter lost its details", name)
		}
		e.SetMinimal(true)
		min, err := e.Render(name, p, b)
		e.SetMinimal(false)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Jane Doe", "jane@example.org"} {
			if !strings.Contains(min.Body, want) {
				t.Errorf("%s minimal: missing %q", name, want)
			}
		}
		for _, bad := range extras {
			if strings.Contains(min.Body, bad) {
				t.Errorf("%s minimal: still has %q", name, bad)
			}
		}
	}
	e.SetMinimal(true)
	g, _ := e.Render("gdpr", p, b)
	if !strings.Contains(g.Body, "Germany") {
		t.Errorf("minimal gdpr lost the country:\n%s", g.Body)
	}
}

func TestRenderAtFollowsFlagNotOption(t *testing.T) {
	p := config.Profile{FirstName: "A", LastName: "B", Email: "a@example.org", Phone: "+1 555 0100"}
	for _, current := range []bool{false, true} {
		e, _ := NewEngine()
		e.SetMinimal(current)
		full, err := e.RenderAt("gdpr", p, broker.Broker{Name: "X"}, time.Now(), false)
		if err != nil || !strings.Contains(full.Body, "555") {
			t.Errorf("current=%v: stored full must keep details: %v", current, err)
		}
		min, err := e.RenderAt("gdpr", p, broker.Broker{Name: "X"}, time.Now(), true)
		if err != nil || strings.Contains(min.Body, "555") {
			t.Errorf("current=%v: stored minimal must drop details: %v", current, err)
		}
	}
}

func TestUseConfigSetsMinimal(t *testing.T) {
	e, _ := NewEngine()
	cfg := &config.Config{Options: config.Options{MinimalDetails: true}}
	if err := e.UseConfig(cfg); err != nil {
		t.Fatal(err)
	}
	m, _ := e.Render("gdpr", config.Profile{FirstName: "A", LastName: "B", Email: "a@example.org", Phone: "+1 555 0100"}, broker.Broker{Name: "X"})
	if strings.Contains(m.Body, "555") {
		t.Error("UseConfig did not enable minimal details")
	}
}

func TestLocalLawLettersLocalizeDateAndCountry(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Alex", LastName: "Example", Email: "a@example.com", Country: "JP"}
	at := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	em, err := e.RenderAt("appi", p, broker.Broker{Name: "X"}, at, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(em.Body, "December") || !strings.Contains(em.Body, "2026-12-19") || !strings.Contains(em.Body, "日本") {
		t.Errorf("appi letter should print an ISO date and a Japanese country name:\n%s", em.Body)
	}
}

func TestKVKKNationalID(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "TR"}
	plain, _ := e.Render("kvkk", p, broker.Broker{Name: "Acme"})
	if strings.Contains(plain.Body, "<no value>") || !strings.Contains(plain.Body, "talep etmeniz hâlinde iletirim") || strings.Contains(plain.Body, "numaram (yabancı") {
		t.Errorf("letter without an ID changed:\n%s", plain.Body)
	}
	p.NationalID = "12345678901"
	with, _ := e.Render("kvkk", p, broker.Broker{Name: "Acme"})
	if !strings.Contains(with.Body, "12345678901") {
		t.Errorf("ID not printed:\n%s", with.Body)
	}
	e.SetMinimal(true)
	min, _ := e.Render("kvkk", p, broker.Broker{Name: "Acme"})
	if strings.Contains(min.Body, "12345678901") {
		t.Error("minimal letter carries the ID")
	}
}

func TestKVKKNationality(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	b := broker.Broker{Name: "Acme"}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "TR", NationalID: "X1234567"}
	for _, name := range []string{"kvkk", "kvkk-followup"} {
		render := func(p config.Profile, minimal bool) string {
			var em *Email
			var err error
			if name == "kvkk" {
				em, err = e.RenderAt(name, p, b, time.Now(), minimal)
			} else {
				em, err = e.RenderFollowUpAt(name, p, b, time.Now(), time.Now(), minimal)
			}
			if err != nil || strings.Contains(em.Body, "<no value>") {
				t.Fatalf("%s: %v\n%s", name, err, em.Body)
			}
			return em.Body
		}
		plain := render(p, false)
		if strings.Contains(plain, "Uyruğum") || strings.Contains(plain, "- Uyruk") {
			t.Errorf("%s prints a nationality line with none set", name)
		}
		p.Nationality = "Alman"
		with := render(p, false)
		want := map[string]string{"kvkk": "Uyruğum: Alman.", "kvkk-followup": "- Uyruk: Alman"}[name]
		if !strings.Contains(with, want) {
			t.Errorf("%s: missing %q:\n%s", name, want, with)
		}
		if !strings.Contains(with, "X1234567") {
			t.Errorf("%s lost the ID", name)
		}
		if strings.Contains(render(p, true), "Alman") {
			t.Errorf("%s minimal letter carries the nationality", name)
		}
		p.Nationality = ""
	}
}
