package inbox

import (
	"net"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

var (
	// a result is a ";"-led token: "x-dmarc=pass", a comment or a quoted
	// reason must not count
	dmarcPass = regexp.MustCompile(`(?i)(?:^|;)\s*dmarc=pass\b`)
	dkimPass  = regexp.MustCompile(`(?i)(?:^|;)\s*dkim=pass\b[^;]*`)
	dkimD     = regexp.MustCompile(`(?i)\bheader\.d=@?([a-z0-9.-]+)`)
	dkimI     = regexp.MustCompile(`(?i)\bheader\.i=@?(?:[^\s;@]*@)?([a-z0-9.-]+)`)
)

// Authenticated reports whether the receiving server vouched for the sender's
// domain: dmarc=pass, or dkim=pass signed by the From domain or a parent of it
// (header.d, and header.i only when there is no header.d). A mail without a
// trusted Authentication-Results header is not authenticated, which is not the
// same as forged: see verifiedReply.
func (e *Email) Authenticated() bool {
	if dmarcPass.MatchString(e.AuthResults) {
		return true
	}
	from := strings.ToLower(e.FromDomain)
	if from == "" {
		return false
	}
	for _, res := range dkimPass.FindAllString(e.AuthResults, -1) {
		m := dkimD.FindStringSubmatch(res)
		if m == nil {
			m = dkimI.FindStringSubmatch(res)
		}
		if m != nil {
			if d := strings.ToLower(m[1]); d != "" && (d == from || strings.HasSuffix(from, "."+d)) {
				return true
			}
		}
	}
	return false
}

// providerAuthIDs maps inbox hosts to the authserv-ids that provider's
// receiving servers stamp. A host not listed is trusted only for its own
// registrable domain, so a forged header naming mx.google.com does nothing on
// a self-hosted inbox.
var providerAuthIDs = []struct{ hosts, ids []string }{
	// mx.google.com: certain
	{[]string{"gmail.com", "googlemail.com", "google.com"}, []string{"google.com"}},
	// mx5.messagingengine.com: certain
	{[]string{"fastmail.com", "messagingengine.com"}, []string{"messagingengine.com"}},
	// consumer Outlook uses hotmail.com/outlook.com; *.protection.outlook.com is Exchange Online: fairly sure
	{[]string{"outlook.com", "office365.com", "hotmail.com", "live.com"}, []string{"outlook.com", "office365.com", "hotmail.com", "live.com"}},
	// not checked against a real header
	{[]string{"me.com", "icloud.com"}, []string{"icloud.com", "me.com"}},
	// mta*.mail.yahoo.com: fairly sure
	{[]string{"yahoo.com", "ymail.com", "aol.com"}, []string{"yahoo.com", "aol.com"}},
	// mailin*.protonmail.ch: fairly sure; Proton Bridge serves IMAP from loopback
	{[]string{"protonmail.ch", "proton.me", "protonmail.com", "localhost", "127.0.0.1", "::1"}, []string{"protonmail.ch", "proton.me"}},
}

func hostIs(host, suffix string) bool { return host == suffix || strings.HasSuffix(host, "."+suffix) }

// trustedAuthResults returns the Authentication-Results value when the inbox
// server wrote it, else "". The header is believed only when its authserv-id
// (the token before the first ";") names the configured inbox.auth_server_id,
// the inbox host's own domain, or a known provider for that host; otherwise
// the sender could have put it there.
func trustedAuthResults(cfg config.InboxConfig, value string) string {
	value = strings.TrimSpace(value)
	id, _, _ := strings.Cut(value, ";")
	fields := strings.Fields(strings.ToLower(id))
	host := strings.ToLower(strings.TrimSpace(cfg.Server))
	if value == "" || host == "" {
		return ""
	}
	// Exchange Online writes the results with no authserv-id at all
	if len(fields) == 0 || strings.Contains(fields[0], "=") {
		for _, s := range []string{"outlook.com", "office365.com", "office.com"} {
			if hostIs(host, s) {
				return value
			}
		}
		return ""
	}
	id = strings.TrimSuffix(fields[0], ".")
	if want := strings.ToLower(strings.TrimSpace(cfg.AuthServerID)); want != "" {
		if hostIs(id, strings.TrimPrefix(want, ".")) {
			return value
		}
		return ""
	}
	if d, err := publicsuffix.EffectiveTLDPlusOne(host); net.ParseIP(host) == nil && err == nil && hostIs(id, d) {
		return value
	}
	for _, p := range providerAuthIDs {
		if !slices.ContainsFunc(p.hosts, func(h string) bool { return hostIs(host, h) }) {
			continue
		}
		if slices.ContainsFunc(p.ids, func(s string) bool { return hostIs(id, s) }) {
			return value
		}
	}
	return ""
}

// inRecordedThread reports whether the reply answers a message we sent to this
// broker: only someone who saw our Message-ID can quote it.
func inRecordedThread(store *history.Store, profileID string, e *Email) bool {
	return store.HasMessageID(profileID, e.BrokerID, append([]string{e.InReplyTo}, e.References...))
}

// markUnverified holds back a "success" or "no data" verdict whose sender nobody
// vouched for: either verdict takes a broker off the overdue list, and a From
// header is free to forge. Other verdicts only ask the user to do something.
func markUnverified(store *history.Store, profileID string, e *Email, c *ClassifiedResponse) (unverified bool) {
	if c.Type != ResponseSuccess && c.Type != ResponseNoData {
		return false
	}
	if e.Authenticated() || inRecordedThread(store, profileID, e) {
		return false
	}
	c.NeedsReview = true
	c.Confidence = min(c.Confidence, 0.5)
	c.Reason += " (sender not verified: no passing DMARC/DKIM and no reply to our message; review before trusting)"
	return true
}
