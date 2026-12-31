// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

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
	// No vendor doc publishes these ids; google.com is from real headers quoted by
	// third parties (mx.google.com). Fastmail: no first-party source, so no entry.
	{[]string{"gmail.com", "googlemail.com", "google.com"}, []string{"google.com"}},
	// mtaNNNN.mail.<dc>.yahoo.com from public mailing-list archives. AOL,
	// Fastmail, Proton and consumer Outlook: no verifiable id, so no entry; set
	// inbox.auth_server_id. (aol.com hosts still match their own domain.)
	{[]string{"yahoo.com", "ymail.com"}, []string{"yahoo.com"}},
	// See receiverAuthResults.
	{icloudHosts, []string{"icloud.com"}},
}

var (
	icloudHosts = []string{"me.com", "icloud.com", "mac.com"}
	// authserv-ids top to bottom; older mail lacks bimi and arc, and each DKIM
	// signature gets its own header
	icloudBlock = regexp.MustCompile(`^(bimi\.icloud\.com;)?(arc\.icloud\.com;)?dmarc\.icloud\.com;(dkim-verifier\.icloud\.com;)+spf\.icloud\.com;$`)
)

func hostIs(host, suffix string) bool { return host == suffix || strings.HasSuffix(host, "."+suffix) }

// receiverAuthResults returns the results the inbox server itself wrote. It
// prepends them, so only the topmost value is read: a sender can put a trusted
// id on the ones below.
//
// iCloud writes one header per check, spf last (issue #572 and public samples,
// no Apple doc), and reportedly leaves a sender's forged ones in place. So there
// the block down to spf is read, and only when it is complete and in order.
//
// When it returns nothing, held is the history.Held* reason.
func receiverAuthResults(cfg config.InboxConfig, values []string) (results, held string) {
	if len(values) == 0 {
		return "", history.HeldNoResults
	}
	host := strings.ToLower(strings.TrimSpace(cfg.Server))
	if !slices.ContainsFunc(icloudHosts, func(h string) bool { return hostIs(host, h) }) {
		if results = trustedAuthResults(cfg, values[0]); results == "" {
			return "", history.HeldUnknownServer + authServerName(values[0])
		}
		return results, ""
	}
	var block []string
	var ids string
	for _, v := range values {
		v = trustedAuthResults(cfg, v)
		id, _, _ := strings.Cut(strings.ToLower(v), ";")
		id = strings.TrimSpace(id) + ";"
		ids += id
		block = append(block, v)
		if v == "" || id == "spf.icloud.com;" {
			break
		}
	}
	if !icloudBlock.MatchString(ids) {
		return "", history.HeldICloudOrder
	}
	return strings.Join(block, "; "), ""
}

var hostname = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)

// authServerName is the authserv-id of an untrusted header, or "" unless it is
// a plain hostname: the sender may have written it, and it is shown to the user.
func authServerName(value string) string {
	id, _, _ := strings.Cut(strings.ToLower(value), ";")
	fields := strings.Fields(id)
	if len(fields) == 0 {
		return ""
	}
	name := strings.TrimSuffix(fields[0], ".")
	if len(name) > 100 || !hostname.MatchString(name) {
		return ""
	}
	return name
}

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
	// Exchange Online writes the results with no authserv-id; Microsoft's header
	// docs show only the spf=/dkim=/dmarc= parts
	// (learn.microsoft.com/defender-office-365/message-headers-eop-mdo).
	// The topmost header is taken (RFC 8601 4.1: prepended), so Exchange's own
	// sits above any the sender supplied. Microsoft's docs are silent on whether
	// EOP strips or renames an incoming header; this is inferred from that
	// prepending.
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
	if e.ManualMatch || e.Authenticated() || (!e.ThreadMatched && inRecordedThread(store, profileID, e)) {
		return false
	}
	c.NeedsReview = true
	c.Confidence = min(c.Confidence, 0.5)
	c.HeldReason = e.AuthHeld
	if e.AuthResults != "" {
		c.HeldReason = history.HeldNotPassed
	}
	return true
}
