// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type route struct {
	method, pattern string
	handler         http.HandlerFunc
}

// long lifts the server's 15s WriteTimeout for a route that waits on IMAP,
// SMTP or the network for longer, or its answer is dropped and the UI shows a
// broken result; the handler's own context bounds it instead.
func long(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
		h(w, r)
	}
}

// needsProfile sends a page to setup until there is someone to write for.
func (s *Server) needsProfile(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg := s.getConfig(); cfg == nil || !cfg.HasProfile() {
			http.Redirect(w, r, "/setup", http.StatusFound)
			return
		}
		h(w, r)
	}
}

func (s *Server) requireHistory(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.HistoryUnreadable || strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		s.renderWithCSRF(w, r, "home.html", map[string]interface{}{"Title": "Home", "State": "unreadable"})
	})
}

func mount(r chi.Router, routes []route) {
	for _, rt := range routes {
		r.Method(rt.method, rt.pattern, rt.handler)
	}
}

const (
	mGet    = http.MethodGet
	mPost   = http.MethodPost
	mDelete = http.MethodDelete
)

func (s *Server) setupRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(logRequests)
	r.Use(middleware.Recoverer)
	r.Use(s.reloadConfigOnChange)
	r.Use(s.requireUnlock)
	r.Use(middleware.Compress(5))
	r.Use(translate)
	r.Use(s.requireAllowedHost)
	r.Use(s.rememberAddress)
	r.Use(securityHeaders)
	r.Use(s.requireHistory)
	// CrossOriginProtection checks Sec-Fetch-Site (Origin as the fallback)
	// rather than tokens. A DNS-rebound name still looks same-origin to it,
	// which is why requireAllowedHost checks Host too.
	r.Use(http.NewCrossOriginProtection().Handler)

	assets, _ := fs.Sub(staticFS, "static")
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))

	mount(r, s.pageRoutes())
	r.Route("/setup", func(r chi.Router) { mount(r, s.setupRoutes()) })
	r.Route("/api", func(r chi.Router) { mount(r, s.apiRoutes()) }) // fragments and actions for HTMX
	return r
}

func (s *Server) pageRoutes() []route {
	return []route{
		{mGet, "/", s.handleHome},
		{mGet, "/healthz", s.handleHealthz},

		{mGet, "/brokers", s.needsProfile(s.handleBrokers)},
		{mGet, "/brokers/requests", s.pipelinePage("requests", "Requests", "The newest request to each broker and where it stands")},
		{mGet, "/brokers/history", s.needsProfile(s.handleHistory)},
		{mGet, "/brokers/new", s.needsProfile(s.handleBrokerNew)},
		{mPost, "/brokers/new", s.handleBrokerNew},
		{mGet, "/brokers/{brokerID}/email", s.needsProfile(s.handleBrokerEmail)},

		{mGet, "/send", s.handleSendReview},
		{mPost, "/send", s.handleSend},

		{mGet, "/accounts", s.needsProfile(s.handleAccounts)},
		{mPost, "/accounts/{platformID}/mark", s.handleAccountMark},
		{mPost, "/settings/social", s.handleSettingsSocial},
		{mGet, "/accounts/{platformID}/email", s.handleAccountEmail},
		{mPost, "/accounts/{platformID}/email", long(s.handleAccountEmailSend)},
		{mPost, "/accounts/{platformID}/login", s.handleAccountLogin},
		{mGet, "/export", long(s.handleExport)},
		{mGet, "/export/drafts.zip", s.handleDraftsZip},
		{mGet, "/export/complaints.zip", s.handleComplaintsZip},

		{mGet, "/unlock", s.handleUnlock},
		{mPost, "/unlock", s.handleUnlock},

		{mGet, "/settings", s.handleSettings},
		{mPost, "/settings/passphrase", s.handleSettingsPassphrase},
		{mPost, "/settings/inbox", s.handleSettingsInbox},
		{mPost, "/settings/options", s.handleSettingsOptions},
		{mPost, "/settings/pipeline", s.handleSettingsPipeline},
		{mPost, "/settings/automation", s.handleSettingsAutomation},
		{mPost, "/settings/brokers/update", long(s.handleSettingsBrokersUpdate)},
		{mGet, "/settings/profiles/new", s.handleSettingsProfileNew},
		{mPost, "/settings/profiles/new", s.handleSettingsProfileNew},
		{mGet, "/settings/profiles/{profileID}/edit", s.handleSettingsProfileEdit},
		{mPost, "/settings/profiles/{profileID}/edit", s.handleSettingsProfileEdit},
		{mPost, "/settings/profiles/{profileID}/delete", s.handleSettingsProfileDelete},

		{mGet, "/todo", s.handleTodo},
		{mGet, "/todo/replies", s.pipelinePage("responses", "Replies", "Every reply Delistd has read, newest first")},
		{mGet, "/pipeline/responses/{responseID}", s.handleResponseReview},
		{mPost, "/pipeline/responses/{responseID}/reply-adid", long(s.handleAdIDReply)},
		{mPost, "/pipeline/responses/{responseID}/refuse-id", long(s.handleIDRefusal)},
		{mPost, "/automation/approve", s.handleAutomationApprove},

		{mGet, "/handoff", s.handleHandoff},
		{mGet, "/handoff/{id}/frame", s.handleHandoffFrame},
		{mPost, "/handoff/{id}/input", s.handleHandoffInput},
		{mPost, "/handoff/{id}/file", long(s.handleHandoffFile)},

		{mGet, "/tasks/{taskID}", s.handleTaskDetail},
		{mGet, "/tasks/{taskID}/screenshot", s.handleTaskScreenshot},
		{mGet, "/tasks/{taskID}/helper", s.handleTaskHelper},
		{mPost, "/tasks/{taskID}/complete", s.handleTaskComplete},
		{mPost, "/tasks/{taskID}/skip", s.handleTaskSkip},
		{mPost, "/forms/{brokerID}/complete", s.handleFormComplete},
		{mPost, "/forms/{brokerID}/skip", s.handleFormSkip},

		// addresses from before 4.0
		{mGet, "/pipeline", handlePipelineMoved},
		{mGet, "/history", movedTo("/brokers/history")},
		{mGet, "/tasks", movedTo("/todo")},
		{mGet, "/forms", movedTo("/todo")},
		{mGet, "/automation", movedTo("/todo")},

		{mPost, "/oauth/start", long(s.handleOAuthStart)},
		{mGet, "/oauth/status", s.handleOAuthStatus},
	}
}

func (s *Server) setupRoutes() []route {
	return []route{
		{mGet, "/", s.handleSetupWelcome},
		{mGet, "/profile", s.handleSetupProfile},
		{mPost, "/profile", s.handleSetupProfile},
		{mGet, "/email", s.handleSetupEmail},
		{mPost, "/email", s.handleSetupEmail},
		{mGet, "/test", s.handleSetupTest},
		{mPost, "/test/send", long(s.handleSetupTestSend)},
		{mGet, "/complete", s.handleSetupComplete},
	}
}

func (s *Server) apiRoutes() []route {
	return []route{
		{mGet, "/brokers", s.handleAPIBrokers},
		{mGet, "/brokers/{brokerID}/status", s.handleAPIBrokerStatus},
		{mPost, "/brokers/{brokerID}/exclude", s.handleAPIExcludeBroker},
		{mPost, "/brokers/{brokerID}/include", s.handleAPIIncludeBroker},
		{mPost, "/brokers/{brokerID}/mark-sent", s.handleAPIMarkSent},
		{mPost, "/brokers/{brokerID}/mark-bounced", s.handleAPIMarkBounced},
		{mPost, "/brokers/{brokerID}/listing-check", s.handleAPIListingCheck},

		{mDelete, "/history/failed", s.handleAPIDeleteFailed},
		{mDelete, "/history", s.handleAPIDeleteAllHistory},

		{mPost, "/send/{brokerID}", long(s.handleAPISendOne)},
		{mPost, "/mark-sent", s.handleAPIMarkSentMany},
		{mGet, "/job/active", s.handleAPIJobActive},
		{mGet, "/job/{jobID}/status", s.handleAPIJobStatus},
		{mPost, "/job/{jobID}/cancel", s.handleAPIJobCancel},

		{mPost, "/pipeline/responses/{responseID}/reviewed", s.handleAPIResponseReviewed},
		{mPost, "/pipeline/responses/{responseID}/type", s.handleAPIResponseType},
		{mPost, "/pipeline/responses/{responseID}/confirm", long(s.handleAPIResponseConfirm)},
		{mPost, "/confirm-pending", long(s.handleAPIConfirmPending)},
		{mPost, "/inbox/scan", long(s.handleAPIInboxScan)},
		{mPost, "/inbox/rescan", long(s.handleAPIInboxRescan)},
		{mPost, "/inbox/reclassify", long(s.handleAPIReclassify)},
		{mPost, "/inbox/bounces", long(s.handleAPIBounces)},
		{mPost, "/inbox/bounces/clear", long(s.handleAPIBouncesClear)},
		{mPost, "/inbox/unmatched", long(s.handleAPIUnmatched)},
		{mPost, "/inbox/unmatched/attach", long(s.handleAPIUnmatchedAttach)},
		{mPost, "/profile", s.handleAPISwitchProfile},
		{mPost, "/lang", s.handleAPISetLang},
		{mPost, "/notices/ack", s.handleAPIAckNotice},
	}
}
