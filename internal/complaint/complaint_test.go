// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package complaint

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/evidence"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

func sample() Data {
	return Data{
		Law: "GDPR", Authority: "Test DPA", FullName: "Jane Roe", Email: "jane@example.com",
		Address: "1 Road", DateOfBirth: "1990-01-02",
		ControllerName: "Acme Data", ControllerEmail: "dpo@acme.example", ControllerWebsite: "https://acme.example",
		Requests: []request{{"2026-01-05", "dpo@acme.example", "<abc@x>"}},
		Replies:  []reply{{"2026-01-09", "Re: erasure", "dpo@acme.example"}},
		Deadline: "2026-02-05", Today: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC).Format(isoDay),
	}
}

func TestEveryLanguageRenders(t *testing.T) {
	langs := Languages()
	if len(langs) < 24 {
		t.Fatalf("expected at least 24 languages, got %v", langs)
	}
	for _, l := range langs {
		for _, withReplies := range []bool{true, false} {
			d := sample()
			if !withReplies {
				d.Replies = nil
			}
			out, err := Render(l, d)
			if err != nil {
				t.Fatalf("%s: %v", l, err)
			}
			for _, want := range []string{"Jane Roe", "Acme Data", "Test DPA", "2026-02-05", "2026-01-05", "<abc@x>", "1 Road", "1990-01-02", "https://acme.example"} {
				if !strings.Contains(out, want) {
					t.Errorf("%s: missing %q", l, want)
				}
			}
			if strings.Contains(out, "<no value>") || strings.Contains(out, "{{") {
				t.Errorf("%s: unrendered placeholder", l)
			}
			if got := strings.Contains(out, "Re: erasure"); got != withReplies {
				t.Errorf("%s: replies listed=%v want %v", l, got, withReplies)
			}
		}
	}
}

func TestOptionalFieldsOmitted(t *testing.T) {
	d := sample()
	d.Address, d.DateOfBirth, d.ControllerEmail, d.ControllerWebsite = "", "", "", ""
	out, err := Render("en", d)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"Address:", "Date of birth:", "Website:", "- Email: \n"} {
		if strings.Contains(out, bad) {
			t.Errorf("empty field left a %q line", bad)
		}
	}
}

func TestEveryEUAuthorityHasALanguage(t *testing.T) {
	langs := Languages()
	for _, a := range dpa.All() {
		a := a
		if !Supported(&a) {
			continue
		}
		l := LangFor(&a)
		if !slices.Contains(langs, l) {
			t.Errorf("%s (%s): language %q has no template", a.Country, a.Code, l)
		}
		if _, ok := authorityLang[a.Code]; !ok && a.Code != "BE" && a.Code != "CH" {
			t.Errorf("%s (%s) has no entry in authorityLang", a.Country, a.Code)
		}
	}
}

func TestSupportedAndFallback(t *testing.T) {
	if Supported(dpa.ForCountry("US-CA")) || Supported(nil) {
		t.Error("non-GDPR authority must not be supported")
	}
	if !Supported(dpa.ForCountry("GB")) || !Supported(dpa.ForCountry("DE")) {
		t.Error("GB and DE must be supported")
	}
	if LangFor(dpa.ForCountry("DE")) != "de" || LangFor(dpa.ForCountry("BE")) != "en" || LangFor(nil) != "en" {
		t.Error("LangFor mapping")
	}
	out, err := Render("xx", sample())
	if err != nil || !strings.HasPrefix(out, "GDPR complaint") {
		t.Errorf("unknown language should render English, got %q, %v", out, err)
	}
}

func TestLocalLawComplaint(t *testing.T) {
	for _, l := range config.LocalLaws {
		law, authority := l.ID, l.Authority
		if authority == "" {
			continue
		}
		d := sample()
		d.Authority = authority
		out, err := Render(law, d)
		if err != nil {
			t.Fatalf("%s: %v", law, err)
		}
		for _, want := range []string{"Jane Roe", "Acme Data", authority, "2026-02-05", "<abc@x>"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: missing %q", law, want)
			}
		}
		if strings.Contains(out, "<no value>") {
			t.Errorf("%s: unrendered field", law)
		}
	}
	if slices.Contains(Languages(), "lgpd") {
		t.Error("local-law letters must not be offered as languages")
	}
}

func TestGenerateUsesTheLawOfTheRequest(t *testing.T) {
	sent := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	due := sent.AddDate(0, 0, 30)
	r := &evidence.EvidenceReport{
		Subject: evidence.DataSubject{FullName: "Jane Roe", Email: "jane@example.com"},
		Brokers: []evidence.BrokerEvidence{{
			BrokerID: "acme", BrokerName: "Acme Data", PastDeadline: true, DeadlineDate: &due,
			Requests: []evidence.RequestEvidence{{SentAt: sent, Recipient: "dpo@acme.example", Template: "lgpd", Status: "sent"}},
		}},
	}
	files, key, err := Generate(r, nil, "", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil || len(files) != 1 || key != "lgpd" || files[0].Authority != config.LocalLaws[0].Authority || !strings.Contains(files[0].Text, "ANPD") {
		t.Fatalf("got %v %q %v", files, key, err)
	}
	// a plain gdpr request without a GDPR authority is still unsupported
	r.Brokers[0].Requests[0].Template = "gdpr"
	if _, _, err := Generate(r, nil, "", time.Now(), false); err != ErrUnsupported {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

func TestGenerateWithEnglishCopy(t *testing.T) {
	sent := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	due := sent.AddDate(0, 0, 30)
	mk := func(tmpl string) *evidence.EvidenceReport {
		return &evidence.EvidenceReport{
			Subject:   evidence.DataSubject{FullName: "Jane Roe", Email: "jane@example.com"},
			Authority: &dpa.Authority{Code: "DE", Authority: "BfDI", Region: "European Union / EEA"},
			Brokers: []evidence.BrokerEvidence{{
				BrokerID: "acme", BrokerName: "Acme Data", PastDeadline: true, DeadlineDate: &due,
				Requests: []evidence.RequestEvidence{{SentAt: sent, Recipient: "dpo@acme.example", Template: tmpl, Status: "sent"}},
			}},
		}
	}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	en, _, err := Generate(mk("gdpr"), nil, "en", now, false)
	if err != nil {
		t.Fatal(err)
	}
	plain, key, err := Generate(mk("gdpr"), nil, "", now, false)
	if err != nil || key != "de" || strings.Contains(plain[0].Text, emailtmpl.EnglishSeparator) {
		t.Fatalf("plain: %q %v", key, err)
	}
	both, _, err := Generate(mk("gdpr"), nil, "", now, true)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimRight(plain[0].Text, "\n") + "\n\n" + emailtmpl.EnglishSeparator + "\n\n" + en[0].Text
	if both[0].Text != want {
		t.Errorf("combined complaint wrong:\n%s", both[0].Text)
	}
	// an English complaint and the local-law ones are never duplicated
	for _, c := range []struct{ tmpl, lang string }{{"gdpr", "en"}, {"lgpd", ""}, {"popia", ""}, {"lfpdppp", ""}, {"lpdp", ""}} {
		got, _, err := Generate(mk(c.tmpl), nil, c.lang, now, true)
		if err != nil {
			t.Fatalf("%s: %v", c.tmpl, err)
		}
		if strings.Contains(got[0].Text, emailtmpl.EnglishSeparator) {
			t.Errorf("%s/%s was duplicated", c.tmpl, c.lang)
		}
	}
	// an authority language without a template falls back to English: no copy
	if got, _, err := Generate(mk("gdpr"), nil, "xx", now, true); err != nil || strings.Contains(got[0].Text, emailtmpl.EnglishSeparator) {
		t.Errorf("fallback duplicated: %v", err)
	}
}

func TestWarningsNeedsAddress(t *testing.T) {
	ro := &dpa.Authority{Authority: "ANSPDCP", NeedsAddress: true}
	for _, c := range []struct {
		name string
		r    *evidence.EvidenceReport
		warn bool
	}{
		{"required, none on file", &evidence.EvidenceReport{Authority: ro}, true},
		{"required, country only", &evidence.EvidenceReport{Authority: ro, Subject: evidence.DataSubject{Address: "Romania"}}, true},
		{"required, given", &evidence.EvidenceReport{Authority: ro, Subject: evidence.DataSubject{Address: "Str. X 1, Romania", HasStreet: true}}, false},
		{"not required", &evidence.EvidenceReport{Authority: &dpa.Authority{Authority: "CNIL"}}, false},
		{"no authority", &evidence.EvidenceReport{}, false},
	} {
		if got := Warning(c.r); (got != "") != c.warn {
			t.Errorf("%s: warnings = %v", c.name, got)
		}
	}
	if w := Warning(&evidence.EvidenceReport{Authority: ro}); !strings.Contains(w, "ANSPDCP") {
		t.Errorf("warning does not name the authority: %q", w)
	}
}

func TestWarningKVKKWindow(t *testing.T) {
	tr := &dpa.Authority{Code: "TR", Authority: "KVKK"}
	if w := Warning(&evidence.EvidenceReport{Authority: tr}); !strings.Contains(w, "day 31") || !strings.Contains(w, "60 days") || !strings.Contains(w, "within 30 days of the day you learned") {
		t.Errorf("no KVKK window warning: %q", w)
	}
	trNeeds := &dpa.Authority{Code: "TR", Authority: "KVKK", NeedsAddress: true}
	if w := Warning(&evidence.EvidenceReport{Authority: trNeeds}); !strings.Contains(w, "postal address") || !strings.Contains(w, "day 31") {
		t.Errorf("both warnings expected: %q", w)
	}
}

// The OAIC generally cannot investigate before a complaint to the company, so
// the letter must cite the follow-up when one went out and claim no more.
func TestPrivacyAUComplaintCitesFollowUp(t *testing.T) {
	now := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)
	const first, passed = "asked the respondent to treat it as my complaint", "That date has also passed"
	for _, c := range []struct {
		name      string
		followUp  int // days before now, 0 for none
		want, not []string
	}{
		{"no follow-up", 0, []string{first}, []string{"I complained to the respondent", passed}},
		{"follow-up still running", 10, []string{"On 2026-06-10 I complained to the respondent", "by 2026-07-10"}, []string{first, passed}},
		{"follow-up unanswered", 31, []string{"On 2026-05-20 I complained to the respondent", "by 2026-06-19", passed}, []string{first}},
	} {
		due := now.AddDate(0, 0, -40)
		b := evidence.BrokerEvidence{BrokerID: "acme", BrokerName: "Acme", PastDeadline: true, DeadlineDate: &due,
			Requests: []evidence.RequestEvidence{{SentAt: now.AddDate(0, 0, -70), Recipient: "p@acme.example", Template: "privacyau", Status: "sent"}}}
		if c.followUp > 0 {
			b.Requests = append(b.Requests, evidence.RequestEvidence{SentAt: now.AddDate(0, 0, -c.followUp), Recipient: "p@acme.example", Template: "privacyau-followup", Status: "sent"})
		}
		r := &evidence.EvidenceReport{Authority: dpa.ForCountry("AU"), Brokers: []evidence.BrokerEvidence{b}}
		files, key, err := Generate(r, nil, "", now, false)
		if err != nil || key != "privacyau" {
			t.Fatalf("%s: %q %v", c.name, key, err)
		}
		for _, w := range c.want {
			if !strings.Contains(files[0].Text, w) {
				t.Errorf("%s: missing %q:\n%s", c.name, w, files[0].Text)
			}
		}
		for _, w := range c.not {
			if strings.Contains(files[0].Text, w) {
				t.Errorf("%s: has %q", c.name, w)
			}
		}
	}
}

func TestWarningAustraliaCompanyFirst(t *testing.T) {
	if w := Warning(&evidence.EvidenceReport{Authority: dpa.ForCountry("AU")}); !strings.Contains(w, "complain to the company first") || !strings.Contains(w, "30 days") {
		t.Errorf("no warning about complaining to the company first: %q", w)
	}
}

func TestAddressRequiringAuthorities(t *testing.T) {
	for _, code := range []string{"BG", "HR", "LV", "RO", "SI", "IS", "RU", "TR", "MY", "SA"} {
		if a := dpa.ForCountry(code); a == nil || !a.NeedsAddress {
			t.Errorf("%s: needs_address not set", code)
		}
	}
}

func TestStripEnglishGloss(t *testing.T) {
	for in, want := range map[string]string{
		"Datatilsynet (Norwegian Data Protection Authority)":                                  "Datatilsynet",
		"Österreichische Datenschutzbehörde (Austrian Data Protection Authority)":             "Österreichische Datenschutzbehörde",
		"Αρχή Προστασίας Δεδομένων Προσωπικού Χαρακτήρα (Hellenic Data Protection Authority)": "Αρχή Προστασίας Δεδομένων Προσωπικού Χαρακτήρα",
		"Datu valsts inspekcija (Data State Inspectorate)":                                    "Datu valsts inspekcija",
		"Office of the Data Protection Ombudsman (Tietosuojavaltuutetun toimisto)":            "Office of the Data Protection Ombudsman (Tietosuojavaltuutetun toimisto)",
		"Commission nationale de l'informatique et des libertés (CNIL)":                       "Commission nationale de l'informatique et des libertés (CNIL)",
		"Der Hessische Beauftragte": "Der Hessische Beauftragte",
		"":                          "",
	} {
		if got := stripEnglishGloss(in); got != want {
			t.Errorf("stripEnglishGloss(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMalayComplaintPrintsPhone(t *testing.T) {
	got, err := Render("pdpams", Data{FullName: "A", Email: "a@x.test", Phone: "+60 3 0000 0000"})
	if err != nil || !strings.Contains(got, "- Telefon: +60 3 0000 0000") {
		t.Errorf("Telefon line missing: %v", err)
	}
}

func TestWarningJapanPhoneOnly(t *testing.T) {
	r := &evidence.EvidenceReport{Authority: &dpa.Authority{Code: "JP", Authority: "PPC"}}
	if w := Warning(r); !strings.Contains(w, "telephone only") {
		t.Errorf("no phone-route warning for JP: %q", w)
	}
}

func TestJapanComplaintIsPhoneMemoNotLetter(t *testing.T) {
	d := Data{FullName: "A", Email: "a@x.test", ControllerName: "Co", Authority: "PPC", Deadline: "2026-01-01"}
	got, err := Render("appi", d)
	if err != nil || !strings.Contains(got, "メモ") || strings.Contains(got, "書面") {
		t.Errorf("appi output must be a memo, not a letter: %v", err)
	}
	r := &evidence.EvidenceReport{Authority: &dpa.Authority{Code: "FR", Region: "European Union / EEA"}}
	sent := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	past := sent.AddDate(0, 0, 40)
	r.Brokers = []evidence.BrokerEvidence{{BrokerID: "jp1", BrokerName: "Co", PastDeadline: true, DeadlineDate: &past,
		Requests: []evidence.RequestEvidence{{Template: "appi", Status: "sent", SentAt: sent}}}}
	files, _, err := Generate(r, nil, "", past, false)
	if err != nil || len(files) != 1 || !files[0].Phone || files[0].Name != "delistd-phone-memo-jp1-2026-02-10.txt" {
		t.Errorf("Japan file = %+v, %v", files, err)
	}
}
