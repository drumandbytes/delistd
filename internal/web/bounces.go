// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/bounces"
)

// handleAPIBounces is `delistd bounces clear` (dry run): scan the inbox for
// undeliverable mail and list the broker addresses that look dead.
func (s *Server) handleAPIBounces(w http.ResponseWriter, r *http.Request) {
	rep, ok := s.scanBounces(w, r)
	if !ok {
		return
	}
	if rep.Total == 0 {
		writeScanAlert(w, "info", "No bounced emails found.", "")
		return
	}
	dead := rep.Dead()
	unverified := unverifiedItems(rep)
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="alert alert-%s"><strong>Found %d bounced email(s).</strong>`, map[bool]string{true: "warning", false: "info"}[len(dead)+len(unverified) > 0], rep.Total)
	if len(dead) > 0 {
		b.WriteString(`<ul class="mt-2 text-sm space-y-1">`)
		for _, it := range dead {
			fmt.Fprintf(&b, `<li><span class="font-semibold">%s</span> - %s (%s), %s</li>`,
				template.HTMLEscapeString(it.Email), template.HTMLEscapeString(it.Broker.Name), template.HTMLEscapeString(it.Broker.ID), it.ReceivedAt.Local().Format("2006-01-02"))
		}
		b.WriteString(`</ul>`)
	} else if len(unverified) == 0 {
		b.WriteString(` <span class="text-sm">None of them need action.</span>`)
	}
	if len(unverified) > 0 {
		b.WriteString(`<p class="mt-3 text-sm">These bounces could not be verified (no passing DMARC/DKIM and no quote of a message Delistd sent), so they could be forged. Tick an address only if you are sure it is really dead.</p><ul class="mt-2 text-sm space-y-1">`)
		for _, it := range unverified {
			fmt.Fprintf(&b, `<li><label><input type="checkbox" name="confirm" value="%s"> <span class="font-semibold">%s</span> - %s (%s), %s. I confirm this bounce is genuine, clear it.</label></li>`,
				template.HTMLEscapeString(strings.ToLower(it.Email)), template.HTMLEscapeString(it.Email), template.HTMLEscapeString(it.Broker.Name), template.HTMLEscapeString(it.Broker.ID), it.ReceivedAt.Local().Format("2006-01-02"))
		}
		b.WriteString(`</ul>`)
	}
	if len(dead)+len(unverified) > 0 {
		b.WriteString(`<p class="mt-3 text-sm">Clearing keeps the broker and its other details and notes the old address; use Brokers, "no email" to find them afterwards.</p>
			<button class="btn btn-primary mt-2" hx-post="/api/inbox/bounces/clear" hx-include="#inbox-days, [name=confirm]" hx-target="#scan-result" hx-swap="innerHTML">Clear the dead and confirmed addresses</button>`)
	}
	skipped := 0
	for _, it := range rep.Items {
		if it.Kind != bounces.Dead && it.Kind != bounces.Unverified {
			skipped++
		}
	}
	if skipped > 0 {
		which := "other "
		if skipped == rep.Total {
			which = ""
		}
		fmt.Fprintf(&b, `<p class="mt-2 text-xs text-muted">%d %sbounce(s) were ignored: no address could be read, the address isn't in the broker list, or Delistd never emailed it.</p>`, skipped, which)
	}
	b.WriteString(`</div>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, b.String())
}

// handleAPIBouncesClear is `delistd bounces clear --remove`. It re-scans
// rather than trusting a posted list, then clears every dead address.
func (s *Server) handleAPIBouncesClear(w http.ResponseWriter, r *http.Request) {
	rep, ok := s.scanBounces(w, r)
	if !ok {
		return
	}
	dead := rep.Dead()
	// Unverified bounces are cleared only when that exact address was ticked.
	confirmed := map[string]bool{}
	for _, e := range r.Form["confirm"] {
		confirmed[strings.ToLower(strings.TrimSpace(e))] = true
	}
	seen := map[string]bool{}
	for _, it := range dead {
		seen[strings.ToLower(it.Email)] = true
	}
	for _, it := range unverifiedItems(rep) {
		if e := strings.ToLower(it.Email); confirmed[e] && !seen[e] {
			seen[e] = true
			dead = append(dead, it)
		}
	}
	if len(dead) == 0 {
		writeScanAlert(w, "info", "No broker email addresses need to be cleared.", "")
		return
	}
	cleared, err := bounces.Clear(s.BrokerOverride, dead)
	if err != nil {
		writeScanAlert(w, "error", "Couldn't clear the addresses:", err.Error())
		return
	}
	if err := s.reloadBrokers(); err != nil {
		writeScanAlert(w, "error", "Cleared, but reloading the broker list failed:", err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<div class="alert alert-success"><strong>Cleared %d broker email address(es).</strong> The brokers are kept and ready for a new address.</div>`, len(cleared))
}

// unverifiedItems lists each unverified bounce once per address.
func unverifiedItems(rep *bounces.Report) []bounces.Item {
	var out []bounces.Item
	seen := map[string]bool{}
	for _, it := range rep.Items {
		if e := strings.ToLower(it.Email); it.Kind == bounces.Unverified && !seen[e] {
			seen[e] = true
			out = append(out, it)
		}
	}
	return out
}

func (s *Server) scanBounces(w http.ResponseWriter, r *http.Request) (*bounces.Report, bool) {
	days, ok := formDays(w, r, 30)
	if !ok {
		return nil, false
	}
	cfg := s.getConfig()
	if cfg == nil || len(cfg.ConfiguredInboxes()) == 0 {
		writeScanAlert(w, "warning", "Inbox monitoring is not configured.", "Set it up in Settings first.")
		return nil, false
	}
	if s.historyStore == nil {
		writeScanAlert(w, "error", "Database not available.", "")
		return nil, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	rep, err := bounces.Scan(ctx, cfg.ConfiguredInboxes(), s.brokers(), bounces.EverSent(cfg, s.historyStore), days, bounces.WithSentLookup(bounces.SentLookup(cfg, s.historyStore)), bounces.WithOwnAddresses(cfg.OwnAddresses()))
	if err != nil {
		writeScanAlert(w, "error", "Bounce check failed:", err.Error())
		return nil, false
	}
	return rep, true
}
