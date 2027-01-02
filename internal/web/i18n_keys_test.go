// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/i18n"
)

var updateI18nKeys = flag.Bool("update-i18n-keys", false, "rewrite internal/i18n/catalogs/keys.json from the rendered pages")

// pageStrings renders every snapshot page in English and collects the visible
// strings: the source list the catalogs translate.
func pageStrings(t *testing.T) []string {
	s, ids := snapshotServer(t)
	router := s.setupRouter()
	seen := map[string]bool{}
	for _, key := range snapshotPaths() {
		path := key
		for name, id := range ids {
			path = strings.ReplaceAll(path, "{"+name+"}", fmt.Sprint(id))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, loopbackRequest(http.MethodGet, path, nil))
		if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
			continue
		}
		for _, str := range i18n.Strings(rec.Body.Bytes()) {
			// seeded test data, not interface text
			if skipKey(str) || strings.Contains(str, "Broker {}") || strings.Contains(str, " reply body") || !regexp.MustCompile(`\p{L}{2}`).MatchString(str) {
				continue
			}
			seen[str] = true
		}
	}
	// text the templates build around a name or title, which normalize cannot see
	for _, k := range []string{"Welcome back, {}", "Data removal evidence report - {}",
		// the local-law banner and its settings checkbox only render for BR/MX/AR/ZA/GB profiles
		"Your requests now use a template written for your country's law",
		"Your profile country has its own data-protection law, so Delistd now sends a letter that cites it instead of the GDPR one. The letter is in English for the United Kingdom (UK GDPR) and in the local language elsewhere. It has not been reviewed by a local lawyer. Your history and past requests are unchanged.",
		"Template:", "Got it", "Keep the GDPR letter",
		// shown on the account composer after a send whose history row was lost
		"Sent. The history could not be saved; do not send it again.",
		"It may have been sent, but the history could not be saved; do not send it again.",
		"Use my country's own law letter",
		"When the template above is gdpr, profiles in the United Kingdom, Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Taiwan, Hong Kong, Australia, Malaysia, Indonesia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt and Singapore send the letter written for their own law (the UK GDPR for the United Kingdom). Untick to keep the GDPR letter."} {
		seen[k] = true
	}
	for _, frag := range goFragments() {
		for _, str := range i18n.Strings([]byte(frag)) {
			if !skipKey(str) && regexp.MustCompile(`\p{L}{3}`).MatchString(strings.ReplaceAll(str, "{}", "")) {
				seen[str] = true
			}
		}
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// goFragments is the HTML the handlers build in Go (answers swapped in by htmx,
// the inbox buttons and the steps under them): no snapshot page reaches it,
// but the translate middleware reads it like any page. Keep the literals in
// step with writeFragment / writeScanAlert calls.
func goFragments() []string {
	out := []string{
		`<span>community</span>`,
		`<span>dating</span>`,
		`<span>finance</span>`,
		`<span>gaming</span>`,
		`<span>messaging</span>`,
		`<span>other</span>`,
		`<span>professional</span>`,
		`<span>shopping</span>`,
		`<span>social</span>`,
		`<span>streaming</span>`,
		`<span>tools</span>`,
		`<span>travel</span>`,
		`<span>video</span>`,
		`<a>export</a>`,
		`<a>deactivate</a>`,
		`<a>delete</a>`,
		`<a>request</a>`,
		`<p>First name is required</p>`,
		`<p>Last name is required</p>`,
		`<p>Email is required</p>`,
		`<p>Please enter a valid email address</p>`,
		`<p>Choose a country from the list</p>`,
		`<p>Enter the address this password belongs to</p>`,
		`<p>Company name is required</p>`,
		`<p>A broker with this name is already in the list</p>`,
		`<p>Give a privacy email or an opt-out form URL</p>`,
		`<p>That doesn't look like an email address</p>`,
		`<p>Use a full http(s):// address</p>`,
		`<p>Pick a region</p>`,
		`<p>Any provider with SMTP and IMAP access. Port 465/993 use TLS directly; other ports use STARTTLS.</p>`,
		`<span>ID letter sent</span>`,
		`<span aria-label="Main"></span>`,
		`<p>1 bounce(s) were ignored: no address could be read, the address isn't in the broker list, or Delistd never emailed it.</p>`,
		`<div class="text-error">Email not configured. Please go back to the email step.</div>`,
		`<span>Too many sends in a short time. Wait a moment before sending more.</span>`,
		// Home and the reply page pick these in Go
		`<span>Sent a link you have to open</span>`,
		`<p>History has no request to this broker that this reply could answer.</p>`,
		`<p>There is no such letter for this kind of request yet, only for the EU and UK GDPR.</p>`,
		`<span>Keep my own choice:</span>`,
		`<span>Broker not found</span>`, `<span>This broker only handles other countries</span>`,
		`<span>Email not configured. <a href="/setup">Configure now</a></span>`,
		`<span>Web sending is disabled while options.dry_run is true.</span>`,
		`<span>No email on file - needs manual follow-up (check for an opt-out form/portal)</span>`,
		`<span>A send is running right now. Try again once it finishes.</span>`,
		// the review page's reasons for not sending
		`<p>` + sendGateMessage + `</p>`,
		`<p>Email is not set up. Set it up first.</p>`, `<p>No company is due for an email with these choices.</p>`,
		`<p>No company matches these choices.</p>`,
		`<p>The daily limit is used up. The next emails can go out once it frees up, at most 24 hours from now.</p>`,
		`<p>Too many sends in a short time. Wait before sending another batch.</p>`,
		`<p>A send is already running. Its progress is on the Brokers page.</p>`,
		`<p>The companies or details changed since this page was shown. Check them and press Send again.</p>`,
		`<p>The previous send is still finishing, try again in a few seconds.</p>`,
		`<p>An automatic run is sending right now. Try again once it finishes.</p>`,
		`<span>Not sent: excluded, outside your regions, or still inside the wait after its last request.</span>`,
		`<span>Daily limit of 450 emails reached. Try again later.</span>`,
		`<span>The email was sent but could not be saved to history. Do not send it again.</span>`,
		`<span>Database not available</span>`,
		`<strong>No bounced emails found.</strong>`, `<strong>No broker email addresses need to be cleared.</strong>`,
		`<strong>Couldn't clear the addresses:</strong>`, `<strong>Cleared, but reloading the broker list failed:</strong>`,
		`<strong>Inbox monitoring is not configured.</strong> Set it up in Settings first.`,
		`<strong>Database not available.</strong>`, `<strong>Bounce check failed:</strong>`,
		`<strong>Failed to connect to inbox:</strong>`, `<strong>Failed to fetch emails:</strong>`,
		`<strong>3 new reply(ies) to your account deletion emails.</strong> See them under Accounts, My accounts.`,
		`<strong>No broker emails found.</strong> No emails from known data brokers in the last 7 days.`,
		`<strong>Reclassification failed:</strong>`, `<strong>No responses to reclassify.</strong>`,
		// unmatched.go: list, the box to file one, the answers
		`<strong>No unmatched replies found.</strong> Nothing in the last 30 days looks like a reply that Delistd could not place.`,
		`<div class="alert alert-info"><strong>3 unmatched reply(ies).</strong><p>Delistd could not tell which broker these answer. Read one, then type the broker and file it: a reply you file counts as coming from that broker.</p></div>`,
		`<form><input class="input" placeholder="Broker"><button class="btn" type="submit">File under this broker</button></form>`,
		`<strong>Pick a broker for this reply.</strong>`,
		`<strong>That reply is no longer in the unmatched list.</strong> It may already be filed. Run the list again.`,
		// complaint.Warnings, the zip's READ-ME-FIRST.txt (plain text, translated per part)
		"<p>{} does not take a complaint without your postal address, and your profile has none. Add it to the profile and generate the complaints again, or write it into the letters by hand before sending.</p>",
		"<p>The Personal Data Protection Board (KVKK article 14) takes a complaint within 30 days of the day you learned the controller's answer, and in any case no later than 60 days after your application. If the controller never answered, wait until its 30 days have run out and file between day 31 and day 60. A request sent more than 60 days ago can no longer be complained about; send a new request first.</p>",
		"<p>The Australian regulator (OAIC) generally requires you to complain to the company first and give it 30 days to respond. Delistd's Australian follow-up letter is that complaint; turn on follow-up letters in Settings to send it. File a complaint with the OAIC only once 30 days have passed since the follow-up without an answer.</p>",
		"<p>The Japanese PPC takes complaints about businesses by telephone only (03-6457-9849, in Japanese, weekdays 9:30-17:30) and does not accept them by email, post or in person. The Japanese file is a set of notes to read out on that call, not a letter to send.</p>",
		`<strong>Could not file the reply:</strong>`,
		`<span class="text-success text-sm"><strong>Filed under 1.</strong> Classified as 1.</span>`,
	}
	for _, r := range []string{history.HeldNoResults, history.HeldUnknownServer, history.HeldUnknownServer + "{}", history.HeldICloudOrder, history.HeldNotPassed} {
		out = append(out, "<dd>"+history.HeldText(r)+"</dd>")
	}
	// filter buttons and Home lines that depend on what waits
	for _, k := range []string{"All", "Forms", "CAPTCHA", "Confirmation", "Needs Review", "Completed", "AI agent", "Prepared a batch for you to approve", "This list could not be loaded. Try again."} {
		out = append(out, "<p>"+k+"</p>")
	}
	for _, a := range inboxTools {
		out = append(out, "<p>"+a.Label+"</p><p>"+a.Tip+"</p>")
	}
	return out
}

var (
	tmplComment = regexp.MustCompile(`(?s)<!--.*?-->|\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	tmplControl = regexp.MustCompile(`(?s)\{\{-?\s*(if|else|end|range|with|template|define|block|icon|break|continue)\b.*?\}\}`)
	tmplAction  = regexp.MustCompile(`(?s)\{\{.*?\}\}`)
)

// templateStrings reads the text out of the template sources, so strings in
// states the page fixtures never reach (the daily-limit banner, empty states,
// error branches) are keyed and translated too.
func templateStrings(t *testing.T) []string {
	seen := map[string]bool{}
	err := fs.WalkDir(os.DirFS("templates"), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		b, err := os.ReadFile("templates/" + path) //nolint:gosec // test walks its own source tree
		if err != nil {
			return err
		}
		src := tmplComment.ReplaceAllString(string(b), "")
		src = tmplControl.ReplaceAllString(src, "\x03")
		src = tmplAction.ReplaceAllString(src, "\x02")
		for _, str := range i18n.Strings([]byte(src)) {
			for _, part := range strings.Split(str, "\x03") {
				part = strings.TrimSpace(strings.ReplaceAll(part, "\x02", "{}"))
				if skipKey(part) || !regexp.MustCompile(`\p{L}{3}`).MatchString(strings.ReplaceAll(part, "{}", "")) || strings.ContainsAny(regexp.MustCompile(`</?[a-z]/?>`).ReplaceAllString(part, ""), "<>=") {
					continue
				}
				seen[part] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestUpdateI18nKeys(t *testing.T) {
	if !*updateI18nKeys {
		t.Skip("run with -update-i18n-keys to regenerate")
	}
	seen := map[string]bool{}
	for _, k := range append(pageStrings(t), templateStrings(t)...) {
		seen[k] = true
	}
	var all []string
	for k := range seen {
		all = append(all, k)
	}
	sort.Strings(all)
	b, _ := json.MarshalIndent(all, "", " ")
	if err := os.WriteFile("../i18n/catalogs/keys.json", b, 0o600); err != nil {
		t.Fatal(err)
	}
}

var (
	identRe   = regexp.MustCompile(`^[a-z0-9_./@, -]+$`)
	keepWords = map[string]bool{"from": true, "of": true, "and": true, "or": true, "under": true, "brokers": true, "complete": true, "all still-listed checks": true, "all account checklist marks": true}
	// seeded data and values that are not interface text
	testData = map[string]bool{"Jane": true, "Doe": true, "NY": true, "New York": true, "Acme Data GmbH": true, "Welcome back, Test": true,
		"Test default": true, "Test default (default)": true, "Test spouse": true, "Test spouse (spouse)": true, "Data removal evidence report - Test default": true,
		"{} Main St": true, "Main": true, "US": true, "EU": true, "Only DE, FR": true}
)

// skipKey drops strings that are data, identifiers or country names (those
// come from the CLDR display names, not the catalogs).
func skipKey(s string) bool {
	if testData[s] || s == "fz{}" || strings.HasPrefix(s, "Re: Personal Data Removal Request") || strings.HasPrefix(s, "GDPR ") {
		return true
	}
	if _, ok := country.Code(s); ok {
		return true
	}
	return identRe.MatchString(s) && !keepWords[s]
}

// Text added to a template must reach keys.json (and so the catalogs);
// regenerate with -update-i18n-keys.
func TestKeysCoverTemplateText(t *testing.T) {
	raw, err := os.ReadFile("../i18n/catalogs/keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, k := range keys {
		have[k] = true
	}
	for _, s := range templateStrings(t) {
		if !have[s] {
			t.Errorf("template text %q is not in keys.json", s)
		}
	}
}
