// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/schedule"
	emaTemplate "github.com/drumandbytes/delistd/internal/template"
)

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	s.renderSettings(w, r, nil)
}

// automationView is what the Settings "Automation" card shows.
type automationView struct {
	Supported bool // OS scheduler available on this platform
	Installed bool // OS job set up
	Enabled   bool // in-app scheduler turned on (schedule.enabled)
	Running   bool // a cycle holds the lock right now
	Every     string
	Hours     int // hours between cycles (schedule.interval_hours)
	Choices   []intervalChoice
	Last      *schedule.State
	LastVia   string
	Next      time.Time // zero when nothing is scheduled
	Message   string
	Success   bool
	Gated     bool // a profile has not done its first send yet
}

type intervalChoice struct {
	Hours    int
	Label    string // "every 6 hours"
	Selected bool
}

func (s *Server) automationView() automationView {
	v := automationView{
		Supported: schedule.Supported(),
		Installed: s.osInstalled(),
		Running:   s.cycleInProgress(),
	}
	if cfg := s.getConfig(); cfg != nil {
		v.Enabled = cfg.Schedule.Enabled
		v.Hours = cfg.Schedule.IntervalHours
		v.Gated = s.anySendGated(cfg)
	}
	v.Every, v.Hours = schedule.EveryFor(v.Hours), config.Schedule{IntervalHours: v.Hours}.Hours()
	for _, h := range config.IntervalChoices {
		v.Choices = append(v.Choices, intervalChoice{Hours: h, Label: schedule.EveryFor(h), Selected: h == v.Hours})
	}
	if st, err := schedule.LoadState(s.dataDir); err == nil && st != nil {
		v.Last = st
		v.LastVia = map[string]string{"os": "OS scheduler", "serve": "this web app", "once": "delistd auto --once", "loop": "delistd auto"}[st.Mode]
		if v.Enabled && !v.Installed {
			v.Next = st.LastRun.Add(schedule.IntervalFor(v.Hours))
		}
	}
	if v.Installed {
		v.Next = schedule.NextOSRunEvery(time.Now(), v.Hours)
	}
	return v
}

// handleSettingsAutomation handles the Automation card's buttons. These act
// on every profile: a cycle sends for all of them.
func (s *Server) handleSettingsAutomation(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		s.renderAutomationMessage(w, r, "Failed to parse form", false)
		return
	}

	switch r.FormValue("action") {
	case "enable", "install", "run":
		if s.anySendGated(s.getConfig()) {
			s.renderAutomationMessage(w, r, sendGateScheduleBlock, false)
			return
		}
	}

	switch r.FormValue("action") {
	case "enable", "disable":
		defer s.lockConfig()()
		cfg := s.getConfig()
		if cfg == nil {
			s.renderAutomationMessage(w, r, "Finish setup before turning on automation.", false)
			return
		}
		newCfg := *cfg
		newCfg.Schedule.Enabled = r.FormValue("action") == "enable"
		if err := s.saveConfig(&newCfg); err != nil {
			s.renderAutomationMessage(w, r, "Failed to save configuration: "+err.Error(), false)
			return
		}
		s.config.Store(&newCfg)
		if newCfg.Schedule.Enabled {
			s.renderAutomationMessage(w, r, "Automation is on. Delistd runs "+schedule.EveryFor(newCfg.Schedule.IntervalHours)+" while this web app is open.", true)
		} else {
			s.renderAutomationMessage(w, r, "In-app automation is off.", true)
		}

	case "interval":
		defer s.lockConfig()()
		cfg := s.getConfig()
		if cfg == nil {
			s.renderAutomationMessage(w, r, "Finish setup before changing the interval.", false)
			return
		}
		hours, err := strconv.Atoi(r.FormValue("interval_hours"))
		if err != nil || !slices.Contains(config.IntervalChoices, hours) {
			s.renderAutomationMessage(w, r, "Pick one of the listed intervals.", false)
			return
		}
		newCfg := *cfg
		newCfg.Schedule.IntervalHours = hours
		if err := s.saveConfig(&newCfg); err != nil {
			s.renderAutomationMessage(w, r, "Failed to save configuration: "+err.Error(), false)
			return
		}
		s.config.Store(&newCfg)
		msg := "Delistd now runs " + schedule.EveryFor(hours) + "."
		if s.osInstalled() {
			msg += " The scheduled job keeps its old times until you remove it and schedule it again."
		}
		s.renderAutomationMessage(w, r, msg, true)

	case "install":
		cfg := s.getConfig()
		if cfg == nil {
			s.renderAutomationMessage(w, r, "Finish setup before scheduling.", false)
			return
		}
		if !schedule.Supported() {
			s.renderAutomationMessage(w, r, "Your OS has no supported scheduler. Use the in-app option instead.", false)
			return
		}
		job, err := schedule.NewJob(cfg, s.configPath)
		if err == nil {
			err = s.installOS(job)
		}
		if err != nil {
			s.renderAutomationMessage(w, r, "Couldn't install the scheduled job: "+err.Error(), false)
			return
		}
		s.renderAutomationMessage(w, r, "Scheduled. Your OS now runs Delistd "+schedule.EveryFor(cfg.Schedule.IntervalHours)+", even when this web app is closed.", true)

	case "remove":
		if err := s.removeOS(); err != nil {
			s.renderAutomationMessage(w, r, "Couldn't remove the scheduled job: "+err.Error(), false)
			return
		}
		s.renderAutomationMessage(w, r, "Removed the scheduled job.", true)

	case "run":
		if s.getConfig() == nil {
			s.renderAutomationMessage(w, r, "Finish setup first.", false)
			return
		}
		if s.jobManager.AnyActive() || s.cycleInProgress() || !s.startCycle() {
			s.renderAutomationMessage(w, r, "Something is already sending. Try again once it finishes.", false)
			return
		}
		s.renderAutomationMessage(w, r, "Started a run. Refresh in a minute to see the result.", true)

	default:
		s.renderAutomationMessage(w, r, "Unknown action", false)
	}
}

func (s *Server) renderAutomationMessage(w http.ResponseWriter, r *http.Request, message string, success bool) {
	v := s.automationView()
	v.Message, v.Success = message, success
	s.renderSettings(w, r, map[string]interface{}{"Automation": v})
}

func (s *Server) handleSettingsInbox(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		s.renderSettingsWithMessage(w, r, "Failed to parse form", false)
		return
	}

	defer s.lockConfig()()
	cfg := s.getConfig()
	if cfg == nil {
		cfg = &config.Config{}
	}
	if r.FormValue("disable") == "1" { // the account stays saved, only the monitoring stops
		newCfg := *cfg
		newCfg.Inbox.Enabled = false
		if err := s.saveConfig(&newCfg); err != nil {
			s.renderSettingsWithMessage(w, r, "Failed to save configuration: "+err.Error(), false)
			return
		}
		s.config.Store(&newCfg)
		s.renderSettingsWithMessage(w, r, "Inbox monitoring turned off.", true)
		return
	}
	form := readMailForm(r)
	saved := cfg.Inbox
	config.ApplyInboxDefaults(&saved) // provider-only blocks have no server yet
	form.keepStored(cfg.Inbox.Email, cfg.Inbox.Password, cfg.Inbox.Auth, cfg.Inbox.ClientID,
		sameServer(form.IMAPHost, form.IMAPPort, saved.Server, saved.Port))
	errors := form.validate("imap", true)
	if len(errors) > 0 {
		s.renderSettings(w, r, map[string]interface{}{
			"InboxMessage": "Please fix the highlighted fields",
			"InboxSuccess": false,
			"InboxForm":    newMailFormView("imap", form, errors),
		})
		return
	}

	// Load-copy-mutate-store rather than mutating the struct returned by
	// getConfig() in place - a concurrent reader (another handler, or a
	// background send-job goroutine) may be holding that exact pointer.
	newCfg := *cfg
	inbox := *form.inboxConfig()
	// A post without the folder fields (an older page) keeps the saved ones.
	inbox.Folder, inbox.AutoArchive, inbox.ArchiveFolder = cfg.Inbox.Folder, cfg.Inbox.AutoArchive, cfg.Inbox.ArchiveFolder
	// Other forms own these (the checklist settings, config.yaml): keep them.
	inbox.AccountReplies, inbox.AuthServerID = cfg.Inbox.AccountReplies, cfg.Inbox.AuthServerID
	if r.Form.Has("auth_server_id") {
		inbox.AuthServerID = strings.TrimSpace(r.FormValue("auth_server_id"))
	}
	if r.Form.Has("folder") {
		inbox.Folder = strings.TrimSpace(r.FormValue("folder"))
		inbox.ArchiveFolder = strings.TrimSpace(r.FormValue("archive_folder"))
		inbox.AutoArchive = r.FormValue("auto_archive") == "1"
		if strings.ContainsAny(inbox.Folder+inbox.ArchiveFolder, "\r\n\x00") {
			s.renderSettings(w, r, map[string]interface{}{
				"InboxMessage": "Folder names can't contain line breaks",
				"InboxSuccess": false,
				"InboxForm":    newMailFormView("imap", form, nil),
			})
			return
		}
	}
	config.ApplyInboxDefaults(&inbox)
	newCfg.Inbox = inbox

	if err := s.saveConfig(&newCfg); err != nil {
		s.renderSettingsWithMessage(w, r, "Failed to save configuration: "+err.Error(), false)
		return
	}

	s.config.Store(&newCfg)

	s.renderSettingsWithMessage(w, r, "Inbox monitoring enabled successfully!", true)
}

// requestTemplates are the built-in email templates (internal/template/templates).
var requestTemplates = config.BuiltinTemplates

type regionChoice struct {
	Name    string
	Checked bool
}

// scopeChoice is one answer to "who should get your requests"; Value is the
// options.regions it saves, comma separated.
type scopeChoice struct {
	Value, Label, Custom string
	Checked              bool
}

func scopeChoices(cfg *config.Config) []scopeChoice {
	current := ""
	if cfg != nil {
		current = strings.Join(broker.ScopeRegions(cfg.Options.Regions), ",")
	}
	out := []scopeChoice{
		{Value: "", Label: "Every broker in the list"},
		{Value: "eu", Label: "Only brokers that handle European or worldwide data"},
		{Value: "us", Label: "Only brokers that handle US or worldwide data"},
	}
	for i := range out {
		if out[i].Value == current {
			out[i].Checked = true
			return out
		}
	}
	// a hand-written combination is offered as it is, so saving the form keeps it
	return append(out, scopeChoice{Value: current, Label: "Keep my own choice:", Custom: strings.ReplaceAll(current, ",", ", "), Checked: true})
}

type regionNote struct {
	Country string
	All, EU int
}

// regionNoteFor is the setup hint for a non-US profile with no regions set:
// what the default mails versus only EU. nil when it would say nothing.
func regionNoteFor(db *broker.BrokerDatabase, cfg *config.Config, profileCountry string) *regionNote {
	code, ok := country.Code(profileCountry)
	if cfg == nil || len(cfg.Options.Regions) > 0 || !ok || code == "US" {
		return nil
	}
	all, eu := db.RegionCounts(code)
	if all == eu {
		return nil
	}
	return &regionNote{Country: country.Name(code), All: all, EU: eu}
}

func (s *Server) handleSettingsOptions(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	fail := func(msg string) {
		s.renderSettings(w, r, map[string]interface{}{"OptionsMessage": msg, "OptionsSuccess": false})
	}
	if err := r.ParseForm(); err != nil {
		fail("Failed to parse form")
		return
	}
	defer s.lockConfig()()
	cfg := s.getConfig()
	if cfg == nil {
		fail("No configuration found - run setup first")
		return
	}
	custom := strings.TrimSpace(strings.ReplaceAll(r.FormValue("custom_template"), "\r\n", "\n"))
	tmpl := r.FormValue("template")
	if tmpl == emaTemplate.CustomName {
		if custom == "" {
			fail("Write the custom template text first, or pick a built-in template")
			return
		}
	} else if !slices.Contains(requestTemplates, tmpl) {
		fail("Unknown template")
		return
	}
	if custom != "" {
		if err := emaTemplate.CheckCustom(custom); err != nil {
			fail("Custom template: " + err.Error())
			return
		}
	}
	rate, err := strconv.Atoi(strings.TrimSpace(r.FormValue("rate_limit_ms")))
	if err != nil || rate < 0 {
		fail("Rate limit must be a non-negative number")
		return
	}
	daily, err := strconv.Atoi(strings.TrimSpace(r.FormValue("daily_send_limit")))
	if err != nil || daily < 1 {
		fail("Daily send limit must be a positive number")
		return
	}
	resendAfter := cfg.Options.ResendAfterDays // a post from an older page leaves it alone
	if r.Form.Has("resend_after_days") {
		if resendAfter, err = strconv.Atoi(strings.TrimSpace(r.FormValue("resend_after_days"))); err != nil || resendAfter < 0 {
			fail("Re-check interval must be a non-negative number of days")
			return
		}
	}
	list := r.FormValue("broker_list")
	if list != "full" && list != "verified" {
		fail("Broker list must be full or verified")
		return
	}
	if list == "full" {
		list = ""
	}
	var regions []string
	for _, reg := range strings.FieldsFunc(strings.Join(r.Form["regions"], ","), func(c rune) bool { return c == ',' }) {
		if !slices.Contains(broker.KnownRegions, reg) {
			fail("Unknown region")
			return
		}
		regions = append(regions, reg)
	}
	var cats []string
	for _, c := range strings.Split(r.FormValue("excluded_categories"), ",") {
		if c = strings.ToLower(strings.TrimSpace(c)); c != "" {
			cats = append(cats, c)
		}
	}
	var excluded []string
	for _, b := range strings.Split(r.FormValue("excluded_brokers"), ",") {
		if b = strings.TrimSpace(b); b != "" {
			excluded = append(excluded, b)
		}
	}
	brokerFile := strings.TrimSpace(r.FormValue("broker_file"))
	if brokerFile != "" {
		if _, err := os.Stat(brokerFile); err != nil {
			fail("Can't read the broker list file: " + brokerFile)
			return
		}
	}
	sendMode := ""
	if r.FormValue("manual_send") != "" {
		sendMode = "manual"
	} else if cfg.IsManualSend() && !cfg.Email.Configured() {
		fail("Add your email account in Settings → Email Configuration before turning off manual sending")
		return
	}
	newCfg := *cfg
	o := &newCfg.Options
	o.SendMode = sendMode
	if config.LocalLawTemplate(s.activeProfile(r).Country) != "" {
		o.NoLocalLaw = r.FormValue("local_law") == ""
	}
	o.Template, o.CustomTemplate, o.RateLimitMs, o.DailySendLimit = tmpl, custom, rate, daily
	o.ResendAfterDays = resendAfter
	o.Regions, o.BrokerList, o.ExcludedCategories = regions, list, cats
	o.DryRun = r.FormValue("dry_run") != ""
	o.MinimalDetails = r.FormValue("minimal_details") != ""
	o.FollowUp = r.FormValue("followup") != ""
	o.AIProviders = r.FormValue("ai_providers") != ""
	o.B2B = r.FormValue("b2b") != ""
	o.BCCSelf = r.FormValue("bcc_self") != ""
	if o.UpdateNotice = r.FormValue("update_notice") != ""; o.UpdateNotice {
		markListNoticeAsked(o) // turning it off again must not bring the question back
	}
	if r.Form.Has("english_copy_form") { // a post from an older page leaves it alone
		o.EnglishCopy = nil
		for _, k := range config.EnglishCopyKinds {
			if r.FormValue("english_copy_"+k) != "" {
				o.EnglishCopy = append(o.EnglishCopy, k)
			}
		}
	}
	if r.Form.Has("broker_file") { // a post from an older page leaves these alone
		o.BrokerFile, o.ExcludedBrokers = brokerFile, excluded
	}
	if err := s.saveConfig(&newCfg); err != nil {
		fail("Failed to save configuration: " + err.Error())
		return
	}
	s.config.Store(&newCfg)
	s.tmplEngine.SetMinimal(o.MinimalDetails)
	s.tmplEngine.SetEnglishCopy(o.EnglishCopyFor(config.CopyRemoval), o.EnglishCopyFor(config.CopyFollowUp))
	_ = s.tmplEngine.SetCustom(custom) // already validated by CheckCustom
	if list != cfg.Options.BrokerList || newCfg.Options.BrokerFile != cfg.Options.BrokerFile {
		if err := s.reloadBrokers(); err != nil {
			fail("Saved, but reloading the broker list failed: " + err.Error())
			return
		}
	}
	s.renderSettings(w, r, map[string]interface{}{"OptionsMessage": "Request options saved.", "OptionsSuccess": true})
}

func (s *Server) handleSettingsPipeline(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	fail := func(msg string) {
		s.renderSettings(w, r, map[string]interface{}{"PipelineMessage": msg, "PipelineSuccess": false})
	}
	if err := r.ParseForm(); err != nil {
		fail("Failed to parse form")
		return
	}
	timeout, err := strconv.Atoi(strings.TrimSpace(r.FormValue("browser_timeout_sec")))
	if err != nil || timeout < 1 || timeout > 3600 {
		fail("Browser timeout must be between 1 and 3600 seconds")
		return
	}
	headless := r.FormValue("browser_headless") != "false"
	defer s.lockConfig()()
	cfg := s.getConfig()
	if cfg == nil {
		fail("No configuration found - run setup first")
		return
	}
	newCfg := *cfg
	newCfg.Pipeline.BrowserHeadless, newCfg.Pipeline.BrowserTimeoutSec = &headless, timeout
	if err := s.saveConfig(&newCfg); err != nil {
		fail("Failed to save configuration: " + err.Error())
		return
	}
	s.config.Store(&newCfg)
	s.renderSettings(w, r, map[string]interface{}{"PipelineMessage": "Browser settings saved.", "PipelineSuccess": true})
}

func (s *Server) renderSettingsWithMessage(w http.ResponseWriter, r *http.Request, message string, success bool) {
	s.renderSettings(w, r, map[string]interface{}{
		"InboxMessage": message,
		"InboxSuccess": success,
	})
}

// renderSettings renders settings.html with the shared page data plus extra.
func (s *Server) renderSettings(w http.ResponseWriter, r *http.Request, extra map[string]interface{}) {
	cfg := s.getConfig()
	data := map[string]interface{}{
		"Title":       "Settings",
		"Config":      cfg,
		"Automation":  s.automationView(),
		"InboxForm":   inboxFormView(cfg),
		"BrokerCount": s.brokerTotal(),
		"OwnBrokers":  ownBrokerCount(),
		"Templates":   requestTemplates,
		"Scopes":      scopeChoices(cfg),
		"RegionNote":  regionNoteFor(s.brokers(), cfg, s.activeProfile(r).Country),
		"Passphrase":  s.passphraseView(cfg),
		"Browser":     browserSettingsView(cfg),
	}
	data["InboxFolders"], data["InboxAutoArchive"] = inboxFolderFields(cfg)
	if cfg != nil {
		data["SocialOn"], data["SocialCategories"] = cfg.Social.On(), socialCategoryChoices(cfg.Social)
		data["SocialEmail"], data["AccountReplies"] = cfg.Social.Email, cfg.Inbox.AccountRepliesMode()
	}
	if cfg != nil {
		data["OptionsBefore"], data["OptionsAfter"] = optionFields(cfg)
		if l, ok := config.LookupLaw(config.LocalLawTemplate(s.activeProfile(r).Country)); ok {
			data["LocalLaw"] = l.Name
		}
	}
	for k, v := range extra {
		data[k] = v
	}
	s.renderWithCSRF(w, r, "settings.html", data)
}

// inboxFormView prefills the inbox form from the saved inbox, else from the
// sending account (same provider, profile address).
func inboxFormView(cfg *config.Config) mailFormView {
	if cfg == nil {
		return newMailFormView("imap", mailForm{}, nil)
	}
	f := mailForm{Address: cfg.PrimaryProfile().Email, Provider: config.ProviderIDForHosts(cfg.Email.SMTP.Host, "")}
	if in := cfg.Inbox; in.Email != "" {
		f = mailForm{Address: in.Email, Username: in.Email, IMAPHost: in.Server, IMAPPort: in.Port}
		if _, ok := config.ProviderByID(in.Provider); ok {
			f.Provider = in.Provider
		}
	}
	v := newMailFormView("imap", f, nil)
	if cfg.Inbox.Password != "" {
		v.PasswordPlaceholder = "Leave blank to keep current"
	}
	return v
}

// handleSettingsBrokersUpdate is `delistd update`: install the newest signed
// release of the lists, then reload the broker list this server uses.
// action=check only reports (--check); force=1 is --force. The source URL is
// not settable here: it decides where removal emails go.
func (s *Server) handleSettingsBrokersUpdate(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	_ = r.ParseForm()
	check, force := r.FormValue("action") == "check", r.FormValue("force") == "1"
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	res, err := broker.Update(ctx, s.brokerUpdateURL, check, force)
	if errors.Is(err, broker.ErrBulkChange) {
		data := listChanges(res.Changes)
		data["BrokersForce"], data["BrokersChanged"], data["BrokersBefore"] = true, res.EmailsChanged, res.Before
		s.renderSettings(w, r, data)
		return
	}
	if err != nil {
		s.renderBrokersMessage(w, r, "Update failed: "+err.Error(), false)
		return
	}
	if !res.Changed {
		s.renderBrokersMessage(w, r, "The broker list is already up to date.", true)
		return
	}
	if check {
		data := listChanges(res.Changes)
		data["BrokersMessage"], data["BrokersSuccess"] = "A newer broker list is available. Nothing was changed yet; use Update broker list to fetch it.", true
		s.renderSettings(w, r, data)
		return
	}

	if err := s.reloadBrokers(); err != nil {
		s.renderBrokersMessage(w, r, "Downloaded, but reloading failed: "+err.Error(), false)
		return
	}
	var opts config.Options
	if cfg := s.getConfig(); cfg != nil {
		opts = cfg.Options
	}

	msg := fmt.Sprintf("Broker list updated: %d entries (was %d), %d changed their email address.", res.Count, res.Before, res.EmailsChanged)
	if res.Own > 0 {
		msg += fmt.Sprintf(" Your %d own broker(s) are kept.", res.Own)
	}
	if s.BrokerOverride != "" || opts.BrokerFile != "" || strings.EqualFold(opts.BrokerList, "verified") {
		msg += " Your setup sends to a different list (--brokers, broker_file or the verified list), so the brokers used for sending didn't change."
	}
	data := listChanges(res.Changes)
	data["BrokersMessage"], data["BrokersSuccess"] = msg, true
	s.renderSettings(w, r, data)
}

func (s *Server) renderBrokersMessage(w http.ResponseWriter, r *http.Request, message string, success bool) {
	s.renderSettings(w, r, map[string]interface{}{
		"BrokersMessage": message,
		"BrokersSuccess": success,
	})
}

// reloadBrokers re-resolves the broker list the way serve did at startup
// (including the user's own entries) and swaps it in.
func (s *Server) reloadBrokers() error {
	var opts config.Options
	if cfg := s.getConfig(); cfg != nil {
		opts = cfg.Options
	}
	db, err := broker.LoadList(s.BrokerOverride, opts.BrokerFile, opts.BrokerList)
	if err != nil {
		return err
	}
	s.brokerDB.Store(db)
	return nil
}

func ownBrokerCount() int {
	local, err := broker.LoadLocal()
	if err != nil {
		return 0
	}
	return len(local.Brokers)
}
