// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"slices"
	"strings"
	"time"
)

// Letter kinds options.english_copy accepts.
const (
	CopyRemoval   = "removal"
	CopyFollowUp  = "followup"
	CopyComplaint = "complaint"
)

// EnglishCopyKinds is every valid options.english_copy entry.
var EnglishCopyKinds = []string{CopyRemoval, CopyFollowUp, CopyComplaint}

// EnglishCopyFor reports whether kind is listed; the feature is off by default.
func (o Options) EnglishCopyFor(kind string) bool { return slices.Contains(o.EnglishCopy, kind) }

// EffectiveDailyLimit is how many letters may go out per rolling 24 hours.
// Providers can count each recipient, so a copy to yourself halves it.
func (o Options) EffectiveDailyLimit() int {
	limit := o.DailySendLimit
	if limit <= 0 {
		limit = DefaultDailySendLimit
	}
	if o.BCCSelf {
		limit = max(1, limit/2)
	}
	return limit
}

// ResendRecheck is ResendAfterDays as a duration; 0 lets the history package
// pick its default.
func (o Options) ResendRecheck() time.Duration {
	return time.Duration(o.ResendAfterDays) * 24 * time.Hour
}

// Options are the sending and broker-selection settings.
type Options struct {
	Template string `yaml:"template"` // gdpr, ccpa, cpa, generic, a local-law template (incl. ukgdpr) or custom
	// NoLocalLaw keeps the GDPR letter for profiles in a country that has its
	// own law template (see LocalLawTemplate).
	NoLocalLaw bool `yaml:"no_local_law,omitempty"`
	// MinimalDetails sends only name, email and country in the letters; a broker
	// that needs more will say so.
	MinimalDetails bool `yaml:"minimal_details,omitempty"`
	// FollowUp sends a short follow-up letter, instead of repeating the request,
	// to a broker that has not replied at all once the legal deadline of its
	// last GDPR, UK GDPR or KVKK request, or the 30 days asked for in its last
	// Australian one, has passed. Default off.
	FollowUp bool `yaml:"followup,omitempty"`
	// EnglishCopy lists the letter kinds that carry the English version after
	// the local text when the letter is not written in English. Empty (the
	// default) means none.
	EnglishCopy []string `yaml:"english_copy,omitempty"`
	// AIProviders opts in to the ai-provider brokers (OpenAI, Anthropic and
	// the like). Off by default: most users never used these services and a
	// sent letter cannot be recalled.
	AIProviders bool `yaml:"ai_providers,omitempty"`
	// B2B opts in to the brokers marked b2b, which hold people only in their
	// work role. Off by default.
	B2B bool `yaml:"b2b,omitempty"`
	// UpdateNotice asks GitHub once a day whether newer lists are out and says
	// so. Off by default: without it Delistd connects only when asked to.
	UpdateNotice bool `yaml:"update_notice,omitempty"`
	// NoticesSeen lists the one-off notices the user has dismissed.
	NoticesSeen []string `yaml:"notices_seen,omitempty"`
	// CustomTemplate is the body of the user-written "custom" template (Go
	// text/template with the built-in fields); an optional first line
	// "Subject: ..." sets the subject. Used when Template is "custom".
	CustomTemplate string `yaml:"custom_template,omitempty"`
	// SendMode is "" or "smtp" (Delistd sends over the SMTP account) or "manual":
	// Delistd renders the emails for you to send and record with `mark-sent`,
	// and needs no email: block, for people who won't share mailbox credentials.
	SendMode    string `yaml:"send_mode,omitempty"`
	DryRun      bool   `yaml:"dry_run,omitempty"` // render only, send nothing
	RateLimitMs int    `yaml:"rate_limit_ms"`     // pause between emails
	// DailySendLimit caps sends per rolling 24h to stay under the provider's
	// limit; 0 means DefaultDailySendLimit. --ignore-daily-limit bypasses it.
	DailySendLimit int `yaml:"daily_send_limit,omitempty"`
	// BCCSelf also delivers every letter to the address it is sent from, for
	// providers that keep no copy of SMTP mail in Sent. Off by default. Read the
	// limit through EffectiveDailyLimit: the copy counts towards it.
	BCCSelf bool `yaml:"bcc_self,omitempty"`
	// ResendAfterDays is how long a broker that confirmed deletion or holds no
	// data is left alone before a re-check; 0 means 180. Brokers still waiting
	// on a reply are not asked again for 31 days regardless.
	ResendAfterDays int `yaml:"resend_after_days,omitempty"`
	// BrokerList is "" or "full" (the default) or "verified"
	// (data/brokers-verified.yaml). `send --list` overrides it; BrokerFile and
	// --brokers win over it.
	BrokerList string `yaml:"broker_list,omitempty"`
	// BrokerFile points the commands that send at your own list, like the
	// global --brokers flag (which still wins) and ahead of BrokerList.
	BrokerFile      string   `yaml:"broker_file,omitempty"`
	Regions         []string `yaml:"regions,omitempty"`          // restrict to these regions
	ExcludedBrokers []string `yaml:"excluded_brokers,omitempty"` // by ID or name
	// ExcludedCategories skips brokers by category (case-insensitive), e.g.
	// requires-id for those that demand an ID document.
	ExcludedCategories []string `yaml:"excluded_categories,omitempty"`
}

// IsManualSend reports whether Delistd only renders the emails and never
// transmits them.
func (c *Config) IsManualSend() bool {
	return strings.EqualFold(c.Options.SendMode, "manual")
}

// Pipeline holds the browser-automation settings.
type Pipeline struct {
	// BrowserHeadless is a pointer so an explicit false survives loading;
	// read it through Headless().
	BrowserHeadless   *bool `yaml:"browser_headless,omitempty"`
	BrowserTimeoutSec int   `yaml:"browser_timeout_sec"` // per browser operation
}

// Headless is the effective setting: true unless the config says false.
func (p Pipeline) Headless() bool { return p.BrowserHeadless == nil || *p.BrowserHeadless }

// Schedule is the in-app fallback for automated cycles when no OS job is installed.
type Schedule struct {
	// Enabled makes a running `delistd serve` run a cycle every 6 hours. It is
	// ignored while the OS job is installed.
	Enabled bool `yaml:"enabled,omitempty"`
	// IntervalHours is how often a cycle runs, in every mode: one of
	// IntervalChoices, 0 meaning the default of 6. An installed OS job keeps
	// its old slots until `delistd schedule install` runs again.
	IntervalHours int `yaml:"interval_hours,omitempty"`
}

// IntervalChoices are the hours between cycles that fit evenly into a day,
// so the OS job's slots land on the same times every day.
var IntervalChoices = []int{1, 2, 3, 4, 6, 8, 12, 24}

// DefaultIntervalHours is six rather than 24: the send cap is a rolling 24h
// window, so a run exactly a day after the last one sends nothing.
const DefaultIntervalHours = 6

// Hours is the hours between cycles; a value that is not one of
// IntervalChoices means the default.
func (s Schedule) Hours() int {
	if !slices.Contains(IntervalChoices, s.IntervalHours) {
		return DefaultIntervalHours
	}
	return s.IntervalHours
}
