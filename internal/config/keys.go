// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"net/mail"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/social"
)

// BuiltinTemplates are the request templates that ship with Delistd
// (internal/template/templates); options.template also accepts "custom".
var BuiltinTemplates = func() []string {
	t := []string{"gdpr", "ccpa", "cpa", "generic"}
	for _, l := range LocalLaws {
		t = append(t, l.ID)
	}
	return t
}()

// KeyType says how a registry key's value is written on the command line.
type KeyType string

const (
	KeyString KeyType = "string"
	KeyInt    KeyType = "int"
	KeyBool   KeyType = "bool"
	KeyList   KeyType = "list" // comma-separated
)

// Key is one user-editable config.yaml setting, addressed by its dotted
// path. The CLI's `config` command and the parity tests work from this list,
// so a new setting is either added here or on exemptKeys.
type Key struct {
	Name string
	Type KeyType
	Help string
	Get  func(*Config) string
	// Set parses and checks value, then stores it; the config is untouched
	// on error.
	Set func(*Config, string) error
}

// Keys is every setting `delistd config` can read and write, in the order
// `config list` prints them.
var Keys = []Key{
	enumKey("options.template", "Request template: "+strings.Join(BuiltinTemplates, ", ")+" or custom", func(c *Config) *string { return &c.Options.Template }, false,
		append(slices.Clone(BuiltinTemplates), "custom"), func(c *Config, v string) error {
			if v == "custom" && strings.TrimSpace(c.Options.CustomTemplate) == "" {
				return fmt.Errorf("set options.custom_template first, or pick a built-in template")
			}
			return nil
		}),
	textKey("options.custom_template", "Text of your own template (used when options.template is custom)", func(c *Config) *string { return &c.Options.CustomTemplate }),
	enumKey("options.send_mode", "smtp (Delistd sends) or manual (you send the rendered emails yourself); empty is smtp", func(c *Config) *string { return &c.Options.SendMode }, true,
		[]string{"smtp", "manual"}, nil),
	boolKey("options.dry_run", "Render the emails but send nothing", func(c *Config) *bool { return &c.Options.DryRun }),
	intKey("options.rate_limit_ms", "Pause between emails in milliseconds; 0 means the default (2000)", func(c *Config) *int { return &c.Options.RateLimitMs }, 0),
	boolKey("options.bcc_self", "Also send each letter to your own sending address, as a copy brokers don't see; halves the daily limit, because providers can count both", func(c *Config) *bool { return &c.Options.BCCSelf }),
	intKey("options.daily_send_limit", "Most emails sent in a rolling 24 hours", func(c *Config) *int { return &c.Options.DailySendLimit }, 1),
	intKey("options.resend_after_days", "Days before re-sending to a broker that confirmed deletion or holds no data; 0 means 180", func(c *Config) *int { return &c.Options.ResendAfterDays }, 0),
	enumKey("options.broker_list", "full (all brokers) or verified (hand-checked subset); empty is full", func(c *Config) *string { return &c.Options.BrokerList }, true,
		[]string{"full", "verified"}, nil),
	stringKey("options.broker_file", "Path to your own broker list", func(c *Config) *string { return &c.Options.BrokerFile }, func(v string) error {
		if _, err := os.Stat(v); err != nil {
			return fmt.Errorf("can't read %s: %w", v, err)
		}
		return nil
	}),
	listKey("options.regions", "Only send to these regions ("+strings.Join(broker.KnownRegions, ", ")+"); empty means all", func(c *Config) *[]string { return &c.Options.Regions }, true,
		func(v string) error {
			if !slices.Contains(broker.KnownRegions, v) {
				return fmt.Errorf("unknown region %q (use %s)", v, strings.Join(broker.KnownRegions, ", "))
			}
			return nil
		}),
	listKey("options.excluded_brokers", "Brokers to skip, by id or name", func(c *Config) *[]string { return &c.Options.ExcludedBrokers }, false, nil),
	listKey("options.excluded_categories", "Broker categories to skip, e.g. requires-id", func(c *Config) *[]string { return &c.Options.ExcludedCategories }, true, nil),

	boolKey("options.no_local_law", "Keep the GDPR letter even for a profile in a country with its own privacy law", func(c *Config) *bool { return &c.Options.NoLocalLaw }),
	boolKey("options.minimal_details", "Letters carry only name, email and country, no address, phone or date of birth", func(c *Config) *bool { return &c.Options.MinimalDetails }),
	englishCopyKey(),
	boolKey("options.followup", "Send a short follow-up letter, not a repeat, to a broker that never replied once its legal deadline has passed", func(c *Config) *bool { return &c.Options.FollowUp }),

	boolKey("options.ai_providers", "Also send the GDPR letter to AI companies (category ai-provider), which are skipped by default", func(c *Config) *bool { return &c.Options.AIProviders }),
	boolKey("options.b2b", "Also write to companies that hold only work contact details (marked b2b), which are skipped by default", func(c *Config) *bool { return &c.Options.B2B }),
	boolKey("options.update_notice", "Ask GitHub at most once a day whether newer lists are out and show a notice; nothing is installed until you run `delistd update`", func(c *Config) *bool { return &c.Options.UpdateNotice }),

	boolPtrKey("pipeline.browser_headless", "Run the automation browser without a window", func(c *Config) **bool { return &c.Pipeline.BrowserHeadless }, func(c *Config) bool { return c.Pipeline.Headless() }),
	intKey("pipeline.browser_timeout_sec", "Seconds allowed per browser operation", func(c *Config) *int { return &c.Pipeline.BrowserTimeoutSec }, 1),
	boolKey("schedule.enabled", "Let a running `delistd serve` run a cycle on the interval below", func(c *Config) *bool { return &c.Schedule.Enabled }),
	scheduleIntervalKey(),

	stringKey("email.from", "Address removal requests are sent from", func(c *Config) *string { return &c.Email.From }, checkAddress),
	stringKey("email.smtp.host", "SMTP server", func(c *Config) *string { return &c.Email.SMTP.Host }, nil),
	intKey("email.smtp.port", "SMTP port (465 is implicit TLS, others STARTTLS)", func(c *Config) *int { return &c.Email.SMTP.Port }, 1),
	stringKey("email.smtp.username", "SMTP login", func(c *Config) *string { return &c.Email.SMTP.Username }, nil),
	boolPtrKey("email.smtp.use_tls", "Encrypt the SMTP connection (false only for a local relay without a login)", func(c *Config) **bool { return &c.Email.SMTP.UseTLS }, func(c *Config) bool { return c.Email.SMTP.TLS() }),

	inboxEnabledKey(),
	stringKey("inbox.provider", "Mail provider preset that fills the server and port", func(c *Config) *string { return &c.Inbox.Provider }, func(v string) error {
		if _, ok := ProviderByID(v); !ok {
			return fmt.Errorf("unknown provider %q", v)
		}
		return nil
	}),
	stringKey("inbox.server", "IMAP server", func(c *Config) *string { return &c.Inbox.Server }, nil),
	intKey("inbox.port", "IMAP port (993 is implicit TLS, others STARTTLS)", func(c *Config) *int { return &c.Inbox.Port }, 1),
	stringKey("inbox.email", "Mailbox login", func(c *Config) *string { return &c.Inbox.Email }, nil),
	stringKey("inbox.folder", "Mailbox folder scanned for replies; empty means INBOX", func(c *Config) *string { return &c.Inbox.Folder }, checkFolder),
	boolKey("inbox.auto_archive", "Move processed replies to the archive folder", func(c *Config) *bool { return &c.Inbox.AutoArchive }),
	stringKey("inbox.archive_folder", "Folder processed replies move to; empty means Delistd", func(c *Config) *string { return &c.Inbox.ArchiveFolder }, checkFolder),
	stringKey("inbox.auth_server_id", "Name your mail server puts in Authentication-Results, if replies are never treated as verified; empty for the usual providers", func(c *Config) *string { return &c.Inbox.AuthServerID }, checkFolder),
	enumKey("inbox.account_replies", "What a scan does with replies to account deletion emails: "+strings.Join(accountRepliesModes, ", ")+"; empty is folder", func(c *Config) *string { return &c.Inbox.AccountReplies }, true, accountRepliesModes, nil),

	boolPtrKey("social.enabled", "Show the account deletion checklist (the Accounts tab and `delistd social`)", func(c *Config) **bool { return &c.Social.Enabled }, func(c *Config) bool { return c.Social.On() }),
	listKey("social.categories", "Checklist categories shown by default ("+strings.Join(social.Categories, ", ")+"); empty means all", func(c *Config) *[]string { return &c.Social.Categories }, true,
		func(v string) error {
			if !slices.Contains(social.Categories, v) {
				return fmt.Errorf("unknown category %q (use %s)", v, strings.Join(social.Categories, ", "))
			}
			return nil
		}),
	boolKey("social.email", "Allow account deletion emails from the checklist (sent only when you click Send)", func(c *Config) *bool { return &c.Social.Email }),
}

var accountRepliesModes = []string{AccountRepliesFolder, AccountRepliesLabel, AccountRepliesRead, AccountRepliesLeave}

// exemptKeys are config.yaml settings that are not in Keys: they carry
// secrets or have a flow of their own (profiles, passphrase, OAuth sign-in).
// The parity test fails on any yaml key that is in neither list.
var exemptKeys = []string{
	"profiles", "passphrase_protected",
	"options.notices_seen", // which one-off notices were dismissed: state, not a setting
	"email.smtp.password", "email.smtp.auth", "email.smtp.client_id",
	"inbox.password", "inbox.auth", "inbox.client_id",
}

// ExemptKeys lists the yaml keys `config` deliberately does not handle.
func ExemptKeys() []string { return slices.Clone(exemptKeys) }

// LookupKey finds a registry key by its dotted name.
func LookupKey(name string) (Key, bool) {
	for _, k := range Keys {
		if k.Name == name {
			return k, true
		}
	}
	return Key{}, false
}

func checkAddress(v string) error {
	if _, err := mail.ParseAddress(v); err != nil {
		return fmt.Errorf("%q is not an email address", v)
	}
	return nil
}

func checkFolder(v string) error {
	if strings.ContainsAny(v, "\r\n\x00") {
		return fmt.Errorf("a folder name can't contain line breaks")
	}
	return nil
}

func stringKey(name, help string, p func(*Config) *string, check func(string) error) Key {
	return Key{Name: name, Type: KeyString, Help: help,
		Get: func(c *Config) string { return *p(c) },
		Set: func(c *Config, v string) error {
			v = strings.TrimSpace(v)
			if check != nil && v != "" {
				if err := check(v); err != nil {
					return err
				}
			}
			*p(c) = v
			return nil
		}}
}

// textKey is a string that keeps its inner whitespace (a template body).
func textKey(name, help string, p func(*Config) *string) Key {
	k := stringKey(name, help, p, nil)
	k.Set = func(c *Config, v string) error {
		*p(c) = strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n"))
		return nil
	}
	return k
}

// enumKey is a string limited to values; blankOK also allows "" (the default).
// after, if set, runs on the new value before it is stored.
func enumKey(name, help string, p func(*Config) *string, blankOK bool, values []string, after func(*Config, string) error) Key {
	return Key{Name: name, Type: KeyString, Help: help,
		Get: func(c *Config) string { return *p(c) },
		Set: func(c *Config, v string) error {
			v = strings.ToLower(strings.TrimSpace(v))
			if (!blankOK || v != "") && !slices.Contains(values, v) {
				return fmt.Errorf("%q is not one of %s", v, strings.Join(values, ", "))
			}
			if after != nil {
				if err := after(c, v); err != nil {
					return err
				}
			}
			*p(c) = v
			return nil
		}}
}

func intKey(name, help string, p func(*Config) *int, min int) Key {
	return Key{Name: name, Type: KeyInt, Help: help,
		Get: func(c *Config) string { return strconv.Itoa(*p(c)) },
		Set: func(c *Config, v string) error {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < min {
				return fmt.Errorf("%q is not a whole number of at least %d", v, min)
			}
			*p(c) = n
			return nil
		}}
}

// scheduleIntervalKey is the hours between automatic cycles: one that fits
// evenly into a day, so the OS job's slots repeat at the same times.
func scheduleIntervalKey() Key {
	help := "Hours between automatic cycles (" + strings.Trim(strings.Join(strings.Fields(fmt.Sprint(IntervalChoices)), ", "), "[]") + "); 0 means the default of 6. An installed OS job needs `delistd schedule install` again"
	return Key{Name: "schedule.interval_hours", Type: KeyInt, Help: help,
		Get: func(c *Config) string { return strconv.Itoa(c.Schedule.IntervalHours) },
		Set: func(c *Config, v string) error {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || (n != 0 && !slices.Contains(IntervalChoices, n)) {
				return fmt.Errorf("%q is not one of %v (or 0 for the default)", v, IntervalChoices)
			}
			c.Schedule.IntervalHours = n
			return nil
		}}
}

func parseBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "yes", "on", "1":
		return true, nil
	case "false", "no", "off", "0":
		return false, nil
	}
	return false, fmt.Errorf("%q is not true or false", v)
}

func boolKey(name, help string, p func(*Config) *bool) Key {
	return Key{Name: name, Type: KeyBool, Help: help,
		Get: func(c *Config) string { return strconv.FormatBool(*p(c)) },
		Set: func(c *Config, v string) error {
			b, err := parseBool(v)
			if err != nil {
				return err
			}
			*p(c) = b
			return nil
		}}
}

// boolPtrKey is for settings stored as *bool so an explicit false survives
// loading; get gives the effective value when it is unset.
func boolPtrKey(name, help string, p func(*Config) **bool, get func(*Config) bool) Key {
	return Key{Name: name, Type: KeyBool, Help: help,
		Get: func(c *Config) string { return strconv.FormatBool(get(c)) },
		Set: func(c *Config, v string) error {
			b, err := parseBool(v)
			if err != nil {
				return err
			}
			*p(c) = &b
			return nil
		}}
}

func listKey(name, help string, p func(*Config) *[]string, lower bool, check func(string) error) Key {
	return Key{Name: name, Type: KeyList, Help: help,
		Get: func(c *Config) string { return strings.Join(*p(c), ",") },
		Set: func(c *Config, v string) error {
			var out []string
			for _, s := range strings.Split(v, ",") {
				if s = strings.TrimSpace(s); s == "" {
					continue
				}
				if lower {
					s = strings.ToLower(s)
				}
				if check != nil {
					if err := check(s); err != nil {
						return err
					}
				}
				out = append(out, s)
			}
			*p(c) = out
			return nil
		}}
}

// inboxEnabledKey refuses to switch monitoring on before there is a mailbox to
// watch; the password is set through the Settings page or `init`.
func inboxEnabledKey() Key {
	k := boolKey("inbox.enabled", "Watch the inbox for broker replies (needs inbox.email and a server or provider)", func(c *Config) *bool { return &c.Inbox.Enabled })
	set := k.Set
	k.Set = func(c *Config, v string) error {
		if b, err := parseBool(v); err == nil && b && (c.Inbox.Email == "" || (c.Inbox.Server == "" && c.Inbox.Provider == "")) {
			return fmt.Errorf("set inbox.email and inbox.server (or inbox.provider) first")
		}
		return set(c, v)
	}
	return k
}

// englishCopyKey is options.english_copy. Blank or "none" turns it off.
func englishCopyKey() Key {
	return Key{Name: "options.english_copy", Type: KeyList,
		Help: "Letter kinds that also carry the English text after a translated letter (" + strings.Join(EnglishCopyKinds, ", ") + "); off by default, empty or none turns it off",
		Get: func(c *Config) string {
			var out []string
			for _, k := range EnglishCopyKinds {
				if c.Options.EnglishCopyFor(k) {
					out = append(out, k)
				}
			}
			return strings.Join(out, ",")
		},
		Set: func(c *Config, v string) error {
			var out []string
			for _, s := range strings.Split(strings.ToLower(v), ",") {
				s = strings.TrimSpace(s)
				if s == "" || s == "none" {
					continue
				}
				if err := checkEnglishKind(s); err != nil {
					return err
				}
				if !slices.Contains(out, s) {
					out = append(out, s)
				}
			}
			c.Options.EnglishCopy = out
			return nil
		}}
}

func checkEnglishKind(k string) error {
	if !slices.Contains(EnglishCopyKinds, k) {
		return fmt.Errorf("unknown kind %q (use %s)", k, strings.Join(EnglishCopyKinds, ", "))
	}
	return nil
}

func (o Options) CheckEnglishCopy() error {
	for _, k := range o.EnglishCopy {
		if err := checkEnglishKind(k); err != nil {
			return fmt.Errorf("options.english_copy: %w", err)
		}
	}
	return nil
}
