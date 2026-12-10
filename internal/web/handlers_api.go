package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/inbox"
	"github.com/drumandbytes/delistd/internal/reclassify"
	"github.com/go-chi/chi/v5"
)

// API handlers

func (s *Server) handleAPIBrokers(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	category := r.URL.Query().Get("category")
	region := r.URL.Query().Get("region")
	status := r.URL.Query().Get("status")
	missingEmail := r.URL.Query().Get("missing_email") == "true"
	showExcluded := r.URL.Query().Get("show_excluded") == "true"

	brokers := s.listBrokers(s.activeProfile(r).ID, brokerQuery{Search: search, Category: category, Region: region, Status: status, MissingEmail: missingEmail, ShowExcluded: showExcluded})

	shown, limit := pageOfBrokers(r, brokers)
	hidden, country := s.countryHidden(s.activeProfile(r).ID)
	s.renderPartial(w, "partials/broker-list.html", map[string]interface{}{
		"Brokers":       shown,
		"Limit":         limit,
		"CountryHidden": hidden,
		"Country":       country,
		"Filtered":      len(brokers),
		"Total":         len(s.brokers().Brokers),
		"ShowExcluded":  showExcluded,
	})
}

// handleAPIBrokerStatus returns one broker's status badge (plus the mobile OOB
// swap), so an active send refreshes one row instead of the 1,300+ row table.
func (s *Server) handleAPIBrokerStatus(w http.ResponseWriter, r *http.Request) {
	brokerID := chi.URLParam(r, "brokerID")
	if s.brokers().FindByID(brokerID) == nil {
		http.Error(w, "Broker not found", http.StatusNotFound)
		return
	}

	statusStr := "never"
	if s.historyStore != nil {
		if bs, err := s.historyStore.GetBrokerStatus(s.activeProfile(r).ID, brokerID); err == nil && bs.TotalSent > 0 {
			statusStr = string(bs.Status)
		}
	}

	s.renderPartial(w, "partials/broker-status-badge.html", map[string]interface{}{
		"ID":     brokerID,
		"Status": statusStr,
	})
}

// handleAPIExcludeBroker adds a broker to Options.ExcludedBrokers so it's
// skipped by every send path (bulk send, per-row send, and job resume on
// startup - see getBrokersWithStatus), and re-renders just that row's
// actions fragment so the brokers page can toggle it without a full reload.
func (s *Server) handleAPIExcludeBroker(w http.ResponseWriter, r *http.Request) {
	s.setBrokerExcluded(w, r, true)
}

// handleAPIIncludeBroker undoes handleAPIExcludeBroker.
func (s *Server) handleAPIIncludeBroker(w http.ResponseWriter, r *http.Request) {
	s.setBrokerExcluded(w, r, false)
}

func (s *Server) setBrokerExcluded(w http.ResponseWriter, r *http.Request, exclude bool) {
	brokerID := chi.URLParam(r, "brokerID")
	b := s.brokers().FindByID(brokerID)
	if b == nil {
		http.Error(w, "Broker not found", http.StatusNotFound)
		return
	}

	// Load-copy-mutate-store, same pattern as handleSettingsInbox - s.config
	// is read concurrently by other handlers and background send-job
	// goroutines, so the pointer from getConfig() must never be mutated in
	// place.
	defer s.lockConfig()()
	cfg := s.getConfig()
	if cfg == nil {
		cfg = &config.Config{}
	}
	newCfg := *cfg

	id := strings.ToLower(b.ID)
	var updated []string
	found := false
	for _, e := range newCfg.Options.ExcludedBrokers {
		if strings.ToLower(e) == id {
			found = true
			if exclude {
				updated = append(updated, e) // already excluded, keep as-is
			}
			continue // drop it when including
		}
		updated = append(updated, e)
	}
	if exclude && !found {
		updated = append(updated, id)
	}
	newCfg.Options.ExcludedBrokers = updated

	if err := s.saveConfig(&newCfg); err != nil {
		http.Error(w, "Failed to save configuration: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.config.Store(&newCfg)

	manualMode := false
	if c := s.getConfig(); c != nil {
		manualMode = c.IsManualSend()
	}
	s.renderPartial(w, "partials/broker-actions.html", map[string]interface{}{
		"ID":         b.ID,
		"Email":      b.Email,
		"OptOutURL":  b.OptOutURL,
		"Excluded":   exclude,
		"ManualMode": manualMode,
	})
}

func (s *Server) handleAPIDeleteFailed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if s.historyStore == nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Database not available"})
		return
	}

	deleted, err := s.historyStore.DeleteByStatus(s.activeProfile(r).ID, history.StatusFailed)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"deleted": deleted,
		"message": fmt.Sprintf("Deleted %d failed records", deleted),
	})
}

// handleAPIDeleteAllHistory backs Settings > Danger Zone > "Clear selected
// data". ?what= lists what to clear: "requests" (send history, the default)
// and/or "accounts" (the account checklist marks). The broker database,
// config and inbox-classified responses are never touched.
func (s *Server) handleAPIDeleteAllHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fail := func(code int, msg string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}

	if s.historyStore == nil {
		fail(http.StatusInternalServerError, "Database not available")
		return
	}
	what := strings.Split(r.URL.Query().Get("what"), ",")
	if r.URL.Query().Get("what") == "" {
		what = []string{"requests"}
	}
	for _, x := range what {
		if x != "requests" && x != "accounts" {
			fail(http.StatusBadRequest, "unknown data: "+x)
			return
		}
	}

	id := s.activeProfile(r).ID
	var parts []string
	var deleted int64
	if slices.Contains(what, "requests") {
		n, err := s.historyStore.DeleteAllHistory(id)
		if err != nil {
			fail(http.StatusInternalServerError, err.Error())
			return
		}
		deleted = n
		parts = append(parts, fmt.Sprintf("%d history record(s)", n))
	}
	if slices.Contains(what, "accounts") {
		n, err := s.historyStore.DeleteAccountMarks(id)
		if err != nil {
			fail(http.StatusInternalServerError, err.Error())
			return
		}
		parts = append(parts, fmt.Sprintf("%d account mark(s)", n))
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": deleted, "message": "Deleted " + strings.Join(parts, " and ")})
}

func (s *Server) handleAPIResponses(w http.ResponseWriter, r *http.Request) {
	if s.historyStore == nil {
		http.Error(w, "Unable to load responses", http.StatusInternalServerError)
		return
	}
	f := readPipelineFilter(r)
	responses, total, err := s.historyStore.QueryBrokerResponses(s.activeProfile(r).ID, history.ResponseQuery{
		Type: r.URL.Query().Get("type"), NeedsReview: r.URL.Query().Get("needs_review") == "true", Search: f.Search, Limit: pipelinePageSize, Offset: (f.Page - 1) * pipelinePageSize,
	})
	if err != nil {
		http.Error(w, "Unable to load responses", http.StatusInternalServerError)
		return
	}
	s.renderPartial(w, "partials/response-list.html", map[string]interface{}{
		"Responses": responses, "Search": f.Search, "Total": total,
		"Filtered": f.Search != "" || r.URL.Query().Get("type") != "" || r.URL.Query().Get("needs_review") == "true",
	})
}

func (s *Server) handleAPIResponseReviewed(w http.ResponseWriter, r *http.Request) {
	var responseID int64
	if _, err := fmt.Sscanf(chi.URLParam(r, "responseID"), "%d", &responseID); err != nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	if s.historyStore == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}
	if err := s.historyStore.MarkBrokerResponseReviewed(responseID, s.activeProfile(r).ID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Response not found", http.StatusNotFound)
		} else {
			http.Error(w, "Could not mark the reply reviewed: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		tasksChanged(w)
		return
	}
	http.Redirect(w, r, "/tasks", http.StatusFound)
}

// handleAPIResponseType is a person setting a reply's type from the review page.
func (s *Server) handleAPIResponseType(w http.ResponseWriter, r *http.Request) {
	var responseID int64
	if _, err := fmt.Sscanf(chi.URLParam(r, "responseID"), "%d", &responseID); err != nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	if s.historyStore == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}
	switch err := s.historyStore.SetBrokerResponseType(responseID, s.activeProfile(r).ID, r.FormValue("type")); {
	case errors.Is(err, sql.ErrNoRows):
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	case errors.Is(err, history.ErrBadReplyType):
		http.Error(w, "Choose one of the listed reply types", http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "Could not set the reply type: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		tasksChanged(w)
		return
	}
	http.Redirect(w, r, "/tasks", http.StatusFound)
}

const maxScanDays = 365

// formDays reads the optional "days" field (`monitor --days`, `cleanup-bounces
// --days`): empty means def, anything outside 1..365 is refused with an alert.
func formDays(w http.ResponseWriter, r *http.Request, def int) (int, bool) {
	limitFormBody(w, r)
	v := strings.TrimSpace(r.FormValue("days"))
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > maxScanDays {
		writeScanAlert(w, "error", fmt.Sprintf("Days must be a whole number from 1 to %d.", maxScanDays), "")
		return 0, false
	}
	return n, true
}

func (s *Server) handleAPIInboxScan(w http.ResponseWriter, r *http.Request) {
	days, ok := formDays(w, r, 7)
	if !ok {
		return
	}
	s.scanInbox(w, r, inbox.ScanOptions{Days: days, IncludeArchive: true}, 60*time.Second)
}

// handleAPIInboxRescan re-reads 30 days (or "days") and reclassifies replies already stored.
func (s *Server) handleAPIInboxRescan(w http.ResponseWriter, r *http.Request) {
	days, ok := formDays(w, r, 30)
	if !ok {
		return
	}
	s.scanInbox(w, r, inbox.ScanOptions{Days: days, IncludeArchive: true, Reclassify: true}, 180*time.Second)
}

func (s *Server) inboxConfigured(r *http.Request) bool {
	cfg := s.getConfig()
	return cfg != nil && cfg.InboxForProfile(s.activeProfile(r)).Enabled
}

// scanInbox scans the active profile's own inbox (its mail.inbox override,
// or the shared inbox: block) - `delistd monitor` and automated cycles cover
// every configured inbox.
func (s *Server) scanInbox(w http.ResponseWriter, r *http.Request, opt inbox.ScanOptions, timeout time.Duration) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !s.inboxConfigured(r) {
		_, _ = w.Write([]byte(`<div class="alert alert-warning"><strong>Inbox monitoring not configured.</strong>
			Go to <a href="/settings" class="underline">Settings</a> to configure IMAP access.</div>`))
		return
	}
	if s.historyStore == nil {
		writeScanAlert(w, "error", "Database not available.", "")
		return
	}
	inboxCfg := s.getConfig().InboxForProfile(s.activeProfile(r))
	monitor := inbox.NewMonitor(inboxCfg, s.brokers().Brokers)

	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	if err := monitor.Connect(ctx); err != nil {
		writeScanAlert(w, "error", "Failed to connect to inbox:", err.Error())
		return
	}
	defer func() { _ = monitor.Disconnect() }()

	res, err := monitor.ScanAndStore(ctx, s.historyStore, opt)
	if err != nil {
		writeScanAlert(w, "error", "Failed to fetch emails:", err.Error())
		return
	}
	if res.Summary.Total == 0 && res.AccountReplies > 0 {
		writeScanAlert(w, "success", fmt.Sprintf("%d new reply(ies) to your account deletion emails.", res.AccountReplies), "See them under Accounts, My accounts.")
		return
	}
	if res.Summary.Total == 0 {
		writeScanAlert(w, "info", "No broker emails found.", fmt.Sprintf("No emails from known data brokers in the last %d days.", opt.Days))
		return
	}

	sum := res.Summary
	updated := ""
	if opt.Reclassify {
		updated = fmt.Sprintf(`<div>Updated: <span class="font-semibold">%d</span></div>`, res.Updated)
	}
	_, _ = fmt.Fprintf(w, `
		<div class="alert alert-success">
			<strong>Scan complete!</strong> Found %d broker emails.
			<div class="mt-2 text-sm grid grid-cols-2 gap-2">
				<div>New: <span class="font-semibold">%d</span></div>
				%s
			</div>
			<div class="mt-2 text-sm grid grid-cols-3 gap-2">
				<div>Success: <span class="font-semibold">%d</span></div>
				<div>Form required: <span class="font-semibold">%d</span></div>
				<div>Confirm required: <span class="font-semibold">%d</span></div>
				<div>Pending: <span class="font-semibold">%d</span></div>
				<div>Rejected: <span class="font-semibold">%d</span></div>
				<div>No data held: <span class="font-semibold">%d</span></div>
				<div>Unknown: <span class="font-semibold">%d</span></div>
			</div>
			<p class="mt-2 text-sm">
				<a href="/tasks" class="underline font-medium">View action items</a> |
				<a href="/pipeline" class="underline">Refresh page</a>
			</p>
		</div>
	`, sum.Total, len(res.New), updated, sum.Success, sum.FormRequired, sum.ConfirmRequired, sum.Pending, sum.Rejected, sum.NoData, sum.Unknown)
}

// writeScanAlert writes an .alert-<kind> banner (layout.html); detail is escaped.
func writeScanAlert(w http.ResponseWriter, kind, title, detail string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<div class="alert alert-%s"><strong>%s</strong> %s</div>`, kind, title, template.HTMLEscapeString(detail))
}

// handleAPIReclassify reclassifies all saved replies (shared with
// `delistd monitor --reclassify`).
func (s *Server) handleAPIReclassify(w http.ResponseWriter, r *http.Request) {
	if s.historyStore == nil {
		writeScanAlert(w, "error", "Database not available.", "")
		return
	}
	var inboxes []config.InboxConfig
	if cfg := s.getConfig(); cfg != nil {
		inboxes = cfg.ConfiguredInboxes()
	}
	var brokers []broker.Broker
	if db := s.brokers(); db != nil {
		brokers = db.Brokers
	}
	sum, err := reclassify.Run(r.Context(), s.historyStore, inboxes, brokers)
	if err != nil {
		writeScanAlert(w, "error", "Reclassification failed:", err.Error())
		return
	}
	if sum.Total == 0 {
		writeScanAlert(w, "info", "No responses to reclassify.", "")
		return
	}

	_, _ = fmt.Fprintf(w, `
		<div class="alert alert-success">
			<strong>Reclassification complete!</strong> Processed %d records.
			<div class="mt-2 text-sm grid grid-cols-2 gap-2">
				<div>Updated: <span class="font-semibold">%d</span></div>
				<div>Unchanged: <span class="font-semibold">%d</span></div>
			</div>
			<div class="mt-2 text-sm grid grid-cols-3 gap-2">
				<div>Pending: <span class="font-semibold">%d</span></div>
				<div>Rejected: <span class="font-semibold">%d</span></div>
				<div>No data held: <span class="font-semibold">%d</span></div>
				<div>Success: <span class="font-semibold">%d</span></div>
				<div>Form required: <span class="font-semibold">%d</span></div>
				<div>Confirm required: <span class="font-semibold">%d</span></div>
				<div>Unknown: <span class="font-semibold">%d</span></div>
			</div>
			<p class="mt-2 text-sm">
				<a href="/tasks" class="underline font-medium">View action items</a> |
				<a href="/pipeline" class="underline">Refresh page</a>
			</p>
		</div>
	`, sum.Total, sum.Updated, sum.Unchanged, sum.Pending, sum.Rejected, sum.NoData, sum.Success, sum.FormRequired, sum.ConfirmRequired, sum.Unknown)
}
