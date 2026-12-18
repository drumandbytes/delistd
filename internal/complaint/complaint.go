// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package complaint renders a GDPR Article 77 complaint to a data protection
// authority about one controller that ignored an erasure request.
package complaint

import (
	"bytes"
	"embed"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/evidence"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

//go:embed templates/*.tmpl
var templates embed.FS

// authorityLang maps an authority's ISO code to the language it is most
// likely to read. BE and CH are multilingual, so they fall back to English.
var authorityLang = map[string]string{
	"AT": "de", "BG": "bg", "HR": "hr", "CY": "el", "GR": "el", "CZ": "cs",
	"DK": "da", "EE": "et", "FI": "fi", "FR": "fr", "LU": "fr", "DE": "de",
	"LI": "de", "HU": "hu", "IS": "is", "IE": "en", "MT": "en", "GB": "en",
	"IT": "it", "LV": "lv", "LT": "lt", "NL": "nl", "NO": "no", "PL": "pl",
	"PT": "pt", "RO": "ro", "SK": "sk", "SI": "sl", "ES": "es", "SE": "sv",
}

// localAuthority names the authority for each local-law request template (see
// config.LocalLawTemplate). Their complaint letters are complaint.<template>.tmpl
// and are chosen by the template the request was sent with, not by language.
var localAuthority = map[string]string{
	"lgpd":    "Autoridade Nacional de Proteção de Dados (ANPD)",
	"lfpdppp": "Secretaría Anticorrupción y Buen Gobierno (SABG)",
	"lpdp":    "Agencia de Acceso a la Información Pública (AAIP)",
	"popia":   "Information Regulator (South Africa)",
}

// Languages lists the languages a GDPR complaint can be rendered in.
func Languages() []string {
	entries, _ := templates.ReadDir("templates")
	var out []string
	for _, e := range entries {
		n := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "complaint."), ".tmpl")
		if _, local := localAuthority[n]; !local {
			out = append(out, n)
		}
	}
	return out
}

// localLaw returns the local-law template the broker's latest sent request used.
func localLaw(b evidence.BrokerEvidence) (string, bool) {
	for i := len(b.Requests) - 1; i >= 0; i-- {
		if q := b.Requests[i]; q.Status == "sent" || q.Manual {
			base, _, _ := strings.Cut(q.Template, ".")
			base = strings.TrimSuffix(base, history.FollowUpSuffix)
			_, ok := localAuthority[base]
			return base, ok
		}
	}
	return "", false
}

// Supported reports whether the authority enforces the GDPR or UK GDPR, the
// only laws these letters cite.
func Supported(a *dpa.Authority) bool {
	return a != nil && (a.Region == "European Union / EEA" || a.Code == "GB")
}

// LangFor picks the complaint language for an authority; English if unknown.
func LangFor(a *dpa.Authority) string {
	if a == nil {
		return "en"
	}
	if l, ok := authorityLang[strings.ToUpper(a.Code)]; ok {
		return l
	}
	return "en"
}

type request struct{ Date, Recipient, MessageID string }
type reply struct{ Date, Subject, From string }

// Data is what the templates see.
type Data struct {
	Authority, Law                        string
	FullName, Email, Address, DateOfBirth string
	ControllerName, ControllerEmail       string
	ControllerWebsite                     string
	Requests                              []request
	Replies                               []reply
	Deadline, Today                       string
}

const isoDay = "2006-01-02"

// NewData assembles the template data for one broker from an evidence report.
func NewData(r *evidence.EvidenceReport, b evidence.BrokerEvidence, now time.Time) Data {
	law := "GDPR"
	if r.Authority != nil && r.Authority.Code == "GB" {
		law = "UK GDPR"
	}
	d := Data{
		Law: law, Today: now.Format(isoDay),
		FullName: r.Subject.FullName, Email: r.Subject.Email,
		Address: r.Subject.Address, DateOfBirth: r.Subject.DateOfBirth,
		ControllerName: b.BrokerName, ControllerEmail: b.BrokerEmail,
		ControllerWebsite: b.BrokerWebsite,
	}
	if r.Authority != nil {
		d.Authority = r.Authority.Authority
	}
	if b.DeadlineDate != nil {
		d.Deadline = b.DeadlineDate.Format(isoDay)
	}
	for _, q := range b.Requests {
		if q.Status == "sent" || q.Manual {
			d.Requests = append(d.Requests, request{q.SentAt.Format(isoDay), q.Recipient, q.MessageID})
		}
	}
	for _, p := range b.Responses {
		d.Replies = append(d.Replies, reply{p.ReceivedAt.Format(isoDay), p.Subject, p.From})
	}
	return d
}

// Render fills the complaint template for lang, falling back to English.
func Render(lang string, d Data) (string, error) {
	name := "templates/complaint." + lang + ".tmpl"
	raw, err := templates.ReadFile(name)
	if err != nil {
		if raw, err = templates.ReadFile("templates/complaint.en.tmpl"); err != nil {
			return "", err
		}
	}
	t, err := template.New("complaint").Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return "", fmt.Errorf("parse %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, d); err != nil {
		return "", fmt.Errorf("render %s: %w", name, err)
	}
	return buf.String(), nil
}

func hasTemplate(lang string) bool {
	_, err := templates.ReadFile("templates/complaint." + lang + ".tmpl")
	return err == nil
}

// File is one rendered complaint, addressed to Authority.
type File struct{ Name, Text, Authority string }

var ErrUnsupported = fmt.Errorf("complaints are drafted for GDPR / UK GDPR authorities and for the BR, MX, AR and ZA local-law letters only; your profile country has none")

// Generate renders one complaint per broker in the report: those named in ids,
// or every broker past its deadline when ids is empty. lang "" means the
// authority's language. It returns the language actually used.
func Generate(r *evidence.EvidenceReport, ids []string, lang string, now time.Time) ([]File, string, error) {
	return GenerateWith(r, ids, lang, now, false)
}

// GenerateWith is Generate that, with englishCopy, appends the English
// complaint after a complaint written in another language (options.english_copy
// "complaint"). The local-law complaints (BR, MX, AR, ZA) have no English
// counterpart and are left alone.
func GenerateWith(r *evidence.EvidenceReport, ids []string, lang string, now time.Time, englishCopy bool) ([]File, string, error) {
	var files []File
	used := ""
	for _, b := range r.Brokers {
		if len(ids) == 0 && !b.PastDeadline || len(ids) > 0 && !slices.Contains(ids, b.BrokerID) {
			continue
		}
		d := NewData(r, b, now)
		if d.Deadline == "" {
			return nil, "", fmt.Errorf("%s: no sent request on record, nothing to complain about yet", b.BrokerID)
		}
		key := lang
		if law, ok := localLaw(b); ok {
			key, d.Authority, d.Law = law, localAuthority[law], strings.ToUpper(law)
		} else {
			if !Supported(r.Authority) {
				return nil, "", ErrUnsupported
			}
			if key == "" {
				key = LangFor(r.Authority)
			}
		}
		text, err := Render(key, d)
		if err != nil {
			return nil, "", err
		}
		used = key
		if _, local := localAuthority[key]; englishCopy && !local && key != "en" && hasTemplate(key) {
			en, err := Render("en", d)
			if err != nil {
				return nil, "", err
			}
			text = strings.TrimRight(text, "\n") + "\n\n" + emailtmpl.EnglishSeparator + "\n\n" + en
		}
		files = append(files, File{"delistd-complaint-" + b.BrokerID + "-" + now.Format(isoDay) + ".txt", text, d.Authority})
	}
	return files, used, nil
}
