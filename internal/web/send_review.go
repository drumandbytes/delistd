// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"hash/crc32"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/schedule"
	"github.com/drumandbytes/delistd/internal/template"
)

// firstBatchSize is how many emails "Start with 10" sends.
const firstBatchSize = 10

// sendScope is one answer to "who gets an email", with the settings it stands for.
type sendScope struct {
	Value       string // eu, all, verified or current
	Count       int
	Checked     bool
	Recommended bool
	regions     []string
	list        string
	brokers     *broker.BrokerDatabase
}

func (sc sendScope) apply(cfg *config.Config) {
	cfg.Options.Regions, cfg.Options.BrokerList = sc.regions, sc.list
}

// sendScopes lists the choices, the one matching the saved settings checked.
// Regions and the list are shared by every profile, so with several profiles
// there is no choice here and it returns nil.
func (s *Server) sendScopes(cfg *config.Config, p config.NamedProfile) ([]sendScope, error) {
	if len(cfg.GetProfiles()) != 1 {
		return nil, nil
	}
	code, _ := country.Code(p.Country)
	euOnly := broker.EUOnly(cfg.Options.Regions)
	verified := strings.EqualFold(cfg.Options.BrokerList, "verified")
	recommended := dpa.InGDPRArea(p.Country)
	europe := []string{"eu"}

	// --brokers and broker_file replace both built-in lists
	pickList := s.BrokerOverride == "" && cfg.Options.BrokerFile == ""
	full, fullName := s.brokers(), cfg.Options.BrokerList
	if pickList && verified {
		db, err := broker.LoadList("", "", "")
		if err != nil {
			return nil, err
		}
		full, fullName = db, ""
	}

	var out []sendScope
	if code != "US" || euOnly {
		out = append(out, sendScope{Value: "eu", regions: europe, list: fullName, brokers: full, Recommended: recommended})
	}
	out = append(out, sendScope{Value: "all", list: fullName, brokers: full})
	if pickList {
		sc := sendScope{Value: "verified", regions: cfg.Options.Regions, list: "verified", brokers: s.brokers()}
		if recommended {
			sc.regions = europe
		}
		if !verified {
			db, err := broker.LoadList("", "", "verified")
			if err != nil {
				return nil, err
			}
			sc.brokers = db
		}
		out = append(out, sc)
	}
	for i := range out {
		sameList := !pickList || strings.EqualFold(out[i].list, "verified") == verified
		if sameList && slices.Equal(broker.ScopeRegions(out[i].regions), broker.ScopeRegions(cfg.Options.Regions)) {
			out[i].Checked = true
			return out, nil
		}
	}
	return append([]sendScope{{Value: "current", regions: cfg.Options.Regions, list: cfg.Options.BrokerList, brokers: s.brokers(), Checked: true}}, out...), nil
}

// sendReview is the page every send to more than one broker goes through: who
// gets an email, with which details, in which letter and at what pace.
type sendReview struct {
	Scopes []sendScope

	Status                     string
	Search, Category, Region   string
	BrokerIDs, ExcludeIDs      string
	Filtered                   bool // a search, category or region was carried over from the Brokers page
	IgnoreLimit, Batch         bool
	OfferBatch                 bool
	Minimal, CanMinimal        bool
	Names                      []string
	Total, Now, Later          int
	DailyLimit, SentToday      int
	Days                       int // days the rest takes at the daily limit
	OtherCountries, NoEmail    int
	Waiting, Excluded          int
	Facts                      []template.Fact
	Template, LetterBroker     string
	LetterSubject, LetterBody  string
	From                       string
	CopySelf                   bool // each email also goes to From
	Automation, OutsideRegions bool

	Reviewed string // identifies what the page showed, so Send only sends that
	Blocked  string // why nothing can be sent
	Setup    bool   // Blocked is fixed in the setup wizard
	Error    string // why the last press of Send did not start

	cfg     *config.Config // the saved settings with the choices applied
	brokers *broker.BrokerDatabase
	toSend  []BrokerWithStatus
}

// reviewSend works out the page from the saved settings and the form. The job
// is started from the same value, so what it sends is what the page counted.
func (s *Server) reviewSend(r *http.Request) sendReview {
	saved := s.getConfig()
	active := s.activeProfile(r)
	if saved == nil {
		return sendReview{Blocked: "Email not configured. Please configure email settings first.", Setup: true}
	}
	answered := r.FormValue("answered") != "" // false on the first visit: the settings and defaults apply
	first := s.neverSent(active.ID)

	cfg := *saved
	v := sendReview{
		Search: r.FormValue("search"), Category: r.FormValue("category"), Region: r.FormValue("region"),
		BrokerIDs: r.FormValue("broker_ids"), ExcludeIDs: r.FormValue("exclude_ids"),
		IgnoreLimit: r.FormValue("ignore_daily_limit") == "true", Batch: r.FormValue("first_batch") != "" || first && !answered,
		CanMinimal: len(cfg.GetProfiles()) == 1, Minimal: cfg.Options.MinimalDetails,
		DailyLimit: cfg.Options.EffectiveDailyLimit(), From: cfg.EmailForProfile(active).From, CopySelf: cfg.Options.BCCSelf,
		Automation: s.inAppScheduling() || s.osInstalled(),
		cfg:        &cfg, brokers: s.brokers(),
	}
	v.Filtered = v.Search != "" || v.Category != "" || v.Region != ""
	if v.CanMinimal && answered {
		v.Minimal = r.FormValue("minimal_details") != ""
		cfg.Options.MinimalDetails = v.Minimal
	}

	q, errMsg := s.bulkQuery(r, "eligible")
	if errMsg != "" {
		v.Blocked, q = errMsg, brokerQuery{Status: "eligible"}
	}
	v.Status = q.Status

	scopes, err := s.sendScopes(saved, active)
	if err != nil {
		v.Blocked = "Could not read the broker list: " + err.Error()
	}
	v.Scopes = scopes
	pick := slices.IndexFunc(scopes, func(sc sendScope) bool { return sc.Checked })
	if i := slices.IndexFunc(scopes, func(sc sendScope) bool { return sc.Value == r.FormValue("scope") }); i >= 0 {
		pick = i
	} else if pick >= 0 && scopes[pick].Value == "all" && s.sendGated(saved, active.ID) {
		// nobody has chosen yet: start from the recommendation
		if i := slices.IndexFunc(scopes, func(sc sendScope) bool { return sc.Recommended }); i >= 0 {
			pick = i
		}
	}
	for i := range scopes {
		draft := cfg
		scopes[i].apply(&draft)
		scopes[i].Checked = i == pick
		q.From = scopes[i].brokers.Brokers
		list := s.sendList(&draft, active.ID, q)
		scopes[i].Count = len(list)
		if i == pick {
			scopes[i].apply(&cfg)
			v.brokers, v.toSend = scopes[i].brokers, list
		}
	}
	if len(scopes) == 0 {
		v.toSend = s.sendList(&cfg, active.ID, q)
	}
	v.OutsideRegions = len(scopes) == 0 && outsideRegions(&cfg, active.Country)

	v.countLeftOut(s, active, q)
	v.pace(s, active)
	v.letter(s, active)
	v.fingerprint(active)

	emailCfg := cfg.EmailForProfile(active)
	switch {
	case v.Blocked != "":
	case !emailCfg.Configured():
		v.Blocked, v.Setup = "Email not configured. Please configure email settings first.", true
	case cfg.Options.DryRun:
		v.Blocked = "Web sending is disabled while options.dry_run is true."
	case v.Total == 0 && v.Status == "eligible":
		v.Blocked = "No company is due for an email with these choices."
	case v.Total == 0:
		v.Blocked = "No company matches these choices."
	case v.Now == 0:
		v.Blocked = "The daily limit is used up. The next emails can go out once it frees up, at most 24 hours from now."
	}
	return v
}

// neverSent reports whether nothing has gone out for the profile yet.
func (s *Server) neverSent(profileID string) bool {
	if s.historyStore == nil {
		return false
	}
	n, err := s.historyStore.CountSentSince(profileID, time.Time{})
	return err == nil && n == 0
}

// sendList is who a bulk send mails, in send order. It never picks a broker
// without an address or an excluded one, and all_countries is ignored, like the CLI.
func (s *Server) sendList(cfg *config.Config, profileID string, q brokerQuery) []BrokerWithStatus {
	out := slices.DeleteFunc(s.listBrokersWith(cfg, profileID, q), func(b BrokerWithStatus) bool { return strings.TrimSpace(b.Email) == "" })
	history.SortBySendPriority(out, func(b BrokerWithStatus) time.Time { return b.lastSentAt })
	return out
}

func (v *sendReview) countLeftOut(s *Server, active config.NamedProfile, q brokerQuery) {
	q.From, q.Status, q.AllCountries, q.ShowExcluded = v.brokers.Brokers, "all", true, true
	for _, b := range s.listBrokersWith(v.cfg, active.ID, q) {
		switch {
		case !b.AppliesTo(active.Country):
			v.OtherCountries++
		case b.Excluded:
			v.Excluded++
		case strings.TrimSpace(b.Email) == "":
			v.NoEmail++
		case b.Waiting && v.Status == "eligible":
			v.Waiting++
		}
	}
}

func (v *sendReview) pace(s *Server, active config.NamedProfile) {
	v.Total = len(v.toSend)
	for _, b := range v.toSend {
		v.Names = append(v.Names, b.Name)
	}
	if s.historyStore != nil {
		v.SentToday, _ = s.historyStore.CountSentSinceProfiles(v.cfg.MailboxProfileIDs(active), time.Now().Add(-24*time.Hour))
	}
	v.OfferBatch = v.Total > firstBatchSize
	v.Batch = v.Batch && v.OfferBatch
	if v.Batch {
		v.toSend = v.toSend[:firstBatchSize]
	}
	v.Now = len(v.toSend)
	if !v.IgnoreLimit {
		v.Now = min(v.Now, max(v.DailyLimit-v.SentToday, 0))
	}
	v.Later = v.Total - v.Now
	v.Days = (v.Later + v.DailyLimit - 1) / v.DailyLimit
}

// fingerprint covers everything the page states about the send: who, how many,
// from which address, and with which details in which letter.
func (v *sendReview) fingerprint(active config.NamedProfile) {
	sum := crc32.NewIEEE()
	for _, b := range v.toSend {
		_, _ = fmt.Fprintln(sum, b.ID)
	}
	_, _ = fmt.Fprintln(sum, active.ID, v.Total, v.Now, v.Minimal, v.CopySelf, v.cfg.Options.Regions, v.cfg.Options.BrokerList)
	_, _ = fmt.Fprintf(sum, "%q %q %q", v.From, v.Template, v.Facts)
	v.Reviewed = fmt.Sprintf("%08x", sum.Sum32())
}

func (v *sendReview) letter(s *Server, active config.NamedProfile) {
	v.Template = v.cfg.RequestTemplate(active.Country)
	shown := active.Profile
	if code, ok := country.Code(shown.Country); ok {
		shown.Country = country.Name(code) // the letter writes the name too
	}
	v.Facts = template.LetterFacts(shown, v.Template, v.Minimal)
	if len(v.toSend) == 0 {
		return
	}
	b := v.toSend[0].Broker
	v.LetterBroker = b.Name
	e, err := s.letterFor(active, b).RenderWith(s.tmplEngine, active.Profile, b, v.Minimal)
	if err != nil {
		v.Blocked = "Template error: " + err.Error()
		return
	}
	v.LetterSubject, v.LetterBody = e.Subject, e.Body
}

func (s *Server) handleSendReview(w http.ResponseWriter, r *http.Request) {
	if cfg := s.getConfig(); cfg != nil && cfg.IsManualSend() {
		http.Redirect(w, r, "/brokers", http.StatusSeeOther)
		return
	}
	s.renderSendReview(w, r, http.StatusOK, s.reviewSend(r))
}

func (s *Server) renderSendReview(w http.ResponseWriter, r *http.Request, code int, v sendReview) {
	if code != http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
	}
	s.renderWithCSRF(w, r, "send.html", map[string]any{"Title": "Review before sending", "Review": v, "BatchSize": firstBatchSize})
}

// handleSend starts the send the page showed. The choices are saved first:
// they are the same settings automation and the CLI use.
func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	if cfg := s.getConfig(); cfg != nil && cfg.IsManualSend() {
		http.Redirect(w, r, "/brokers", http.StatusSeeOther)
		return
	}
	active := s.activeProfile(r)
	refuse := func(code int, msg string) {
		v := s.reviewSend(r)
		v.Error = msg
		s.renderSendReview(w, r, code, v)
	}
	if !s.rateLimiter.Allow(rateKey(r, "send-all")) {
		refuse(http.StatusTooManyRequests, "Rate limit exceeded. Please wait before sending another batch.")
		return
	}
	if s.jobManager.GetActive(active.ID) != nil {
		refuse(http.StatusConflict, "A send is already running. Its progress is on the Brokers page.")
		return
	}

	v, err := s.confirmReview(r, active.ID)
	if err != nil {
		refuse(http.StatusInternalServerError, "Failed to save configuration: "+err.Error())
		return
	}
	if v.Blocked != "" {
		s.renderSendReview(w, r, http.StatusBadRequest, v)
		return
	}
	if v.Reviewed != r.FormValue("reviewed") {
		v.Error = "The companies or details changed since this page was shown. Check them and press Send again."
		s.renderSendReview(w, r, http.StatusConflict, v)
		return
	}
	job, msg := s.startSendJob(active, v.toSend, v.IgnoreLimit)
	if msg != "" {
		refuse(http.StatusConflict, msg)
		return
	}
	http.Redirect(w, r, "/brokers?job="+job.ID, http.StatusSeeOther)
}

// confirmReview recounts under the config lock and, when the form matches what
// the page showed, saves its choices and marks the first send as reviewed.
func (s *Server) confirmReview(r *http.Request, profileID string) (sendReview, error) {
	defer s.lockConfig()()
	v := s.reviewSend(r)
	if v.Blocked != "" || v.Reviewed != r.FormValue("reviewed") {
		return v, nil
	}
	saved := s.getConfig()
	id := sendGateID(profileID)
	seen := slices.Contains(saved.Options.NoticesSeen, id)
	if seen && v.cfg.Options.MinimalDetails == saved.Options.MinimalDetails && v.cfg.Options.BrokerList == saved.Options.BrokerList &&
		slices.Equal(v.cfg.Options.Regions, saved.Options.Regions) {
		return v, nil
	}
	if !seen {
		v.cfg.Options.NoticesSeen = append(slices.Clone(v.cfg.Options.NoticesSeen), id)
	}
	if err := s.saveConfig(v.cfg); err != nil {
		return v, err
	}
	s.useConfig(v.cfg)
	s.brokerDB.Store(v.brokers)
	return v, nil
}

// startSendJob starts mailing toSend in the background. The message is
// non-empty when another send is in the way.
func (s *Server) startSendJob(active config.NamedProfile, toSend []BrokerWithStatus, ignoreLimit bool) (*Job, string) {
	cfg := s.getConfig()
	emailCfg := cfg.EmailForProfile(active)
	sender := email.SenderFor(cfg, emailCfg)

	// An automatic cycle (in-app, CLI or OS job) sends to the same brokers;
	// running both at once could email a broker twice. Checked under cycleMu
	// so the in-app scheduler can't start one between this check and the
	// job existing.
	s.cycleMu.Lock()
	defer s.cycleMu.Unlock()
	release, locked, lockErr := schedule.TryLock(s.dataDir)
	if lockErr != nil || !locked || s.cycleRunning {
		if locked {
			release()
		}
		if lockErr == nil && !locked && !s.cycleRunning {
			// Cancel frees the job slot at once, but the cancelled job keeps the lock until its in-flight send ends.
			return nil, "The previous send is still finishing, try again in a few seconds."
		}
		return nil, "An automatic run is sending right now. Try again once it finishes."
	}
	job, created := s.jobManager.CreateIfNoActive(len(toSend), active.ID)
	if !created {
		release()
		return nil, "A send is already running. Its progress is on the Brokers page."
	}
	job.ignoreLimit = ignoreLimit
	go s.processSendJob(job, toSend, sender, release)
	return job, ""
}
