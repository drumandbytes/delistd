// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package complaint renders a GDPR Article 77 complaint to a data protection
// authority about one controller that ignored an erasure request.
package complaint

import (
	"bytes"
	"embed"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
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

// Languages lists the languages a GDPR complaint can be rendered in.
func Languages() []string {
	entries, _ := templates.ReadDir("templates")
	var out []string
	for _, e := range entries {
		n := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "complaint."), ".tmpl")
		if l, _ := config.LookupLaw(n); l.Authority == "" {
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
			l, _ := config.LookupLaw(base)
			return base, l.Authority != ""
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

// englishGloss matches a trailing parenthetical that translates the authority
// name into English, such as " (Data Protection Authority)". Acronyms and
// parentheticals in the local language (Finland's "(Tietosuojavaltuutetun
// toimisto)") don't match, and a name that is itself English is left alone.
var englishGloss = regexp.MustCompile(`^(.*\S)\s+\(([^()]*\b(?:Data|Protection|Authority|Inspectorate|Commissioner|Ministry)\b[^()]*)\)$`)

var englishWord = regexp.MustCompile(`\b(?:Data|Protection|Authority|Inspectorate|Commissioner|Ministry)\b`)

// stripEnglishGloss drops an English gloss after a non-English authority name.
func stripEnglishGloss(name string) string {
	m := englishGloss.FindStringSubmatch(name)
	if m == nil || englishWord.MatchString(m[1]) {
		return name
	}
	return m[1]
}

type request struct{ Date, Recipient, MessageID string }
type reply struct{ Date, Subject, From string }

// Data is what the templates see.
type Data struct {
	Authority, Law                        string
	FullName, Email, Address, DateOfBirth string
	Phone                                 string
	ControllerName, ControllerEmail       string
	ControllerWebsite                     string
	Requests                              []request
	Replies                               []reply
	Deadline, Today                       string
	// Complained is when the Australian follow-up, the complaint to the
	// company that s 40(1A) of the Privacy Act asks for, went out; "" if never.
	Complained, ComplaintDeadline string
	ComplaintOverdue              bool
}

// auFollowUp is the letter that complains to the company before the OAIC.
const auFollowUp = "privacyau" + history.FollowUpSuffix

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
		Address: r.Subject.Address, DateOfBirth: r.Subject.DateOfBirth, Phone: r.Subject.Phone,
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
			if q.Template == auFollowUp {
				due := evidence.DeadlineFor(q.Template, q.SentAt)
				d.Complained, d.ComplaintDeadline, d.ComplaintOverdue = q.SentAt.Format(isoDay), due.Format(isoDay), now.After(due)
			}
		}
	}
	for _, p := range b.Responses {
		d.Replies = append(d.Replies, reply{p.ReceivedAt.Format(isoDay), p.Subject, p.From})
	}
	return d
}

// Warnings says what to know or fix before sending: the Japanese PPC takes
// complaints by phone only, some authorities require a postal address, and the
// KVKK takes a complaint within 30 days of the controller's answer and 60 days
// of the application, and the OAIC wants a complaint to the company first.
// Empty means nothing to say. The strings are English
// catalog keys (the authority name is the one free slot), so the web UI can
// translate each part.
func Warnings(r *evidence.EvidenceReport) []string {
	if r.Authority != nil && r.Authority.Code == "JP" {
		return []string{"The Japanese PPC takes complaints about businesses by telephone only (03-6457-9849, in Japanese, weekdays 9:30-17:30) and does not accept them by email, post or in person. The Japanese file is a set of notes to read out on that call, not a letter to send."}
	}
	if r.Authority == nil {
		return nil
	}
	var parts []string
	if r.Authority.NeedsAddress && !r.Subject.HasStreet {
		parts = append(parts, r.Authority.Authority+" does not take a complaint without your postal address, and your profile has none. Add it to the profile and generate the complaints again, or write it into the letters by hand before sending.")
	}
	if r.Authority.Code == "TR" {
		parts = append(parts, "The Personal Data Protection Board (KVKK article 14) takes a complaint within 30 days of the day you learned the controller's answer, and in any case no later than 60 days after your application. If the controller never answered, wait until its 30 days have run out and file between day 31 and day 60. A request sent more than 60 days ago can no longer be complained about; send a new request first.")
	}
	if r.Authority.Code == "AU" {
		parts = append(parts, "The Australian regulator (OAIC) generally requires you to complain to the company first and give it 30 days to respond. Delistd's Australian follow-up letter is that complaint; turn on follow-up letters in Settings to send it. File a complaint with the OAIC only once 30 days have passed since the follow-up without an answer.")
	}
	return parts
}

// Warning is Warnings joined by blank lines, in English.
func Warning(r *evidence.EvidenceReport) string { return strings.Join(Warnings(r), "\n\n") }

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
type File struct {
	Name, Text, Authority string
	// Phone marks notes to read out on a call (the Japanese PPC), not a letter to send.
	Phone bool
}

var ErrUnsupported = fmt.Errorf("complaints are drafted for GDPR / UK GDPR authorities and for the BR, MX, AR, ZA, JP, KR, TR, RU and CN local-law letters only; your profile country has none")

// Generate renders one complaint per broker in the report: those named in ids,
// or every broker past its deadline when ids is empty. lang "" means the
// authority's language. It returns the language actually used.
// With englishCopy, a complaint written in another language is followed by the
// English complaint; the BR, MX, AR and ZA local-law complaints are skipped.
func Generate(r *evidence.EvidenceReport, ids []string, lang string, now time.Time, englishCopy bool) ([]File, string, error) {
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
			l, _ := config.LookupLaw(law)
			key, d.Authority, d.Law = law, l.Authority, strings.ToUpper(law)
		} else {
			if !Supported(r.Authority) {
				return nil, "", ErrUnsupported
			}
			if key == "" {
				key = LangFor(r.Authority)
			}
		}
		local := d
		if key != "en" {
			local.Authority = stripEnglishGloss(d.Authority)
		}
		text, err := Render(key, local)
		if err != nil {
			return nil, "", err
		}
		used = key
		if l, _ := config.LookupLaw(key); englishCopy && l.Authority == "" && key != "en" && hasTemplate(key) {
			en, err := Render("en", d)
			if err != nil {
				return nil, "", err
			}
			text = strings.TrimRight(text, "\n") + "\n\n" + emailtmpl.EnglishSeparator + "\n\n" + en
		}
		f := File{Name: "delistd-complaint-" + b.BrokerID + "-" + now.Format(isoDay) + ".txt", Text: text, Authority: d.Authority}
		if key == "appi" {
			f.Name, f.Phone = "delistd-phone-memo-"+b.BrokerID+"-"+now.Format(isoDay)+".txt", true
		}
		files = append(files, f)
	}
	return files, used, nil
}
