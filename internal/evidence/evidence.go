// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package evidence builds the per-profile evidence report (every removal
// request and reply, deadlines, the supervisory authority) shared by
// `delistd export` and the web UI's export download.
package evidence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"iter"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

// ---- report model ----

type EvidenceReport struct {
	GeneratedAt time.Time        `json:"generated_at"`
	ProfileID   string           `json:"profile_id"`
	Subject     DataSubject      `json:"data_subject"`
	Brokers     []BrokerEvidence `json:"brokers"`
	Summary     EvidenceSummary  `json:"summary"`
	// Authority is the supervisory authority for the data subject's country,
	// when it could be resolved - the place to lodge an Art. 77 complaint.
	Authority *dpa.Authority `json:"supervisory_authority,omitempty"`
	// ListingChecks is the person's own log of "still listed?" checks (their
	// observations, not the brokers' claims). Callers fill it from the store.
	ListingChecks []history.ListingCheck `json:"listing_checks"`
}

type DataSubject struct {
	FullName          string   `json:"full_name"`
	Email             string   `json:"email"`
	DateOfBirth       string   `json:"date_of_birth,omitempty"`
	Phone             string   `json:"phone,omitempty"`
	Address           string   `json:"address,omitempty"`
	NameVariants      []string `json:"name_variants,omitempty"`
	AdditionalEmails  []string `json:"additional_emails,omitempty"`
	AdditionalPhones  []string `json:"additional_phones,omitempty"`
	PreviousAddresses []string `json:"previous_addresses,omitempty"`
	// HasStreet: the profile has a street address (Address always carries at
	// least the country, so it cannot tell).
	HasStreet bool `json:"-"`
}

type BrokerEvidence struct {
	BrokerID       string             `json:"broker_id"`
	BrokerName     string             `json:"broker_name"`
	BrokerEmail    string             `json:"broker_email,omitempty"`
	BrokerWebsite  string             `json:"broker_website,omitempty"`
	PipelineStatus string             `json:"pipeline_status,omitempty"`
	PipelineSetBy  string             `json:"pipeline_set_by,omitempty"`
	PastDeadline   bool               `json:"past_deadline"`
	DeadlineDate   *time.Time         `json:"deadline_date,omitempty"`
	Requests       []RequestEvidence  `json:"requests"`
	Responses      []ResponseEvidence `json:"responses"`
}

type RequestEvidence struct {
	SentAt          time.Time `json:"sent_at"`
	Recipient       string    `json:"recipient"`
	Template        string    `json:"template"`
	LegalBasis      string    `json:"legal_basis"`
	MessageID       string    `json:"message_id,omitempty"`
	Status          string    `json:"status"`
	Manual          bool      `json:"sent_manually"`
	Minimal         bool      `json:"minimal"`
	Error           string    `json:"error,omitempty"`
	RenderedSubject string    `json:"reconstructed_subject,omitempty"`
	RenderedBody    string    `json:"reconstructed_body,omitempty"`

	letter func() (*emailtmpl.Email, error) // rebuilds the email; nil when the broker is gone from the list
}

// WithLetters returns the broker with its emails rebuilt. Build leaves them out:
// they are most of a report's size, and only the export shows them.
func (b BrokerEvidence) WithLetters() BrokerEvidence {
	b.Requests = slices.Clone(b.Requests)
	for i := range b.Requests {
		q := &b.Requests[i]
		if q.letter == nil {
			continue
		}
		if email, err := q.letter(); err == nil {
			q.RenderedSubject, q.RenderedBody = email.Subject, email.Body
		}
	}
	return b
}

type ResponseEvidence struct {
	ReceivedAt  time.Time `json:"received_at"`
	Type        string    `json:"type"`
	From        string    `json:"from,omitempty"`
	Subject     string    `json:"subject,omitempty"`
	Confidence  float64   `json:"confidence"`
	Body        string    `json:"body,omitempty"`
	FormURL     string    `json:"form_url,omitempty"`
	ConfirmURL  string    `json:"confirm_url,omitempty"`
	NeedsReview bool      `json:"needs_review"`
}

type EvidenceSummary struct {
	TotalRequests    int      `json:"total_requests"`
	Sent             int      `json:"sent"`
	Failed           int      `json:"failed"`
	BrokersContacted int      `json:"brokers_contacted"`
	BrokersResponded int      `json:"brokers_responded"`
	PastDeadline     []string `json:"past_deadline_no_reply"`
}

// baseTemplate drops a language suffix ("gdpr.de" is the German gdpr letter)
// and the follow-up marker: a follow-up letter cites the law of its original.
func baseTemplate(name string) string {
	base, _, _ := strings.Cut(name, ".")
	return strings.TrimSuffix(base, history.FollowUpSuffix)
}

// legalBasisFor returns the citation and statutory deadline for a template name.
func legalBasisFor(templateName string) string {
	switch baseTemplate(templateName) {
	case "gdpr":
		return "GDPR Article 17 (Right to Erasure). The controller must respond within one month (Article 12(3))."
	case "ai-provider":
		return "GDPR Articles 15 (access), 17 (erasure) and 21 (objection to AI training). The controller must respond within one month (Article 12(3))."
	case "ccpa":
		return "CCPA / California Civil Code § 1798.105 (Right to Delete). The business must respond within 45 days (§ 1798.130)."
	case "cpa":
		return "Colorado Privacy Act (CPA), C.R.S. § 6-1-1306(1)(d) (Right to Delete). The controller must respond within 45 days, extendable once by 45 days with notice (§ 6-1-1306(2))."
	default:
		if l, ok := config.LookupLaw(baseTemplate(templateName)); ok {
			return l.Basis
		}
		return "Multiple privacy laws (GDPR, CCPA/CPRA, VCDPA, CPA). A response within 30 days was requested."
	}
}

// substantiveResponse reports whether a response type counts as the controller
// actually engaging with the request (vs. silence, a bounce, or noise).
func substantiveResponse(responseType string) bool {
	switch responseType {
	case "success", "rejected", "form_required", "confirmation_required", "no_data_held":
		return true
	default:
		return false
	}
}

// addMonthClamped is t plus one calendar month, stopping at the last day of
// that month (AddDate would roll 31 Jan over to 3 Mar).
func addMonthClamped(t time.Time) time.Time {
	d := t.AddDate(0, 1, 0)
	if d.Day() != t.Day() {
		return d.AddDate(0, 0, -d.Day())
	}
	return d
}

// DeadlineFor is the statutory response deadline for a request sent at sentAt
// with the named template; a follow-up letter has its original's.
func DeadlineFor(templateName string, sentAt time.Time) time.Time {
	return deadlineFor(templateName, sentAt)
}

// deadlineFor returns the statutory response deadline for a request.
func deadlineFor(templateName string, sentAt time.Time) time.Time {
	switch baseTemplate(templateName) {
	case "ccpa", "cpa":
		return sentAt.AddDate(0, 0, 45)
	case "gdpr", "ukgdpr", "ai-provider":
		return addMonthClamped(sentAt)
	case "pdpohk": // the data access request period, PDPO s. 19(1)
		return sentAt.AddDate(0, 0, 40)
	default:
		return sentAt.AddDate(0, 0, 30)
	}
}

// Build assembles the evidence report for one profile from its history.
func Build(
	profile config.Profile,
	requests []history.Record,
	responses []history.BrokerResponse,
	brokerDB *broker.BrokerDatabase,
	engine *emailtmpl.Engine,
	since time.Time,
	now time.Time,
) EvidenceReport {
	authority := dpa.ForCountry(profile.Country)
	if authority == nil || authority.Code == "US" {
		if isColoradoProfile(profile) || hasTemplate(requests, "cpa") {
			if co := dpa.ForCountry("US-CO"); co != nil {
				authority = co
			}
		}
	}
	report := EvidenceReport{
		GeneratedAt:   now,
		Authority:     authority,
		ListingChecks: []history.ListingCheck{},
		Subject: DataSubject{
			FullName:          profile.FullName(),
			Email:             profile.Email,
			DateOfBirth:       profile.DateOfBirth,
			Phone:             profile.Phone,
			Address:           joinAddress(profile),
			HasStreet:         strings.TrimSpace(profile.Address) != "",
			NameVariants:      profile.NameVariants,
			AdditionalEmails:  profile.AdditionalEmails,
			AdditionalPhones:  profile.AdditionalPhones,
			PreviousAddresses: profile.PreviousAddresses,
		},
	}

	responsesByBroker := map[string][]history.BrokerResponse{}
	for _, r := range responses {
		responsesByBroker[r.BrokerID] = append(responsesByBroker[r.BrokerID], r)
	}

	// Group requests by broker, preserving first-seen order.
	var order []string
	byBroker := map[string][]history.Record{}
	for _, req := range requests {
		if !since.IsZero() && req.SentAt.Before(since) {
			continue
		}
		if _, seen := byBroker[req.BrokerID]; !seen {
			order = append(order, req.BrokerID)
		}
		byBroker[req.BrokerID] = append(byBroker[req.BrokerID], req)
	}

	pastDeadlineSet := map[string]bool{}
	for _, brokerID := range order {
		reqs := byBroker[brokerID]
		// empty slices, not nil: JSON consumers get [] rather than null
		be := BrokerEvidence{BrokerID: brokerID, Requests: []RequestEvidence{}, Responses: []ResponseEvidence{}}
		b := brokerDB.FindByID(brokerID)
		if b != nil {
			be.BrokerName = b.Name
			be.BrokerEmail = b.For(profile.Country).Email
			// not contactable from here now: show where the request actually went
			if be.BrokerEmail == "" && b.Email != "" && len(reqs) > 0 {
				be.BrokerEmail = reqs[0].Email
			}
			be.BrokerWebsite = b.Website
		}
		if be.BrokerName == "" && len(reqs) > 0 {
			be.BrokerName = reqs[0].BrokerName
		}

		var latestPipeline history.PipelineStatus
		var latestActor string
		var sends []history.Record // follow-ups excluded: they never restart the deadline
		var lastOriginal time.Time // when the latest non-follow-up request went out
		for _, req := range reqs {
			re := RequestEvidence{
				SentAt:     req.SentAt,
				Recipient:  req.Email,
				Template:   req.Template,
				LegalBasis: legalBasisFor(req.Template),
				MessageID:  req.MessageID,
				Status:     string(req.Status),
				Manual:     req.SentMethod == "manual",
				Minimal:    req.Minimal,
				Error:      req.Error,
			}
			if b != nil {
				at, original := req.SentAt, lastOriginal
				if at.IsZero() {
					at = now
				}
				re.letter = func() (*emailtmpl.Email, error) {
					// A plain "gdpr" record predates localized letters: it was sent in English.
					eb := *b
					eb.Language = ""
					if history.IsFollowUp(req.Template) {
						return engine.RenderFollowUpAt(req.Template, profile, eb, original, at, req.Minimal)
					}
					return engine.RenderAt(req.Template, profile, eb, at, req.Minimal)
				}
			}
			be.Requests = append(be.Requests, re)
			if req.PipelineStatus != "" {
				latestPipeline, latestActor = req.PipelineStatus, req.PipelineActor
			}
			if req.Status == history.StatusSent && !req.SentAt.IsZero() && !history.IsFollowUp(req.Template) {
				sends = append(sends, req)
			}
			if req.Status == history.StatusSent && !history.IsFollowUp(req.Template) && !req.SentAt.IsZero() {
				lastOriginal = req.SentAt
			}
		}
		be.PipelineStatus = string(latestPipeline)
		be.PipelineSetBy = latestActor

		resp := responsesByBroker[brokerID]
		slices.SortStableFunc(resp, func(a, b history.BrokerResponse) int { return a.ReceivedAt.Compare(b.ReceivedAt) })
		var lastAnswer time.Time // newest substantive reply
		for _, r := range resp {
			be.Responses = append(be.Responses, ResponseEvidence{
				ReceivedAt:  r.ReceivedAt,
				Type:        r.ResponseType,
				From:        r.EmailFrom,
				Subject:     r.EmailSubject,
				Confidence:  r.Confidence,
				Body:        r.EmailBody,
				FormURL:     r.FormURL,
				ConfirmURL:  r.ConfirmURL,
				NeedsReview: r.NeedsReview,
			})
			if substantiveResponse(r.ResponseType) && (r.ResponseType != "no_data_held" || (!r.NeedsReview && r.Confidence >= 0.7)) && r.ReceivedAt.After(lastAnswer) {
				lastAnswer = r.ReceivedAt
			}
		}

		if len(sends) > 0 {
			// The clock runs from the first send after the last substantive reply
			// (the first send overall if none): an automatic resend after the
			// cooldown repeats the request, it does not grant a fresh deadline.
			slices.SortStableFunc(sends, func(a, b history.Record) int { return a.SentAt.Compare(b.SentAt) })
			anchor, answered := sends[0], false
			if !lastAnswer.IsZero() {
				answered = true
				for _, sd := range sends {
					if sd.SentAt.After(lastAnswer) {
						anchor, answered = sd, false
						break
					}
				}
			}
			deadline := deadlineFor(anchor.Template, anchor.SentAt)
			be.DeadlineDate = &deadline
			if !answered && now.After(deadline) {
				be.PastDeadline = true
				if !pastDeadlineSet[be.BrokerName] {
					pastDeadlineSet[be.BrokerName] = true
					report.Summary.PastDeadline = append(report.Summary.PastDeadline, be.BrokerName)
				}
			}
		}

		report.Brokers = append(report.Brokers, be)
	}

	for _, req := range requests {
		if !since.IsZero() && req.SentAt.Before(since) {
			continue
		}
		report.Summary.TotalRequests++
		switch req.Status {
		case history.StatusSent:
			report.Summary.Sent++
		case history.StatusFailed:
			report.Summary.Failed++
		}
	}
	report.Summary.BrokersContacted = len(report.Brokers)
	for _, be := range report.Brokers {
		if len(be.Responses) > 0 {
			report.Summary.BrokersResponded++
		}
	}
	return report
}

func isColoradoProfile(p config.Profile) bool {
	state := strings.TrimSpace(p.State)
	return strings.EqualFold(state, "CO") || strings.EqualFold(state, "Colorado")
}

func hasTemplate(requests []history.Record, name string) bool {
	for _, r := range requests {
		if r.Template == name {
			return true
		}
	}
	return false
}

func joinAddress(p config.Profile) string {
	parts := []string{}
	for _, s := range []string{p.Address, p.City, p.State, p.ZipCode, country.Display(p.Country)} {
		if strings.TrimSpace(s) != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ", ")
}

var htmlReport = template.Must(template.New("evidence").Funcs(template.FuncMap{
	"date":     func(t time.Time) string { return t.Format("2 January 2006") },
	"datetime": func(t time.Time) string { return t.Format("2 January 2006, 15:04 MST") },
	"pct":      func(f float64) string { return fmt.Sprintf("%.0f%%", f*100) },
	"nonzero":  func(t time.Time) bool { return !t.IsZero() },
}).Parse(evidenceHTMLTemplate))

// WriteHTML writes the printable report. Each broker's emails are rebuilt as
// it is written, so years of history never sit in memory as text.
func WriteHTML(w io.Writer, report EvidenceReport) error {
	return htmlReport.Execute(w, struct {
		EvidenceReport
		Brokers iter.Seq[BrokerEvidence]
	}{report, func(yield func(BrokerEvidence) bool) {
		for _, b := range report.Brokers {
			if !yield(b.WithLetters()) {
				return
			}
		}
	}})
}

// WriteJSON writes the report as indented JSON, one broker at a time.
func WriteJSON(w io.Writer, report EvidenceReport) error {
	brokers := report.Brokers
	report.Brokers = nil
	frame, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if len(brokers) == 0 {
		_, err = w.Write(frame)
		return err
	}
	// a quote inside a value is escaped, so only the real key matches
	head, tail, ok := bytes.Cut(frame, []byte("\n  \"brokers\": null"))
	if !ok {
		return errors.New("evidence report has no brokers field")
	}
	if _, err := fmt.Fprintf(w, "%s\n  \"brokers\": [", head); err != nil {
		return err
	}
	for i, b := range brokers {
		sep := ",\n    "
		if i == 0 {
			sep = "\n    "
		}
		data, err := json.MarshalIndent(b.WithLetters(), "    ", "  ")
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s%s", sep, data); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "\n  ]%s", tail)
	return err
}

const evidenceHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Data removal evidence report - {{.Subject.FullName}}</title>
<style>
  body { font: 15px/1.55 -apple-system, "Segoe UI", Roboto, sans-serif; color: #1a1a1a; max-width: 820px; margin: 2rem auto; padding: 0 1rem; }
  h1 { font-size: 1.5rem; margin-bottom: .25rem; }
  h2 { font-size: 1.15rem; margin-top: 2.5rem; border-bottom: 2px solid #ddd; padding-bottom: .3rem; }
  h3 { font-size: 1rem; margin: 1.5rem 0 .4rem; }
  .muted { color: #666; }
  .meta { color: #666; font-size: .9rem; margin-bottom: 2rem; }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: .2rem 1rem; margin: .5rem 0; }
  dt { font-weight: 600; }
  .broker { border: 1px solid #e0e0e0; border-radius: 6px; padding: 1rem 1.25rem; margin: 1rem 0; }
  .broker.past-deadline { border-color: #c0392b; background: #fdf3f2; }
  .flag { display: inline-block; background: #c0392b; color: #fff; font-size: .75rem; padding: .1rem .5rem; border-radius: 3px; vertical-align: middle; }
  .event { border-left: 3px solid #ccc; padding: .3rem 0 .3rem .8rem; margin: .5rem 0; }
  .event.sent { border-color: #2980b9; }
  .event.failed { border-color: #c0392b; }
  .event.response { border-color: #27ae60; }
  pre { white-space: pre-wrap; background: #f7f7f7; border: 1px solid #eee; padding: .75rem; border-radius: 4px; font-size: .85rem; overflow-x: auto; }
  details { margin: .4rem 0; }
  summary { cursor: pointer; color: #2980b9; }
  table.summary { border-collapse: collapse; margin: 1rem 0; }
  table.summary td { padding: .2rem 1rem .2rem 0; }
  .disclaimer { font-size: .85rem; color: #666; font-style: italic; }
  @media print { .broker { break-inside: avoid; } }
</style>
</head>
<body>
<h1>Data removal request - evidence report</h1>
<p class="meta">Generated {{datetime .GeneratedAt}}{{if .ProfileID}} &middot; profile <code>{{.ProfileID}}</code>{{end}}</p>

<h2>Data subject</h2>
<dl>
  <dt>Name</dt><dd>{{.Subject.FullName}}{{range .Subject.NameVariants}} &middot; also {{.}}{{end}}</dd>
  <dt>Email</dt><dd>{{.Subject.Email}}{{range .Subject.AdditionalEmails}} &middot; {{.}}{{end}}</dd>
  {{if .Subject.Address}}<dt>Address</dt><dd>{{.Subject.Address}}</dd>{{end}}
  {{range .Subject.PreviousAddresses}}<dt>Former address</dt><dd>{{.}}</dd>{{end}}
  {{if .Subject.DateOfBirth}}<dt>Date of birth</dt><dd>{{.Subject.DateOfBirth}}</dd>{{end}}
  {{if .Subject.Phone}}<dt>Phone</dt><dd>{{.Subject.Phone}}{{range .Subject.AdditionalPhones}} &middot; {{.}}{{end}}</dd>{{end}}
</dl>

<h2>Summary</h2>
<table class="summary">
  <tr><td>Requests sent</td><td><strong>{{.Summary.Sent}}</strong> (of {{.Summary.TotalRequests}}; {{.Summary.Failed}} failed to send)</td></tr>
  <tr><td>Brokers contacted</td><td><strong>{{.Summary.BrokersContacted}}</strong></td></tr>
  <tr><td>Brokers that replied</td><td><strong>{{.Summary.BrokersResponded}}</strong></td></tr>
  <tr><td>Past deadline, no substantive reply</td><td><strong>{{len .Summary.PastDeadline}}</strong></td></tr>
</table>
<p class="disclaimer">The response deadline runs from the first send to each broker after its last substantive reply (a later automatic resend does not restart it): one month for GDPR requests (Article 12(3)), 45 days for CCPA and Colorado requests, 30 days for the rest. A broker is past its deadline when no substantive reply arrived by then. A substantive reply is an answer, a refusal, a request for a form or confirmation, or a clear "no data held"; bounces and unclassified mail do not count. This is not legal advice.</p>
{{if .Summary.PastDeadline}}
<p>The following controllers have not substantively responded within the statutory
period and are candidates for a complaint to a supervisory authority
{{if .Authority}}(for {{.Authority.Country}}: <strong>{{.Authority.Authority}}</strong>{{if .Authority.Acronym}} ({{.Authority.Acronym}}){{end}}{{with .Authority.Law}}, under {{.}}{{end}} &ndash; <a href="{{.Authority.Website}}">{{.Authority.Website}}</a>){{end}}:</p>
<ul>{{range .Summary.PastDeadline}}<li>{{.}}</li>{{end}}</ul>
{{if and .Authority .Authority.Notes}}<p class="disclaimer">{{.Authority.Notes}}</p>{{end}}
{{end}}

<h2>Per broker</h2>
{{range .Brokers}}
<div class="broker{{if .PastDeadline}} past-deadline{{end}}">
  <h3>{{.BrokerName}} {{if .PastDeadline}}<span class="flag">PAST DEADLINE</span>{{end}}</h3>
  <dl>
    {{if .BrokerEmail}}<dt>Contact</dt><dd>{{.BrokerEmail}}</dd>{{end}}
    {{if .BrokerWebsite}}<dt>Website</dt><dd>{{.BrokerWebsite}}</dd>{{end}}
    {{if .PipelineStatus}}<dt>Current stage</dt><dd>{{.PipelineStatus}}</dd>{{end}}
    {{if and .DeadlineDate (nonzero .DeadlineDate)}}<dt>Response deadline</dt><dd>{{date .DeadlineDate}}</dd>{{end}}
  </dl>

  {{range .Requests}}
  <div class="event {{.Status}}">
    <strong>Request sent{{if .Manual}} by hand{{end}}</strong> {{if nonzero .SentAt}}on {{datetime .SentAt}}{{end}} to {{.Recipient}}
    ({{.Status}}{{if .Manual}}, recorded manually{{end}}{{if .Error}}: {{.Error}}{{end}})<br>
    <span class="muted">Legal basis:</span> {{.LegalBasis}}<br>
    {{if .MessageID}}<span class="muted">Message-ID:</span> <code>{{.MessageID}}</code><br>{{end}}
    {{if .RenderedBody}}
    <details>
      <summary>Reconstructed email</summary>
      <p class="disclaimer">Reconstructed from the "{{.Template}}" template on record with the
      current profile details. The exact message transmitted at the time is not archived.</p>
      <p><strong>Subject:</strong> {{.RenderedSubject}}</p>
      <pre>{{.RenderedBody}}</pre>
    </details>
    {{end}}
  </div>
  {{end}}

  {{if .Responses}}
    {{range .Responses}}
    <div class="event response">
      <strong>Reply received</strong> {{if nonzero .ReceivedAt}}on {{datetime .ReceivedAt}}{{end}} -
      classified <strong>{{.Type}}</strong>{{if .NeedsReview}} <span class="muted">(low confidence {{pct .Confidence}}, manual review advised)</span>{{end}}<br>
      {{if .From}}<span class="muted">From:</span> {{.From}}<br>{{end}}
      {{if .Subject}}<span class="muted">Subject:</span> {{.Subject}}<br>{{end}}
      {{if .FormURL}}<span class="muted">Opt-out form:</span> {{.FormURL}}<br>{{end}}
      {{if .ConfirmURL}}<span class="muted">Confirmation link:</span> {{.ConfirmURL}}<br>{{end}}
      {{if .Body}}<details><summary>Reply text</summary><pre>{{.Body}}</pre></details>{{end}}
    </div>
    {{end}}
  {{else}}
    <div class="event"><em>No reply recorded.</em></div>
  {{end}}
</div>
{{end}}

<h2>Notes</h2>
<p class="disclaimer">This report is generated from Delistd's local history database
(<code>~/.delistd/history.db</code>). "Reply received" entries are Delistd's automatic
classification of inbound email and may not capture every message. Reconstructed
emails are regenerated from the request template, not retrieved from a sent-mail
archive. You are responsible for what you submit to any authority, and this report
is not legal advice.</p>
</body>
</html>
`
