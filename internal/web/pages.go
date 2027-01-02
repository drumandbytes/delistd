// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/complaint"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/evidence"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/go-chi/chi/v5"
)

// urlID reads a numeric id from the route. A part that is not a plain number
// ("12abc") is not an id.
func urlID(r *http.Request, param string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, param), 10, 64)
	return id, err == nil
}

// store returns the history store, or answers 500 itself when there is none.
func (s *Server) store(w http.ResponseWriter, message string) *history.Store {
	if s.historyStore == nil {
		http.Error(w, message, http.StatusInternalServerError)
	}
	return s.historyStore
}

// dashFigure is a headline number that links to the list behind it.
type dashFigure struct {
	Href, Label, Hint string
	Value             int
	Class             string // colour class for the value, if any
}

// ledgerRow is a label and a count on the dashboard's ledgers; a Href makes it a link.
type ledgerRow struct {
	Href, Label, Class string
	Value              int
}

// ringCircumference is that of the coverage ring's r=45 circle.
const ringCircumference = 283

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if cfg := s.getConfig(); cfg == nil || !cfg.HasProfile() {
		http.Redirect(w, r, "/setup", http.StatusFound)
		return
	}
	active := s.activeProfile(r)
	stats := s.getStats(active.ID)
	pipe := s.getPipelineStats(active.ID)

	// a count gets a colour only when it is not zero
	tint := func(n int, class string) string {
		if n > 0 {
			return class
		}
		return ""
	}
	percent := 0
	if stats.TotalBrokers > 0 {
		percent = int(float64(stats.Sent)/float64(stats.TotalBrokers)*100 + 0.5)
	}

	again, gone := s.listingCounts(active.ID)

	newerLists, askListNotice := listNotice(s.getConfig())
	s.renderWithCSRF(w, r, "dashboard.html", map[string]interface{}{
		"NewerLists":    newerLists,
		"AskListNotice": askListNotice,
		"Title":         "Dashboard",
		"Profile":       active.Profile,
		"RecentHistory": s.getRecentHistory(active.ID, 10),
		"Stats":         stats,
		"PipelineStats": pipe,
		"Figures": []dashFigure{
			{"/brokers", "Total Brokers", "View all brokers", stats.TotalBrokers, ""},
			{"/history?status=sent", "Requests Sent", "View sent requests", stats.Sent, ""},
			{"/history?status=failed", "Failed", "View failed requests", stats.Failed, tint(stats.Failed, "text-error")},
			{"/brokers?status=pending", "Pending", "View pending brokers", stats.Pending, ""},
		},
		"Ledger": []ledgerRow{
			{"/pipeline?status=awaiting_response", "Waiting for Reply", "", pipe.AwaitingResponse},
			{"/pipeline?status=confirmed", "Removal Confirmed", tint(pipe.Confirmed, "text-success"), pipe.Confirmed},
			{"/pipeline?status=rejected", "Request Rejected", tint(pipe.Rejected, "text-error"), pipe.Rejected},
			{"/pipeline?status=no_data_held", "No data held", "", pipe.NoData},
			{"/pipeline?view=actions", "Action Needed", tint(pipe.PendingTasks, "text-warning"), pipe.PendingTasks},
		},
		"Coverage": []ledgerRow{{"", "Sent", "", stats.Sent}, {"", "Pending", "", stats.Pending}, {"", "Failed", "", stats.Failed}},
		// the person's own marks, shown only once they have made some
		"ListedAgain":     again,
		"NotFoundChecked": gone,
		"Percent":         percent,
		"Offset":          ringCircumference - ringCircumference*percent/100,
	})
}

// brokerPageSize is how many broker rows the list renders at a time. All 1,400+
// rendered twice (table and phone cards) made a 2 MB page that phones took
// seconds to lay out; "Show more" asks for another page.
const brokerPageSize = 50

// pageOfBrokers returns the rows to render for ?limit=, which grows by
// brokerPageSize each time "Show more" is pressed.
func pageOfBrokers(r *http.Request, all []BrokerWithStatus) (rows []BrokerWithStatus, limit int) {
	limit = rowLimit(r, brokerPageSize)
	return all[:min(limit, len(all))], limit
}

// rowLimit is ?limit=, at least the page's own size.
func rowLimit(r *http.Request, size int) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	return max(n, size)
}

// brokerQueryFrom reads the brokers page's filters from the URL.
func brokerQueryFrom(r *http.Request) brokerQuery {
	q := r.URL.Query()
	return brokerQuery{
		Search: q.Get("search"), Category: q.Get("category"), Region: q.Get("region"), Status: q.Get("status"),
		MissingEmail: q.Get("missing_email") == "true", ShowExcluded: q.Get("show_excluded") == "true", AllCountries: q.Get("all_countries") == "true",
	}
}

// filterOption and filterSelect describe one drop-down of the brokers filter bar.
type filterOption struct {
	Value, Label string
	Selected     bool
}

type filterSelect struct {
	Name, Label, AllLabel, MinWidthClass string
	Options                              []filterOption
}

func options(values []string, current string) []filterOption {
	out := make([]filterOption, len(values))
	for i, v := range values {
		out[i] = filterOption{v, v, v == current}
	}
	return out
}

// brokerFilters is the status, category and region drop-downs, set to the
// query's current values.
func (s *Server) brokerFilters(q brokerQuery) []filterSelect {
	return []filterSelect{
		{Name: "status", Label: "Status", AllLabel: "All Statuses", MinWidthClass: "min-w-30", Options: []filterOption{
			{"pending", "Pending", q.Status == "pending"}, {"sent", "Sent", q.Status == "sent"}, {"failed", "Failed", q.Status == "failed"}}},
		{Name: "category", Label: "Category", AllLabel: "All Categories", MinWidthClass: "min-w-35", Options: options(s.categoryFilters(), q.Category)},
		{Name: "region", Label: "Region", AllLabel: "All Regions", MinWidthClass: "min-w-30", Options: options(s.getUniqueRegions(), q.Region)},
	}
}

func (s *Server) handleBrokers(w http.ResponseWriter, r *http.Request) {
	q := brokerQueryFrom(r)
	profileID := s.activeProfile(r).ID
	all := s.listBrokers(profileID, q)
	shown, limit := pageOfBrokers(r, all)
	hidden, country := s.countryHidden(profileID)
	if q.AllCountries {
		hidden = 0
	}
	cfg := s.getConfig()

	s.renderWithCSRF(w, r, "brokers.html", map[string]interface{}{
		"Title":          "Data Brokers",
		"Brokers":        shown,
		"Limit":          limit,
		"Filters":        s.brokerFilters(q),
		"Search":         q.Search,
		"Category":       q.Category,
		"Region":         q.Region,
		"Status":         q.Status,
		"MissingEmail":   q.MissingEmail,
		"ShowExcluded":   q.ShowExcluded,
		"AllCountries":   q.AllCountries,
		"Total":          s.brokerTotal(),
		"Filtered":       len(all),
		"CountryHidden":  hidden,
		"Country":        country,
		"DailyLimit":     effectiveDailyLimit(cfg),
		"ManualMode":     cfg != nil && cfg.IsManualSend(),
		"HasFailed":      len(s.listBrokers(profileID, brokerQuery{Status: "failed"})) > 0,
		"Gate":           s.sendGateFor(cfg, s.activeProfile(r)),
		"OutsideRegions": outsideRegions(cfg, s.activeProfile(r).Country),
	})
}

// figure is one headline number: the card's label, its value and the colour class of the value.
type figure struct {
	Label, Value, Class string
}

const historyPageSize = 50

// pager is the "Showing 1–50 of 420" line with Previous and Next under a long list.
type pager struct {
	Total, Start, End, Page, Pages int
	PreviousURL, NextURL           string
}

// newPager is the pager for ?page= of total rows; a page past the end is the
// last one. link builds the address of another page.
func newPager(r *http.Request, total, size int, link func(page int) string) pager {
	p := pager{Total: total, Pages: max((total+size-1)/size, 1)}
	n, _ := strconv.Atoi(r.URL.Query().Get("page"))
	p.Page = min(max(n, 1), p.Pages)
	p.Start, p.End = min((p.Page-1)*size+1, total), min(p.Page*size, total)
	if p.Page > 1 {
		p.PreviousURL = link(p.Page - 1)
	}
	if p.Page < p.Pages {
		p.NextURL = link(p.Page + 1)
	}
	return p
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("status")
	if filter != "sent" && filter != "failed" {
		filter = ""
	}
	profileID := s.activeProfile(r).ID

	// the figures always cover the whole history, whatever tab or page is shown
	var records []history.Record
	var total, sent, failed int
	var pages pager
	if store := s.historyStore; store != nil {
		var err error
		if total, sent, failed, err = store.GetStats(profileID); err != nil {
			http.Error(w, "Failed to read history: "+err.Error(), http.StatusInternalServerError)
			return
		}
		pages = newPager(r, map[string]int{"": total, "sent": sent, "failed": failed}[filter], historyPageSize, func(page int) string {
			q := url.Values{"page": {strconv.Itoa(page)}}
			if filter != "" {
				q.Set("status", filter)
			}
			return "/history?" + q.Encode()
		})
		if records, err = store.RequestPage(profileID, history.Status(filter), historyPageSize, (pages.Page-1)*historyPageSize); err != nil {
			http.Error(w, "Failed to read history: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
	rate := 0
	if total > 0 {
		rate = (sent*100 + total/2) / total // rounded
	}

	tabs := []struct{ Label, Href, Key string }{{"All", "/history", ""}, {"Sent", "/history?status=sent", "sent"}, {"Failed", "/history?status=failed", "failed"}}
	s.renderWithCSRF(w, r, "history.html", map[string]interface{}{
		"Title":        "History",
		"Complaint":    s.complaintForm(r),
		"History":      records,
		"Pager":        pages,
		"StatusFilter": filter,
		"Tabs":         tabs,
		"Figures": []figure{
			{"Total Requests", strconv.Itoa(total), "text-primary"},
			{"Successful", strconv.Itoa(sent), "text-success"},
			{"Failed", strconv.Itoa(failed), "text-error"},
			{"Success Rate", strconv.Itoa(rate) + "%", "text-primary"},
		},
	})
}

// PipelineStats are the pipeline dashboard's counters.
type PipelineStats struct {
	EmailSent            int
	AwaitingResponse     int
	FormRequired         int
	FormFilled           int
	AwaitingCaptcha      int
	CaptchaSolved        int
	AwaitingConfirmation int
	Confirmed            int
	NoData               int
	Rejected             int
	Failed               int
	PendingTasks         int
	NeedsReview          int
}

func (s *Server) getPipelineStats(profileID string) PipelineStats {
	stats, _, _ := s.loadPipelineStats(profileID)
	return stats
}

func (s *Server) handleResponseReview(w http.ResponseWriter, r *http.Request) {
	s.responsePage(w, r, reviewPage{label: r.URL.Query().Get("label")})
}

// reviewPage is what the page of one reply shows besides the reply.
type reviewPage struct {
	label        string // the device picked for the advertising-ID letter
	adIDError    string // why its send failed
	refusalError string // why the send of the ID refusal failed
}

// responsePage renders one stored reply. When the broker asked for an
// advertising ID or an identity document it also shows the letter that would
// answer it (see adidreply and idrefusal).
func (s *Server) responsePage(w http.ResponseWriter, r *http.Request, p reviewPage) {
	id, ok := urlID(r, "responseID")
	if !ok {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	store := s.store(w, "Database not available")
	if store == nil {
		return
	}
	np := s.activeProfile(r)
	response, err := store.GetBrokerResponseByID(id, np.ID)
	if err != nil || response == nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	data := map[string]interface{}{"Title": "Review Response", "Response": response}
	if response.Unverified {
		data["HeldText"] = history.HeldText(response.HeldReason)
	}
	if response.AsksAdID {
		s.addAdIDDraft(data, store, np, response, p.label, p.adIDError)
	}
	if response.AsksIDDoc {
		s.addRefusalDraft(data, store, np, response, p.refusalError)
	}
	s.renderWithCSRF(w, r, "response-review.html", data)
}

// handleExport downloads the active profile's evidence report, the same one
// `delistd export` writes (?format=html|json, optional ?since=YYYY-MM-DD).
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "html"
	}
	if format != "html" && format != "json" {
		http.Error(w, "format must be html or json", http.StatusBadRequest)
		return
	}
	var since time.Time
	if v := r.URL.Query().Get("since"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			http.Error(w, "since must be YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		since = t
	}
	profile := s.activeProfile(r)
	now := exportNow()
	report, ok := s.evidenceReport(w, profile, since, now, true)
	if !ok {
		return
	}
	contentType, write := "text/html; charset=utf-8", evidence.WriteHTML
	if format == "json" {
		contentType, write = "application/json", evidence.WriteJSON
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="delistd-evidence-%s-%s.%s"`, profile.ID, now.Format("2006-01-02"), format))
	if err := write(w, report); err != nil {
		// The download has begun, so no error page can follow. Cutting the
		// connection makes the browser report a failed download, not keep half a report.
		log.Printf("Evidence export stopped: %v", err)
		panic(http.ErrAbortHandler)
	}
}

// exportNow is the clock the evidence report's deadlines are measured against; tests pin it.
var exportNow = time.Now

// evidenceReport builds the profile's evidence report, writing the HTTP error itself on failure.
func (s *Server) evidenceReport(w http.ResponseWriter, profile config.NamedProfile, since, now time.Time, bodies bool) (evidence.EvidenceReport, bool) {
	report, msg := s.buildEvidence(profile, since, now, bodies)
	if msg != "" {
		http.Error(w, msg, http.StatusInternalServerError)
		return evidence.EvidenceReport{}, false
	}
	return report, true
}

// buildEvidence returns a non-empty message when the report cannot be built.
// Only the export prints reply bodies; without them the read is much lighter.
func (s *Server) buildEvidence(profile config.NamedProfile, since, now time.Time, bodies bool) (evidence.EvidenceReport, string) {
	store := s.historyStore
	if store == nil {
		return evidence.EvidenceReport{}, "History database not available"
	}
	requests, err := store.GetAllRequests(profile.ID)
	if err != nil {
		return evidence.EvidenceReport{}, "Failed to read requests: " + err.Error()
	}
	var responses []history.BrokerResponse
	if bodies {
		responses, err = store.GetBrokerResponsesForExport(profile.ID)
	} else {
		responses, err = store.GetBrokerResponses(profile.ID, "", false, -1)
	}
	if err != nil {
		return evidence.EvidenceReport{}, "Failed to read responses: " + err.Error()
	}
	checks, err := store.ListingChecks(profile.ID, "")
	if err != nil {
		return evidence.EvidenceReport{}, "Failed to read listing checks: " + err.Error()
	}
	report := evidence.Build(profile.Profile, requests, responses, s.brokers(), s.tmplEngine, since, now)
	report.ListingChecks = checks
	return report, ""
}

// complaintChoice is a broker the History page's complaint form can pick.
type complaintChoice struct {
	ID, Name string
	Overdue  bool
}

// complaintForm is what the History page shows for `delistd complaint`.
type complaintForm struct {
	Choices   []complaintChoice
	Languages []string
	Authority string // the authority the letters go to, empty if unknown
	Lang      string // the language used when none is picked
	Supported bool
}

func (s *Server) complaintForm(r *http.Request) complaintForm {
	report, msg := s.buildEvidence(s.activeProfile(r), time.Time{}, exportNow(), false)
	if msg != "" {
		return complaintForm{}
	}
	f := complaintForm{Languages: complaint.Languages(), Lang: complaint.LangFor(report.Authority), Supported: complaint.Supported(report.Authority)}
	if report.Authority != nil {
		f.Authority = report.Authority.Authority
	}
	for _, b := range report.Brokers {
		for _, q := range b.Requests {
			if q.Status == "sent" || q.Manual {
				f.Choices = append(f.Choices, complaintChoice{b.BrokerID, b.BrokerName, b.PastDeadline})
				break
			}
		}
	}
	return f
}

// handleComplaintsZip is `delistd complaint` as a download: one letter per
// broker past its deadline, or those named with repeated ?broker=, in the
// authority's language unless ?lang= says otherwise.
func (s *Server) handleComplaintsZip(w http.ResponseWriter, r *http.Request) {
	now := exportNow()
	report, ok := s.evidenceReport(w, s.activeProfile(r), time.Time{}, now, false)
	if !ok {
		return
	}
	files, _, err := complaint.Generate(&report, r.URL.Query()["broker"], r.URL.Query().Get("lang"), now, s.getConfig().Options.EnglishCopyFor(config.CopyComplaint))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(files) == 0 {
		http.Error(w, "No broker is past the response deadline without a substantive reply.", http.StatusNotFound)
		return
	}
	lang := requestLang(r)
	var parts []string
	for _, w := range complaint.Warnings(&report) {
		parts = append(parts, translateText(lang, w))
	}
	warning := strings.Join(parts, "\n\n")
	serveZip(w, "delistd-complaints.zip", func(zw *zip.Writer) error {
		if warning != "" {
			fw, err := zw.Create("READ-ME-FIRST.txt")
			if err != nil {
				return err
			}
			if _, err := io.WriteString(fw, warning+"\n"); err != nil {
				return err
			}
		}
		for _, f := range files {
			fw, err := zw.Create(f.Name)
			if err != nil {
				return err
			}
			if _, err := fw.Write([]byte(f.Text)); err != nil {
				return err
			}
		}
		return nil
	})
}

// outsideRegions reports a profile outside Europe limited by region settings that are shared with every profile.
func outsideRegions(cfg *config.Config, profileCountry string) bool {
	return cfg != nil && broker.EUOnly(cfg.Options.Regions) && profileCountry != "" && !dpa.InGDPRArea(profileCountry)
}
