// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"html/template"
	"strconv"
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
)

// optField describes one control of the request-options form, drawn by
// partials/opt.html.
type optField struct {
	Label, ID, Name, Kind, Type, Value, Placeholder, Class string
	Attrs                                                  template.HTMLAttr // other attributes, as written
	Hint                                                   template.HTML
	Hint2                                                  string
	Options                                                []selectOption
}

const customFields = "{{.FullName}} {{.FirstName}} {{.LastName}} {{.Email}} {{.Address}} {{.City}} {{.State}} {{.ZipCode}} {{.Country}} {{.Phone}} {{.DateOfBirth}} {{.OtherNames}} {{.OtherEmails}} {{.OtherAddresses}} {{.OtherPhones}} {{.BrokerName}} {{.BrokerEmail}} {{.BrokerWebsite}} {{.BrokerOptOut}} {{.Date}} {{.Year}} {{.Month}}"

// optionFields lays out the request options in the order the form shows them.
// The checkbox for sending by hand and the region boxes sit between these and
// are drawn by the page itself.
func optionFields(cfg *config.Config) (before []optField, after []optField) {
	o := cfg.Options
	templates := make([]selectOption, 0, len(requestTemplates)+1)
	for _, t := range requestTemplates {
		templates = append(templates, selectOption{t, t, t == o.Template})
	}
	templates = append(templates, selectOption{"custom", "custom (your own text, below)", o.Template == "custom"})

	list := []selectOption{
		{"full", "full (all brokers)", o.BrokerList != "verified"},
		{"verified", "verified (hand-checked subset)", o.BrokerList == "verified"},
	}
	before = []optField{
		{Label: "Default Template", ID: "opt-template", Name: "template", Kind: "select", Options: templates,
			Hint:  "gdpr goes out in the broker's own language when a translation exists, otherwise in English. ccpa, cpa (Colorado), generic and custom are always English.",
			Hint2: "In California, use DROP first (privacy.ca.gov/drop): it is free and one request reaches every registered data broker. Delistd covers what DROP does not: brokers that are not registered, other states and companies that are not brokers."},
		{Label: "Custom template text", ID: "opt-custom", Name: "custom_template", Kind: "textarea", Value: o.CustomTemplate, Class: "font-mono text-xs",
			Placeholder: "Subject: Data erasure request\n\nTo {{.BrokerName}},\n...\n{{.FullName}}",
			Hint: template.HTML(`Used when the template above is "custom". An optional first line <code>Subject: ...</code> sets the subject. Fields: ` + //nolint:gosec // literal markup, no user input
				template.HTMLEscapeString(customFields))},
		{Label: "Rate Limit (ms between emails)", ID: "opt-rate", Name: "rate_limit_ms", Kind: "input", Type: "number", Attrs: `min="0"`, Value: strconv.Itoa(o.RateLimitMs),
			Hint: "Pause between sends, to stay under your provider's rate limits."},
	}
	after = []optField{
		{Label: "Daily send limit", ID: "opt-daily", Name: "daily_send_limit", Kind: "input", Type: "number", Attrs: `min="1"`, Value: strconv.Itoa(o.DailySendLimit),
			Hint: "Counted over a rolling 24 hours across every profile that sends from the same mailbox. Delistd stops there and the rest wait for the next run."},
		{Label: "Re-check confirmed brokers after (days)", ID: "opt-resend", Name: "resend_after_days", Kind: "input", Type: "number", Attrs: `min="0"`, Value: strconv.Itoa(o.ResendAfterDays),
			Hint: "How long a broker that confirmed deletion or holds no data is left alone before it is emailed again. 0 means 180. A broker that has not replied is asked again after 31 days."},
		{Label: "Broker list", ID: "opt-list", Name: "broker_list", Kind: "select", Options: list},
		{Label: "Excluded categories (comma-separated, e.g. requires-id)", ID: "opt-cats", Name: "excluded_categories", Kind: "input", Type: "text", Value: strings.Join(o.ExcludedCategories, ", ")},
		{Label: "Excluded brokers (comma-separated ids or names)", ID: "opt-excluded", Name: "excluded_brokers", Kind: "input", Type: "text", Value: strings.Join(o.ExcludedBrokers, ", ")},
		{Label: "Your own broker list (file path, optional)", ID: "opt-file", Name: "broker_file", Kind: "input", Type: "text", Value: o.BrokerFile, Placeholder: "/path/to/brokers.yaml"},
	}
	return before, after
}

// inboxFolderFields are the inbox form's folder settings: the folder to scan
// and the one processed replies move to, plus whether they move at all.
func inboxFolderFields(cfg *config.Config) (fields []formField, autoArchive bool) {
	in := config.InboxConfig{}
	if cfg != nil {
		in = cfg.Inbox
	}
	config.ApplyInboxDefaults(&in)
	return []formField{
		{Name: "folder", Label: "Folder to scan", Type: "text", Value: in.Folder, Placeholder: "INBOX",
			Hint: "The mailbox folder Delistd reads for broker replies. Use another folder if a mail filter moves them out of the inbox.", HintClass: hintSmall},
		{Name: "archive_folder", Label: "Archive folder", Type: "text", Value: in.ArchiveFolder, Placeholder: "Delistd",
			Hint: "Where processed replies move to when archiving is on. It is created if it doesn't exist.", HintClass: hintSmall},
		{Name: "auth_server_id", Label: "Server name in authentication results (optional)", Type: "text", Value: in.AuthServerID, Placeholder: "mx.example.org",
			Hint: "Only needed if replies from your mail server are never treated as verified: the name it puts in the Authentication-Results header. Leave empty for the usual providers.", HintClass: hintSmall},
	}, in.AutoArchive
}

// browserSettings is the browser-automation form's data.
type browserSettings struct {
	Headless bool
	Timeout  int
}

func browserSettingsView(cfg *config.Config) browserSettings {
	if cfg == nil {
		return browserSettings{Headless: true, Timeout: 30}
	}
	t := cfg.Pipeline.BrowserTimeoutSec
	if t == 0 {
		t = 30
	}
	return browserSettings{Headless: cfg.Pipeline.Headless(), Timeout: t}
}
