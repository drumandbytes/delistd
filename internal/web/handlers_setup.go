// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/email"
)

// Setup wizard handlers

func (s *Server) handleSetupWelcome(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Title": "Setup",
		"Step":  "welcome",
	}
	s.renderWithCSRF(w, r, "setup/welcome.html", data)
}

func (s *Server) handleSetupProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		limitFormBody(w, r)
		profile, errors := buildProfileFromForm(r)

		if len(errors) > 0 {
			data := map[string]interface{}{
				"Title":   "Setup - Profile",
				"Step":    "profile",
				"Profile": profile,
				"B2B":     r.FormValue("b2b") != "",
				"Errors":  errors,
			}
			s.renderWithCSRF(w, r, "setup/profile.html", data)
			return
		}

		// each request without a live session makes one; capped per client so a
		// flood can't evict a real user's session from the store
		if s.getSession(r) == nil && !s.rateLimiter.Allow(rateKey(r, "session")) {
			http.Error(w, "Too many setup attempts. Wait a moment and try again.", http.StatusTooManyRequests)
			return
		}

		// Store profile in secure server-side session (not cookie)
		session := s.getOrCreateSession(w, r)
		if session == nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}
		s.updateSession(r, func(sess *Session) {
			sess.Step = "email"
			sess.Profile = profile
			sess.B2B = r.FormValue("b2b") != ""
		})
		http.Redirect(w, r, "/setup/email", http.StatusFound)
		return
	}

	session := s.getSession(r)
	var profile config.Profile
	var b2b bool
	if session != nil {
		profile, b2b = session.Profile, session.B2B
	}
	if cfg := s.getConfig(); profile.FirstName == "" && cfg != nil && cfg.HasProfile() {
		profile, b2b = cfg.PrimaryProfile().Profile, cfg.Options.B2B // re-running setup: start from what's saved
	}
	data := map[string]interface{}{
		"Title":   "Setup - Profile",
		"Step":    "profile",
		"Profile": profile,
		"B2B":     b2b,
	}
	s.renderWithCSRF(w, r, "setup/profile.html", data)
}

func (s *Server) handleSetupEmail(w http.ResponseWriter, r *http.Request) {
	session := s.getSession(r)

	if session == nil || session.Profile.FirstName == "" {
		http.Redirect(w, r, "/setup/profile", http.StatusFound)
		return
	}

	// prefill and keep-blank-password from the saved account when re-running
	prev := session.Email
	if cfg := s.getConfig(); !prev.Configured() && cfg != nil {
		prev = cfg.Email
	}

	if r.Method == "POST" {
		limitFormBody(w, r)

		// "Skip - I'll send these myself" - no SMTP, jump straight to finish.
		if r.FormValue("manual") == "1" {
			s.updateSession(r, func(sess *Session) {
				sess.ManualSend = true
				sess.Step = "complete"
			})
			http.Redirect(w, r, "/setup/complete", http.StatusFound)
			return
		}

		form := readMailForm(r)
		if form.Username != "" {
			form.keepStored(prev.SMTP.Username, prev.SMTP.Password, prev.SMTP.Auth, prev.SMTP.ClientID,
				sameServer(form.SMTPHost, form.SMTPPort, prev.SMTP.Host, prev.SMTP.Port))
		}
		if errors := form.validate("smtp", true); len(errors) > 0 {
			data := map[string]interface{}{
				"Title":   "Setup - Email",
				"Step":    "email",
				"Profile": session.Profile,
				"Mail":    newMailFormView("smtp", form, errors),
			}
			s.renderWithCSRF(w, r, "setup/email.html", data)
			return
		}

		// Store email config in secure server-side session
		s.updateSession(r, func(sess *Session) {
			sess.Email = form.emailConfig()
			if !form.tlsSeen {
				sess.Email.SMTP.UseTLS = prev.SMTP.UseTLS
			}
			sess.Step = "test"
		})
		http.Redirect(w, r, "/setup/test", http.StatusFound)
		return
	}

	form := mailFormFromConfig(prev, nil)
	if form.Address == "" {
		form.Address = session.Profile.Email
	}
	view := newMailFormView("smtp", form, nil)
	if prev.SMTP.Password != "" {
		view.PasswordPlaceholder = "Leave blank to keep the current password"
	}
	data := map[string]interface{}{
		"Title":   "Setup - Email",
		"Step":    "email",
		"Profile": session.Profile,
		"Mail":    view,
	}
	s.renderWithCSRF(w, r, "setup/email.html", data)
}

func (s *Server) handleSetupTest(w http.ResponseWriter, r *http.Request) {
	session := s.getSession(r)

	if session == nil || session.Profile.FirstName == "" {
		http.Redirect(w, r, "/setup/profile", http.StatusFound)
		return
	}
	if !session.Email.Configured() {
		http.Redirect(w, r, "/setup/email", http.StatusFound)
		return
	}

	data := map[string]interface{}{
		"Title":   "Setup - Test",
		"Step":    "test",
		"Profile": session.Profile,
		"Email":   session.Email,
	}
	s.renderWithCSRF(w, r, "setup/test.html", data)
}

func (s *Server) handleSetupTestSend(w http.ResponseWriter, r *http.Request) {
	session := s.getSession(r)

	if session == nil || !session.Email.Configured() {
		writeFragment(w, http.StatusBadRequest, `<div class="text-error">Email not configured. Please go back to the email step.</div>`)
		return
	}

	sender := email.NewSMTPSender(session.Email.SMTP, session.Email.From)

	testMsg := email.Message{
		To:      session.Profile.Email,
		From:    session.Email.From,
		Subject: "Delistd Test Email",
		Body: fmt.Sprintf(`Hello %s,

This is a test email from Delistd to verify your email configuration is working correctly.

If you received this email, your setup is complete and you're ready to start sending data removal requests!

Best,
Delistd`, session.Profile.FirstName),
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	result := sender.Send(ctx, testMsg)
	if !result.Success {
		errMsg := "Unknown error"
		if result.Error != nil {
			errMsg = result.Error.Error()
		}
		_, _ = fmt.Fprintf(w, `
			<div class="alert alert-error">
				<strong>Test failed:</strong> %s
				<p class="mt-2 text-sm">Please check your email configuration and try again.</p>
			</div>
			<div class="mt-4">
				<a href="/setup/email" class="text-accent hover:underline font-medium">
					Back to Email Settings
				</a>
			</div>
		`, template.HTMLEscapeString(errMsg))
		return
	}

	_, _ = w.Write([]byte(`
		<div class="alert alert-success">
			<strong>Success!</strong> Test email sent to your address.
			<p class="mt-2 text-sm">Check your inbox (and spam folder) for the test message.</p>
		</div>
		<div class="mt-4">
			<a href="/setup/complete" class="btn btn-primary">
				Complete Setup
			</a>
		</div>
	`))
}

func (s *Server) handleSetupComplete(w http.ResponseWriter, r *http.Request) {
	session := s.getSession(r)

	if session == nil || session.Profile.FirstName == "" || (!session.Email.Configured() && !session.ManualSend) {
		http.Redirect(w, r, "/setup", http.StatusFound)
		return
	}

	// Re-running the wizard (Settings -> Edit Email Settings) updates the
	// existing config: only the primary profile, email and send mode change;
	// other profiles, inbox, options and schedule are kept.
	defer s.lockConfig()()
	cfg := &config.Config{
		Profiles: []config.NamedProfile{{ID: config.DefaultProfileID, Profile: session.Profile}},
		Options: config.Options{
			// gdpr, like the CLI's `init` default (EU-NOTES.md).
			Template:    "gdpr",
			RateLimitMs: 2000,
		},
	}
	if cur := s.getConfig(); cur != nil && cur.HasProfile() {
		updated := *cur
		primary := cur.PrimaryProfile().ID
		updated.Profiles = append([]config.NamedProfile(nil), cur.GetProfiles()...)
		for i := range updated.Profiles {
			if updated.Profiles[i].ID == primary {
				updated.Profiles[i].Profile = applyProfileForm(updated.Profiles[i].Profile, session.Profile)
			}
		}
		cfg = &updated
	} else {
		// the "New: account deletion checklist" question is for upgrades
		cfg.Social.Enabled = new(true)
		if dpa.InGDPRArea(session.Profile.Country) {
			// A new European setup starts with European and worldwide brokers;
			// the first-send card offers the rest.
			cfg.Options.Regions = []string{"eu"}
		}
	}
	cfg.Options.B2B = session.B2B
	cfg.Email = session.Email
	cfg.Options.SendMode = ""
	if session.ManualSend {
		cfg.Options.SendMode = "manual"
		cfg.Email = config.EmailConfig{}
	}

	if err := s.saveConfig(cfg); err != nil {
		data := map[string]interface{}{
			"Title": "Setup - Error",
			"Error": err.Error(),
		}
		s.renderWithCSRF(w, r, "setup/complete.html", data)
		return
	}

	s.config.Store(cfg)

	// Clear session - credentials are now saved to config file
	s.clearSession(w, r)

	data := map[string]interface{}{
		"Title":   "Setup Complete",
		"Step":    "complete",
		"Profile": session.Profile,
	}
	s.renderWithCSRF(w, r, "setup/complete.html", data)
}

// Secure session helpers - credentials stored server-side only
// Cookie contains only an opaque session ID, never credentials

func (s *Server) getOrCreateSession(w http.ResponseWriter, r *http.Request) *Session {
	// Check for existing session
	cookie, err := r.Cookie("delistd_session")
	if err == nil && cookie.Value != "" {
		session := s.sessions.Get(cookie.Value)
		if session != nil {
			return session
		}
	}

	sessionID, err := s.sessions.Create()
	if err != nil {
		return nil
	}

	// Set secure session cookie (ID only, no credentials)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // setup-session ID on a localhost HTTP UI; HttpOnly and SameSite=Strict are set
		Name:     "delistd_session",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   1800, // 30 minutes
		HttpOnly: true,
		Secure:   secureCookie(r),
		SameSite: http.SameSiteStrictMode,
	})

	// Attach to the incoming request too: handleSetupProfile calls
	// updateSession(r) right after this, and on a fresh install r has no
	// session cookie yet - without this the profile never persists and the
	// wizard loops back to step one.
	r.AddCookie(&http.Cookie{Name: "delistd_session", Value: sessionID}) //nolint:gosec // setup-session ID on a localhost HTTP UI; HttpOnly and SameSite=Strict are set

	return s.sessions.Get(sessionID)
}

func (s *Server) getSession(r *http.Request) *Session {
	cookie, err := r.Cookie("delistd_session")
	if err != nil || cookie.Value == "" {
		return nil
	}
	return s.sessions.Get(cookie.Value)
}

func (s *Server) updateSession(r *http.Request, updateFn func(*Session)) bool {
	cookie, err := r.Cookie("delistd_session")
	if err != nil || cookie.Value == "" {
		return false
	}
	return s.sessions.Update(cookie.Value, updateFn)
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("delistd_session")
	if err == nil && cookie.Value != "" {
		s.sessions.Delete(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{ //nolint:gosec // setup-session ID on a localhost HTTP UI; HttpOnly and SameSite=Strict are set
		Name:     "delistd_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secureCookie(r),
		SameSite: http.SameSiteStrictMode,
	})
}
