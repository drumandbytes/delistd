// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package evidence

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

func testProfile() config.Profile {
	return config.Profile{
		FirstName:    "Jane",
		LastName:     "Doe",
		Email:        "jane@example.com",
		Address:      "1 Main St",
		City:         "Riga",
		Country:      "Latvia",
		DateOfBirth:  "1990-01-01",
		NameVariants: []string{"J. Doe"},
	}
}

func testBrokerDB() *broker.BrokerDatabase {
	return &broker.BrokerDatabase{Brokers: []broker.Broker{
		{ID: "acme", Name: "Acme Data", Email: "privacy@acme.example", Website: "https://acme.example", Region: "us", Category: "people-search"},
		{ID: "globex", Name: "Globex", Email: "dpo@globex.example", Region: "eu", Category: "marketing"},
	}}
}

func testEngine(t *testing.T) *emailtmpl.Engine {
	t.Helper()
	engine, err := emailtmpl.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	return engine
}

func findBroker(t *testing.T, rep EvidenceReport, id string) *BrokerEvidence {
	t.Helper()
	for i := range rep.Brokers {
		if rep.Brokers[i].BrokerID == id {
			b := rep.Brokers[i].WithLetters()
			return &b
		}
	}
	t.Fatalf("no evidence for broker %q", id)
	return nil
}

func TestBuildEvidenceReport(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	requests := []history.Record{
		{ // sent 3 months ago, never answered -> past deadline
			BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example",
			Template: "gdpr", Status: history.StatusSent,
			SentAt: now.AddDate(0, -3, 0), MessageID: "<abc@mail>",
			PipelineStatus: history.PipelineAwaitingResponse,
		},
		{ // sent 3 days ago, answered -> not past deadline
			BrokerID: "globex", BrokerName: "Globex", Email: "dpo@globex.example",
			Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, 0, -3),
		},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "globex", BrokerName: "Globex", ResponseType: "success",
			EmailFrom: "dpo@globex.example", EmailSubject: "Done", ReceivedAt: now.AddDate(0, 0, -1)},
	}

	rep := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)

	if rep.Subject.FullName != "Jane Doe" {
		t.Errorf("subject name = %q", rep.Subject.FullName)
	}
	if rep.Subject.Address != "1 Main St, Riga, Latvia" {
		t.Errorf("subject address = %q", rep.Subject.Address)
	}
	if rep.Authority == nil || rep.Authority.Code != "LV" {
		t.Errorf("authority = %+v, want Latvia's", rep.Authority)
	}
	if rep.Summary.Sent != 2 || rep.Summary.BrokersContacted != 2 || rep.Summary.BrokersResponded != 1 {
		t.Errorf("summary = %+v", rep.Summary)
	}
	if len(rep.Summary.PastDeadline) != 1 || rep.Summary.PastDeadline[0] != "Acme Data" {
		t.Errorf("past deadline = %v, want [Acme Data]", rep.Summary.PastDeadline)
	}

	acme, globex := findBroker(t, rep, "acme"), findBroker(t, rep, "globex")
	if !acme.PastDeadline {
		t.Error("acme should be past deadline")
	}
	if acme.PipelineStatus != string(history.PipelineAwaitingResponse) {
		t.Errorf("acme pipeline = %q", acme.PipelineStatus)
	}
	if acme.BrokerWebsite != "https://acme.example" {
		t.Errorf("acme website = %q", acme.BrokerWebsite)
	}
	if globex.PastDeadline {
		t.Error("globex should not be past deadline (it responded)")
	}
	if len(acme.Requests) != 1 || acme.Requests[0].MessageID != "<abc@mail>" {
		t.Errorf("acme request = %+v", acme.Requests)
	}
	if !strings.Contains(acme.Requests[0].LegalBasis, "Article 17") {
		t.Errorf("legal basis = %q", acme.Requests[0].LegalBasis)
	}
	if !strings.Contains(acme.Requests[0].RenderedBody, "erasure") {
		t.Errorf("reconstructed body missing expected text: %q", acme.Requests[0].RenderedBody)
	}
	if acme.Requests[0].RenderedSubject == "" {
		t.Error("reconstructed subject empty")
	}
}

func TestBuildEvidenceReportSinceFilter(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, -6, 0)},
		{BrokerID: "globex", Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, 0, -2)},
	}
	rep := Build(testProfile(), requests, nil, testBrokerDB(), testEngine(t), now.AddDate(0, -1, 0), now)
	if rep.Summary.TotalRequests != 1 || rep.Summary.BrokersContacted != 1 {
		t.Errorf("since filter not applied: %+v", rep.Summary)
	}
	if rep.Brokers[0].BrokerID != "globex" {
		t.Errorf("wrong broker survived filter: %s", rep.Brokers[0].BrokerID)
	}
}

func TestBuildUnknownBrokerFallsBackToRecordName(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "gone", BrokerName: "Gone Ltd", Email: "x@gone.example", Template: "gdpr",
			Status: history.StatusSent, SentAt: now.AddDate(0, 0, -1), SentMethod: "manual"},
	}
	rep := Build(testProfile(), requests, nil, testBrokerDB(), testEngine(t), time.Time{}, now)
	gone := findBroker(t, rep, "gone")
	if gone.BrokerName != "Gone Ltd" {
		t.Errorf("name = %q, want the history record's name", gone.BrokerName)
	}
	if gone.BrokerEmail != "" || gone.Requests[0].RenderedBody != "" {
		t.Error("a broker missing from the list has no contact or reconstructed email")
	}
	if !gone.Requests[0].Manual {
		t.Error("manual send not flagged")
	}
}

// The deadline runs from the earliest successful send, and failed sends
// count in the summary but never start the clock.
func TestBuildDeadlineAndCounts(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	first := now.AddDate(0, 0, -50)
	requests := []history.Record{
		{BrokerID: "acme", Template: "ccpa", Status: history.StatusFailed, SentAt: now.AddDate(0, 0, -60), Error: "smtp 550"},
		{BrokerID: "acme", Template: "ccpa", Status: history.StatusSent, SentAt: now.AddDate(0, 0, -10),
			PipelineStatus: history.PipelineEmailSent},
		{BrokerID: "acme", Template: "ccpa", Status: history.StatusSent, SentAt: first},
		{BrokerID: "globex", Template: "generic", Status: history.StatusFailed, SentAt: now.AddDate(0, 0, -5)},
	}
	rep := Build(testProfile(), requests, nil, testBrokerDB(), testEngine(t), time.Time{}, now)

	if rep.Summary.TotalRequests != 4 || rep.Summary.Sent != 2 || rep.Summary.Failed != 2 {
		t.Errorf("summary = %+v", rep.Summary)
	}
	acme := findBroker(t, rep, "acme")
	if want := first.AddDate(0, 0, 45); acme.DeadlineDate == nil || !acme.DeadlineDate.Equal(want) {
		t.Errorf("acme deadline = %v, want %v (45 days from the first send)", acme.DeadlineDate, want)
	}
	if !acme.PastDeadline {
		t.Error("a silent broker re-sent 10 days ago is still past the deadline that ran from the first send")
	}
	if acme.Requests[0].Error != "smtp 550" {
		t.Errorf("failed request error = %q", acme.Requests[0].Error)
	}
	if globex := findBroker(t, rep, "globex"); globex.DeadlineDate != nil || globex.PastDeadline {
		t.Error("a broker never successfully emailed has no deadline")
	}
}

// Bounces and noise don't stop the clock; only a substantive reply does.
// A reply to an older request doesn't answer the ones in the report's window.
func TestBuildEarlierReplyDoesNotClearDeadline(t *testing.T) {
	now := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	since := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "acme", ResponseType: "success", Confidence: 0.9, ReceivedAt: time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)},
	}
	rep := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), since, now)
	if acme := findBroker(t, rep, "acme"); !acme.PastDeadline {
		t.Error("a January reply cleared the deadline for a June request")
	}
}

func TestBuildNonSubstantiveReplyStaysPastDeadline(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, -2, 0)},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, -2, 1)},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "acme", ResponseType: "unknown", ReceivedAt: now.AddDate(0, 0, -1)},
		{BrokerID: "acme", ResponseType: "bounced", ReceivedAt: now.AddDate(0, -1, 0)},
	}
	rep := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
	acme := findBroker(t, rep, "acme")
	if !acme.PastDeadline {
		t.Error("non-substantive replies must not clear the past-deadline flag")
	}
	if len(rep.Summary.PastDeadline) != 1 {
		t.Errorf("past deadline listed %d times, want once", len(rep.Summary.PastDeadline))
	}
	if acme.Responses[0].Type != "bounced" || acme.Responses[1].Type != "unknown" {
		t.Errorf("responses not sorted oldest first: %+v", acme.Responses)
	}
	if rep.Summary.BrokersResponded != 1 {
		t.Errorf("brokers responded = %d", rep.Summary.BrokersResponded)
	}
}

func TestLegalBasisAndDeadline(t *testing.T) {
	sent := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		tmpl, basis string
		deadline    time.Time
	}{
		{"gdpr", "Article 17", time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC)},
		{"ukgdpr", "12A", time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC)},
		{"ccpa", "1798.105", sent.AddDate(0, 0, 45)},
		{"cpa", "C.R.S. § 6-1-1306", sent.AddDate(0, 0, 45)},
		{"generic", "30 days", sent.AddDate(0, 0, 30)},
	}
	for _, c := range cases {
		if got := legalBasisFor(c.tmpl); !strings.Contains(got, c.basis) {
			t.Errorf("legalBasisFor(%q) = %q, want it to mention %q", c.tmpl, got, c.basis)
		}
		if got := deadlineFor(c.tmpl, sent); !got.Equal(c.deadline) {
			t.Errorf("deadlineFor(%q) = %v, want %v", c.tmpl, got, c.deadline)
		}
	}
}

func TestJoinAddressSkipsBlankParts(t *testing.T) {
	p := config.Profile{Address: "1 Main St", City: "  ", ZipCode: "LV-1010", Country: "Latvia"}
	if got := joinAddress(p); got != "1 Main St, LV-1010, Latvia" {
		t.Errorf("joinAddress = %q", got)
	}
	if got := joinAddress(config.Profile{}); got != "" {
		t.Errorf("empty profile address = %q", got)
	}
}

func TestNoDataEvidenceRequiresConfidentReply(t *testing.T) {
	now := time.Now()
	requests := []history.Record{{BrokerID: "acme", BrokerName: "Acme", Status: history.StatusSent, Template: "gdpr", SentAt: now.AddDate(0, -2, 0)}}
	for _, review := range []bool{false, true} {
		responses := []history.BrokerResponse{{BrokerID: "acme", ResponseType: "no_data_held", Confidence: 0.85, NeedsReview: review, ReceivedAt: now}}
		report := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
		if got := findBroker(t, report, "acme"); got.PastDeadline != review || got.Responses[0].Type != "no_data_held" {
			t.Fatalf("review=%v evidence=%+v", review, got)
		}
	}
}

func html(t *testing.T, rep EvidenceReport) string {
	t.Helper()
	var buf strings.Builder
	if err := WriteHTML(&buf, rep); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	return buf.String()
}

func TestWriteHTML(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	p := testProfile()
	p.Phone = "+371 2000 0000"
	p.AdditionalPhones = []string{"+371 2000 0001"}
	p.AdditionalEmails = []string{"jane.alt@example.com"}
	p.PreviousAddresses = []string{"2 Old Rd, Jurmala"}
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example", Template: "gdpr",
			Status: history.StatusSent, SentAt: now.AddDate(0, -3, 0), MessageID: "<abc@mail>", SentMethod: "manual",
			PipelineStatus: history.PipelineAwaitingResponse},
		{BrokerID: "globex", BrokerName: "Globex", Email: "dpo@globex.example", Template: "gdpr",
			Status: history.StatusSent, SentAt: now.AddDate(0, 0, -3)},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "globex", ResponseType: "form_required", EmailFrom: "dpo@globex.example", EmailSubject: "Use our form",
			EmailBody: "<script>alert(1)</script>", FormURL: "https://globex.example/optout",
			ConfirmURL: "https://globex.example/confirm", Confidence: 0.42, NeedsReview: true, ReceivedAt: now.AddDate(0, 0, -1)},
	}
	rep := Build(p, requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
	rep.ProfileID = "jane"

	out := html(t, rep)
	for _, want := range []string{
		"Jane Doe", "also J. Doe", "jane.alt@example.com", "2 Old Rd, Jurmala", "1990-01-01",
		"2000 0001", "profile <code>jane</code>",
		"PAST DEADLINE", "Request sent by hand", "recorded manually", "&lt;abc@mail&gt;",
		"Reconstructed email", "awaiting_response", "Response deadline",
		"classified <strong>form_required</strong>", "low confidence 42%",
		"https://globex.example/optout", "https://globex.example/confirm",
		rep.Authority.Website, // complaint pointer for the past-deadline broker
	} {
		if !strings.Contains(out, want) {
			t.Errorf("html missing %q", want)
		}
	}
	if strings.Contains(out, "<script>alert(1)</script>") {
		t.Error("reply body was not HTML-escaped")
	}
}

func TestWriteHTMLNoReplies(t *testing.T) {
	rep := Build(config.Profile{FirstName: "A", Email: "a@example.com"},
		[]history.Record{{BrokerID: "acme", Template: "gdpr", Status: history.StatusFailed}},
		nil, testBrokerDB(), testEngine(t), time.Time{}, time.Now())
	out := html(t, rep)
	if !strings.Contains(out, "No reply recorded.") {
		t.Error("missing no-reply placeholder")
	}
	if strings.Contains(out, "Date of birth") {
		t.Error("blank optional fields should be omitted")
	}
}

// Empty lists marshal as [] - export consumers rely on it (docs/stability.md).
func TestBuildJSONHasNoNullLists(t *testing.T) {
	rep := Build(testProfile(),
		[]history.Record{{BrokerID: "acme", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}},
		nil, testBrokerDB(), testEngine(t), time.Time{}, time.Now())
	data, err := json.Marshal(rep.Brokers)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "null") {
		t.Errorf("broker evidence JSON contains null: %s", data)
	}
}

func TestBuildResolvesColoradoAuthorityForCPA(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	profile := config.Profile{
		FirstName: "Alex",
		LastName:  "Rivera",
		Email:     "alex@example.com",
		State:     "CO",
		Country:   "US",
	}
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "cpa", Status: history.StatusSent, SentAt: now.AddDate(0, 0, -50)},
	}
	rep := Build(profile, requests, nil, testBrokerDB(), testEngine(t), time.Time{}, now)
	if rep.Authority == nil || rep.Authority.Code != "US-CO" {
		t.Fatalf("Authority = %+v, want US-CO", rep.Authority)
	}
	if !strings.Contains(rep.Authority.Authority, "Colorado Attorney General") {
		t.Errorf("Authority.Authority = %q, want Colorado Attorney General", rep.Authority.Authority)
	}
	acme := findBroker(t, rep, "acme")
	if !acme.PastDeadline {
		t.Error("expected broker to be past 45-day CPA deadline")
	}
}

// A plain "gdpr" record was sent in English even if the broker has since been
// tagged with a language; "gdpr.de" records the German letter that went out.
func TestReconstructionFollowsRecordedLanguage(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	db := &broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "de1", Name: "Deutsche Daten", Email: "dpo@de1.example", Region: "eu", Language: "de"}}}
	sent := now.AddDate(0, -2, 0)
	rep := Build(testProfile(), []history.Record{
		{BrokerID: "de1", BrokerName: "Deutsche Daten", Template: "gdpr", Status: history.StatusSent, SentAt: sent},
		{BrokerID: "de1", BrokerName: "Deutsche Daten", Template: "gdpr.de", Status: history.StatusSent, SentAt: sent},
	}, nil, db, testEngine(t), time.Time{}, now)
	reqs := findBroker(t, rep, "de1").Requests
	if len(reqs) != 2 {
		t.Fatalf("got %d requests", len(reqs))
	}
	if !strings.Contains(reqs[0].RenderedBody, "General Data Protection Regulation") || strings.Contains(reqs[0].RenderedBody, "DSGVO") {
		t.Errorf("legacy gdpr record not reconstructed in English:\n%s", reqs[0].RenderedBody)
	}
	if !strings.Contains(reqs[1].RenderedBody, "DSGVO") {
		t.Errorf("gdpr.de record not reconstructed in German:\n%s", reqs[1].RenderedBody)
	}
	if !strings.Contains(reqs[1].RenderedBody, sent.Format("2006-01-02")) {
		t.Errorf("gdpr.de record not dated with its send date %s:\n%s", sent.Format("2006-01-02"), reqs[1].RenderedBody)
	}
	if strings.Contains(reqs[1].RenderedBody, now.Format("2006-01-02")) {
		t.Errorf("gdpr.de record shows today's date:\n%s", reqs[1].RenderedBody)
	}
	if !strings.Contains(reqs[1].LegalBasis, "GDPR Article 17") {
		t.Errorf("legal basis lost for gdpr.de: %q", reqs[1].LegalBasis)
	}
	if got := deadlineFor("gdpr.de", sent); !got.Equal(sent.AddDate(0, 1, 0)) {
		t.Errorf("gdpr.de deadline = %v", got)
	}
}

// A resend after a substantive reply starts a new clock; the reply does not answer it.
func TestBuildResendAfterEarlierReplyIsFlagged(t *testing.T) {
	now := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "ccpa", Status: history.StatusSent, SentAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "acme", ResponseType: "success", Confidence: 0.9, ReceivedAt: time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)},
	}
	rep := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
	acme := findBroker(t, rep, "acme")
	if !acme.PastDeadline {
		t.Error("a reply to the January send cleared the deadline of the June resend")
	}
	if want := time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC); acme.DeadlineDate == nil || !acme.DeadlineDate.Equal(want) {
		t.Errorf("deadline = %v, want %v (one month from the latest send, its template)", acme.DeadlineDate, want)
	}
}

// `auto` resends after the cooldown; each resend must not restart the clock.
func TestBuildAutoResendChainSilentBrokerIsPastDeadline(t *testing.T) {
	now := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	first := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first.AddDate(0, 0, 26)},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first.AddDate(0, 0, 52)},
	}
	rep := Build(testProfile(), requests, nil, testBrokerDB(), testEngine(t), time.Time{}, now)
	acme := findBroker(t, rep, "acme")
	if !acme.PastDeadline {
		t.Error("resends moved the deadline of a silent broker")
	}
	if want := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC); !acme.DeadlineDate.Equal(want) {
		t.Errorf("deadline = %v, want %v", acme.DeadlineDate, want)
	}
}

// A reply to the first send keeps the broker answered when a resend follows.
func TestBuildReplyThenResendStaysAnswered(t *testing.T) {
	first := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first.AddDate(0, 0, 30)},
	}
	responses := []history.BrokerResponse{
		{BrokerID: "acme", ResponseType: "success", Confidence: 0.9, ReceivedAt: first.AddDate(0, 0, 10)},
	}
	now := first.AddDate(0, 0, 40) // past the first send's deadline, inside the resend's
	rep := Build(testProfile(), requests, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
	acme := findBroker(t, rep, "acme")
	if acme.PastDeadline {
		t.Error("a day-10 reply plus a day-30 resend flipped the broker to past deadline")
	}
	if want := addMonthClamped(first.AddDate(0, 0, 30)); !acme.DeadlineDate.Equal(want) {
		t.Errorf("deadline = %v, want %v (from the resend after the reply)", acme.DeadlineDate, want)
	}
}

func TestGDPRDeadlineClampsToMonthEnd(t *testing.T) {
	for _, c := range []struct{ sent, want time.Time }{
		{time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC), time.Date(2026, 2, 28, 9, 0, 0, 0, time.UTC)},
		{time.Date(2028, 1, 31, 9, 0, 0, 0, time.UTC), time.Date(2028, 2, 29, 9, 0, 0, 0, time.UTC)},
		{time.Date(2026, 3, 31, 9, 0, 0, 0, time.UTC), time.Date(2026, 4, 30, 9, 0, 0, 0, time.UTC)},
		{time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC), time.Date(2026, 2, 15, 9, 0, 0, 0, time.UTC)},
	} {
		if got := deadlineFor("gdpr", c.sent); !got.Equal(c.want) {
			t.Errorf("deadline for %v = %v, want %v", c.sent, got, c.want)
		}
	}
}

func TestBuildRebuildsMinimalLettersFromStoredFlag(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	mk := func(minimal bool) history.Record {
		return history.Record{BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example",
			Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, 0, -3), Minimal: minimal}
	}
	for _, current := range []bool{false, true} { // the current option must not matter
		eng := testEngine(t)
		eng.SetMinimal(current)
		rep := Build(testProfile(), []history.Record{mk(false), mk(true)}, nil, testBrokerDB(), eng, time.Time{}, now)
		reqs := findBroker(t, rep, "acme").Requests
		if len(reqs) != 2 || reqs[0].Minimal || !reqs[1].Minimal {
			t.Fatalf("current=%v: flags = %+v", current, reqs)
		}
		if !strings.Contains(reqs[0].RenderedBody, "1990-01-01") && !strings.Contains(reqs[0].RenderedBody, "1 Main St") {
			t.Errorf("current=%v: full rebuild lost profile details:\n%s", current, reqs[0].RenderedBody)
		}
		if strings.Contains(reqs[1].RenderedBody, "1 Main St") || strings.Contains(reqs[1].RenderedBody, "1990-01-01") {
			t.Errorf("current=%v: minimal rebuild kept details:\n%s", current, reqs[1].RenderedBody)
		}
		b, _ := json.Marshal(reqs[1])
		if !strings.Contains(string(b), `"minimal":true`) {
			t.Errorf("json lacks minimal: %s", b)
		}
	}
}

// A follow-up letter does not restart the original's deadline, cites the
// original's law, and is rebuilt with the date of the request it refers to.
func TestBuildFollowUpKeepsOriginalDeadline(t *testing.T) {
	first := time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC)
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr", Status: history.StatusSent, SentAt: first},
		{BrokerID: "acme", BrokerName: "Acme Data", Template: "gdpr-followup", Status: history.StatusSent, SentAt: first.AddDate(0, 1, 2)},
	}
	now := first.AddDate(0, 1, 10) // inside the follow-up's own month, past the original's
	rep := Build(testProfile(), requests, nil, testBrokerDB(), testEngine(t), time.Time{}, now)
	acme := findBroker(t, rep, "acme")
	if !acme.PastDeadline {
		t.Error("the follow-up restarted the deadline")
	}
	if want := time.Date(2026, 4, 5, 9, 0, 0, 0, time.UTC); !acme.DeadlineDate.Equal(want) {
		t.Errorf("deadline = %v, want %v", acme.DeadlineDate, want)
	}
	if len(acme.Requests) != 2 {
		t.Fatalf("%d requests", len(acme.Requests))
	}
	fu := acme.Requests[1]
	if fu.Template != "gdpr-followup" || !strings.Contains(fu.LegalBasis, "Article 17") || !strings.Contains(fu.LegalBasis, "one month") {
		t.Errorf("follow-up request evidence: %+v", fu)
	}
	if !strings.Contains(fu.RenderedBody, "March 5, 2026") {
		t.Errorf("follow-up not rebuilt with the original date:\n%s", fu.RenderedBody)
	}
	if got := deadlineFor("ukgdpr-followup", first); !got.Equal(addMonthClamped(first)) {
		t.Errorf("deadlineFor(ukgdpr-followup) = %v", got)
	}
	if got := DeadlineFor("gdpr-followup.de", first); !got.Equal(addMonthClamped(first)) {
		t.Errorf("DeadlineFor(gdpr-followup.de) = %v", got)
	}
}

func TestListingChecksFieldIsAdditiveJSON(t *testing.T) {
	now := time.Now()
	rep := Build(testProfile(), nil, nil, testBrokerDB(), testEngine(t), time.Time{}, now)
	data, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"generated_at", "profile_id", "data_subject", "brokers", "summary", "listing_checks"} {
		if _, ok := m[k]; !ok {
			t.Errorf("export lacks %q", k)
		}
	}
	if string(m["listing_checks"]) != "[]" {
		t.Errorf("listing_checks = %s, want []", m["listing_checks"])
	}
	rep.ListingChecks = []history.ListingCheck{{BrokerID: "acme", Result: history.CheckListed, CheckedAt: now, Note: "n"}}
	data, _ = json.Marshal(rep)
	if !strings.Contains(string(data), `"listing_checks":[{"broker_id":"acme","result":"listed","checked_at":`) {
		t.Errorf("shape: %s", data)
	}
}

// The streamed JSON is the same document MarshalIndent would write.
func TestWriteJSONMatchesMarshalIndent(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	p := testProfile()
	p.City = "\n  \"brokers\": null" // looks like the key, once unescaped
	requests := []history.Record{
		{BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: now.AddDate(0, -3, 0)},
		{BrokerID: "globex", BrokerName: "Globex", Template: "gdpr", Status: history.StatusFailed, SentAt: now},
	}
	responses := []history.BrokerResponse{{BrokerID: "globex", ResponseType: "pending", EmailBody: "<b>\"hi\"</b>", ReceivedAt: now}}
	for name, reqs := range map[string][]history.Record{"none": nil, "one": requests[:1], "two": requests} {
		rep := Build(p, reqs, responses, testBrokerDB(), testEngine(t), time.Time{}, now)
		full := rep
		full.Brokers = nil
		for _, b := range rep.Brokers {
			full.Brokers = append(full.Brokers, b.WithLetters())
		}
		want, err := json.MarshalIndent(full, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		var got strings.Builder
		if err := WriteJSON(&got, rep); err != nil {
			t.Fatal(err)
		}
		if got.String() != string(want) {
			t.Errorf("%s: streamed JSON differs:\n%s\nwant:\n%s", name, got.String(), want)
		}
		if name == "two" && !strings.Contains(got.String(), "reconstructed_body") {
			t.Error("no rebuilt letters")
		}
	}
}

type failAfter int

func (n *failAfter) Write(p []byte) (int, error) {
	if *n -= failAfter(len(p)); *n < 0 {
		return 0, errors.New("disk full")
	}
	return len(p), nil
}

// A full disk or a closed browser must not look like a finished report.
func TestWriteReportReturnsWriteErrors(t *testing.T) {
	rep := Build(testProfile(), []history.Record{{BrokerID: "acme", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}},
		nil, testBrokerDB(), testEngine(t), time.Time{}, time.Now())
	for name, write := range map[string]func(io.Writer, EvidenceReport) error{"html": WriteHTML, "json": WriteJSON} {
		var size strings.Builder
		if err := write(&size, rep); err != nil {
			t.Fatal(err)
		}
		for _, room := range []int{0, size.Len() / 2, size.Len() - 1} {
			n := failAfter(room)
			if err := write(&n, rep); err == nil {
				t.Errorf("%s: no error with room for %d of %d bytes", name, room, size.Len())
			}
		}
	}
}
