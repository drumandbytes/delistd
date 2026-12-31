// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/schedule"
	"github.com/go-chi/chi/v5"
)

func (s *Server) handleAPISendOne(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Rate limiting - prevent abuse of email sending
	if !s.rateLimiter.Allow(rateKey(r, "send")) {
		writeFragment(w, http.StatusTooManyRequests, `<span class="text-warning">Rate limit exceeded. Please wait a moment before sending more emails.</span>`)
		return
	}

	brokerID := chi.URLParam(r, "brokerID")

	br := s.brokerFor(r, brokerID)
	if br == nil {
		writeFragment(w, http.StatusNotFound, `<span class="text-error">Broker not found</span>`)
		return
	}

	// No country check: clicking Send on this broker names it, which the CLI
	// also treats as deliberate (e.g. a past address in another country).

	cfg := s.getConfig()
	if cfg == nil {
		writeFragment(w, http.StatusBadRequest, `<span class="text-error">Email not configured. <a href="/setup" class="underline">Configure now</a></span>`)
		return
	}

	activeProfile := s.activeProfile(r)
	emailCfg := cfg.EmailForProfile(activeProfile)
	if !emailCfg.Configured() {
		writeFragment(w, http.StatusBadRequest, `<span class="text-error">Email not configured. <a href="/setup" class="underline">Configure now</a></span>`)
		return
	}

	if cfg.Options.DryRun {
		writeFragment(w, http.StatusBadRequest, `<span class="text-warning">Web sending is disabled while options.dry_run is true.</span>`)
		return
	}

	if s.sendGated(cfg, activeProfile.ID) {
		writeFragment(w, http.StatusConflict, `<span class="text-warning">`+sendGateMessage+`</span>`)
		return
	}
	if br.Email == "" {
		writeFragment(w, http.StatusBadRequest, `<span class="text-warning">No email on file - needs manual follow-up (check for an opt-out form/portal)</span>`)
		return
	}

	// Held for the send, so a cycle or a bulk send can't pick this broker too.
	s.cycleMu.Lock()
	release, locked, lockErr := schedule.TryLock(s.dataDir)
	busy := lockErr != nil || !locked || s.cycleRunning || s.jobManager.GetActive(activeProfile.ID) != nil
	s.cycleMu.Unlock()
	if busy {
		if locked {
			release()
		}
		writeFragment(w, http.StatusConflict, `<span class="text-warning">A send is running right now. Try again once it finishes.</span>`)
		return
	}
	defer release()

	// Same rules as a bulk send: exclusions, regions and the resend cooldown.
	if len(s.listBrokers(activeProfile.ID, brokerQuery{Status: "eligible", Only: []string{br.ID}, AllCountries: true})) == 0 {
		writeFragment(w, http.StatusConflict, `<span class="text-warning">Not sent: excluded, outside your regions, or still inside the wait after its last request.</span>`)
		return
	}
	if s.historyStore != nil {
		limit := effectiveDailyLimit(cfg)
		if n, err := s.historyStore.CountSentSinceProfiles(cfg.MailboxProfileIDs(activeProfile), time.Now().Add(-24*time.Hour)); err == nil && n >= limit {
			writeFragment(w, http.StatusConflict, fmt.Sprintf(`<span class="text-warning">Daily limit of %d emails reached. Try again later.</span>`, limit))
			return
		}
	}

	sender := email.NewSMTPSender(emailCfg.SMTP, emailCfg.From)

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	record, err := email.SendRemoval(ctx, sender, s.tmplEngine, email.ChooseLetter(s.historyStore, cfg.Options.FollowUp, cfg.RequestTemplate(activeProfile.Country), activeProfile.ID, *br, time.Now()), activeProfile, emailCfg.From, *br)
	if err != nil {
		_, _ = fmt.Fprintf(w, `<span class="text-error">Template error: %s</span>`, template.HTMLEscapeString(err.Error()))
		return
	}
	if err := s.recordSend(record); err != nil {
		// 409, not 5xx: htmx only swaps 4xx here, and an unseen message invites a second click
		msg := "The email was sent but could not be saved to history. Do not send it again."
		if record.Status == history.StatusUnconfirmed {
			msg = maybeSentNotRecordedMsg
		}
		writeFragment(w, http.StatusConflict, `<span class="text-error">`+msg+`</span>`)
		return
	}

	switch record.Status {
	case history.StatusSent:
		_, _ = w.Write([]byte(`<span class="badge badge-success">Sent</span>`))
	case history.StatusUnconfirmed:
		_, _ = fmt.Fprintf(w, `<span class="badge badge-warning" title="%s">May have been sent</span>`, template.HTMLEscapeString(record.Error))
	default:
		_, _ = fmt.Fprintf(w, `<span class="text-error" title="%s">Failed</span>`, template.HTMLEscapeString(record.Error))
	}
	// a broker that was just emailed loses its Send button
	if row, ok := s.brokerRow(activeProfile.ID, br.ID); ok {
		s.renderPartial(w, "partials/broker-actions-oob.html", row)
	}
}

// recordSend stores a send attempt, retrying a few times. A lost record means
// the broker is emailed again, so the caller must stop on the error. Only for
// callers that do not retry themselves (Batch does: it gets recordOnce).
func (s *Server) recordSend(record *history.Record) error {
	var err error
	for i := range 3 {
		if err = s.recordOnce(record); err == nil {
			return nil
		}
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	log.Printf("Error: failed to record send to %s in history: %v", record.BrokerID, err)
	return err
}

func (s *Server) recordOnce(record *history.Record) error {
	if s.historyStore == nil {
		return nil
	}
	return s.historyStore.Add(record)
}

func splitBrokerIDs(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' ' || r == '\t'
	})
}

// bulkQuery reads the filters shared by the send review page, bulk Mark sent and
// the drafts download from the form. An empty status becomes defaultStatus. The message is
// non-empty when the request names an unknown status or broker.
func (s *Server) bulkQuery(r *http.Request, defaultStatus string) (brokerQuery, string) {
	status := strings.ToLower(strings.TrimSpace(r.FormValue("status")))
	if status == "" {
		status = defaultStatus
	}
	if !history.IsSendFilter(status) {
		return brokerQuery{}, "Status must be eligible, never, failed, or all."
	}
	only := splitBrokerIDs(r.FormValue("broker_ids"))
	if unknown := s.brokers().UnknownIDs(only); len(unknown) > 0 {
		return brokerQuery{}, "Unknown broker IDs: " + strings.Join(unknown, ", ")
	}
	return brokerQuery{
		Search: r.FormValue("search"), Category: r.FormValue("category"), Region: r.FormValue("region"), Status: status,
		Only: only, Skip: splitBrokerIDs(r.FormValue("exclude_ids")),
	}, ""
}

// effectiveDailyLimit is the configured limit if positive, else the default.
// Shared by the banner and processSendJob so they can't disagree.
func effectiveDailyLimit(cfg *config.Config) int {
	if cfg != nil && cfg.Options.DailySendLimit > 0 {
		return cfg.Options.DailySendLimit
	}
	return config.DefaultDailySendLimit
}

// processSendJob runs in a background goroutine to send emails. It owns the
// cycle lock until it returns, even after Cancel marks the job cancelled, so
// a second bulk send or a cycle can't overlap a send still in flight.
func (s *Server) processSendJob(job *Job, toSend []BrokerWithStatus, sender *email.SMTPSender, release func()) {
	defer release()
	cfg := s.getConfig()

	// This runs in a background goroutine with no *http.Request to read the
	// active-profile cookie from, so the profile is fixed to whatever it
	// was when the job was created (job.ProfileID) - correct even if the
	// user switches the web UI's active profile mid-send.
	activeProfile, err := cfg.GetProfile(job.ProfileID)
	if err != nil {
		// The profile was removed after the job was created. Sending as
		// another profile would mail brokers in someone else's name.
		job.StopWithError("profile", fmt.Sprintf("Stopped: profile %q no longer exists. Nothing was sent.", job.ProfileID))
		log.Printf("Job stopped: profile %q no longer exists", job.ProfileID)
		return
	}

	// Respect the same daily_send_limit the CLI `send` command uses, so the
	// web UI and CLI don't disagree about how many emails/day is safe.
	dailyLimit := effectiveDailyLimit(cfg)
	job.SetDailyLimit(dailyLimit)

	// count the real rolling 24h (like the CLI's CountSentSince), or the limit
	// resets on every resume or second bulk send the same day
	alreadySentToday := 0
	if s.historyStore != nil {
		if n, err := s.historyStore.CountSentSinceProfiles(cfg.MailboxProfileIDs(activeProfile), time.Now().Add(-24*time.Hour)); err == nil {
			alreadySentToday = n
		} else {
			log.Printf("Warning: failed to check daily send count, limit will only cover this run: %v", err)
		}
	}

	budget := max(dailyLimit-alreadySentToday, 0)
	if job.ignoreLimit {
		budget = -1 // like send --ignore-daily-limit
		log.Printf("Job %s ignores the daily send limit", job.ID)
	}

	brokers := make([]broker.Broker, len(toSend))
	for i, b := range toSend {
		brokers[i] = b.Broker
	}
	rateLimitMs := cfg.Options.RateLimitMs
	if rateLimitMs == 0 {
		rateLimitMs = config.DefaultRateLimitMs
	}
	ctx, stop := context.WithCancel(job.Context())
	defer stop()
	batch := &email.Batch{
		Sender: sender, Engine: s.tmplEngine, Template: cfg.RequestTemplate(activeProfile.Country), FollowUp: cfg.Options.FollowUp, Profile: activeProfile, Store: s.historyStore,
		From:        cfg.EmailForProfile(activeProfile).From,
		RateLimit:   time.Duration(rateLimitMs) * time.Millisecond,
		SendTimeout: 30 * time.Second,
		Budget:      budget,
		Record:      s.recordOnce, // Batch retries and journals a lost record itself
		Before:      func(_ int, b broker.Broker, sent, failed int) { job.Update(sent, failed, b.Name, b.ID) },
		After: func(a email.Attempt) {
			job.Update(a.Sent, a.Failed, a.Broker.Name, a.Broker.ID)
			if a.Record != nil && a.Record.Status == history.StatusUnconfirmed {
				job.AddUnconfirmed()
			}
			if a.RecordErr != nil {
				// Unrecorded sends would be repeated next run: stop now.
				went := "It was sent"
				if a.Record.Status == history.StatusUnconfirmed {
					went = "It may have been sent"
				}
				job.StopWithError("history", fmt.Sprintf("Stopped: could not save the send to %s in the history (%v). %s, so don't resend it.", a.Broker.Name, a.RecordErr, went))
				stop()
			}
		},
	}
	res := batch.Run(ctx, brokers)

	switch res.Stop {
	case email.StopDailyLimit:
		next := "Press Review and send again tomorrow for the rest, or turn on automation in Settings."
		if s.inAppScheduling() || s.osInstalled() {
			next = "Automation will send the rest once the limit frees up."
		}
		job.Pause(res.Sent, fmt.Sprintf("Daily limit of %d emails reached. %d brokers remaining. %s", dailyLimit, res.Left, next))
		log.Printf("Job paused: daily limit of %d reached (%d already sent today, %d this run), %d remaining", dailyLimit, alreadySentToday, res.Sent, res.Left)
	case email.StopAuth:
		job.StopWithError("auth", "Stopped due to repeated authentication failures. Your email provider may have rate-limited or blocked your account. Please check your email settings and try again later.")
		log.Printf("Job stopped: repeated auth failures after %d sent, %d failed", res.Sent, res.Failed)
	case email.StopCancelled:
		// whoever cancelled the job already set its status
	default:
		job.Complete()
	}
}

func (s *Server) handleAPIJobActive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	job := s.jobManager.GetActive(s.activeProfile(r).ID)
	if job == nil {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"job": nil})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]any{"job": job})
}

func (s *Server) handleAPIJobStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	jobID := chi.URLParam(r, "jobID")
	job := s.jobManager.Get(jobID)
	if job != nil && job.ProfileID != s.activeProfile(r).ID {
		job = nil
	}

	if job == nil {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "job not found"})
		return
	}

	_ = json.NewEncoder(w).Encode(job)
}

// handleAPIJobCancel cancels a running job
func (s *Server) handleAPIJobCancel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	jobID := chi.URLParam(r, "jobID")
	job := s.jobManager.Get(jobID)
	if job != nil && job.ProfileID != s.activeProfile(r).ID {
		job = nil
	}

	if job == nil {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "job not found"})
		return
	}

	job.Cancel()
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "cancelled"})
}
