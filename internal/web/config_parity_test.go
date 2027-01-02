// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// webFields names, for each key `delistd config` can edit, the form control
// the web UI edits it with. The page text is searched for the control, so a
// key added to config.Keys without a field in the UI fails here.
var webFields = map[string]string{
	"options.template":             `name="template"`,
	"options.custom_template":      `name="custom_template"`,
	"options.send_mode":            `name="manual_send"`,
	"options.dry_run":              `name="dry_run"`,
	"options.rate_limit_ms":        `name="rate_limit_ms"`,
	"options.daily_send_limit":     `name="daily_send_limit"`,
	"options.resend_after_days":    `name="resend_after_days"`,
	"options.broker_list":          `name="broker_list"`,
	"options.broker_file":          `name="broker_file"`,
	"options.regions":              `name="regions"`,
	"options.excluded_brokers":     `name="excluded_brokers"`,
	"options.excluded_categories":  `name="excluded_categories"`,
	"options.no_local_law":         `name="local_law"`,
	"options.minimal_details":      `name="minimal_details"`,
	"options.followup":             `name="followup"`,
	"options.ai_providers":         `name="ai_providers"`,
	"options.b2b":                  `name="b2b"`,
	"options.bcc_self":             `name="bcc_self"`,
	"options.update_notice":        `name="update_notice"`,
	"options.english_copy":         `name="english_copy_removal"`,
	"pipeline.browser_headless":    `name="browser_headless"`,
	"pipeline.browser_timeout_sec": `name="browser_timeout_sec"`,
	"schedule.enabled":             `value="enable"`, // Automation: run while this app is open
	"schedule.interval_hours":      `name="interval_hours"`,
	"email.from":                   `name="mail_address"`,
	"email.smtp.host":              `name="smtp_host"`,
	"email.smtp.port":              `name="smtp_port"`,
	"email.smtp.username":          `name="mail_username"`,
	"email.smtp.use_tls":           `name="smtp_tls"`,
	"inbox.enabled":                `name="disable"`, // turned on by saving the form, off by its own button
	"inbox.provider":               `name="mail_provider"`,
	"inbox.server":                 `name="imap_host"`,
	"inbox.port":                   `name="imap_port"`,
	"inbox.email":                  `name="mail_address"`,
	"inbox.folder":                 `name="folder"`,
	"inbox.auto_archive":           `name="auto_archive"`,
	"inbox.archive_folder":         `name="archive_folder"`,
	"inbox.auth_server_id":         `name="auth_server_id"`,
	"inbox.account_replies":        `name="account_replies"`,
	"social.enabled":               `name="enabled"`,
	"social.categories":            `name="categories"`,
	"social.email":                 `name="email" value="1"`,
}

func TestEveryConfigKeyHasAWebField(t *testing.T) {
	cfg := testConfig()
	cfg.Profiles[0].Country = "BR" // the local-law checkbox only shows for a country that has its own law
	cfg.Inbox = config.InboxConfig{Enabled: true, Email: "me@example.org", Server: "imap.example.org", Port: 993, Password: "x"}
	s := newTestServer(t, cfg)
	rec := do(t, s, http.MethodGet, "/settings", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /settings = %d", rec.Code)
	}
	page := rec.Body.String()
	// the shared SMTP account is edited by the setup wizard's email step
	smtp, err := os.ReadFile("templates/partials/mail-account.html")
	if err != nil {
		t.Fatal(err)
	}
	text := page + string(smtp)

	for _, k := range config.Keys {
		needle, ok := webFields[k.Name]
		if !ok {
			t.Errorf("%s has no entry in webFields: add the web control that edits it (or its absence is a gap to fix)", k.Name)
			continue
		}
		if !strings.Contains(text, needle) {
			t.Errorf("%s: the web UI has no %s", k.Name, needle)
		}
	}
	for name := range webFields {
		if _, ok := config.LookupKey(name); !ok {
			t.Errorf("webFields lists %s, which is not a config key", name)
		}
	}
}
