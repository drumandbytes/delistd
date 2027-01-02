// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/inbox"
)

// unmatchedMonitor connects to the active profile's inbox for the two
// unmatched-reply endpoints; ok is false once it has written the error.
func (s *Server) unmatchedMonitor(w http.ResponseWriter, r *http.Request) (ctx context.Context, m *inbox.Monitor, days int, done func(), ok bool) {
	if !s.inboxConfigured(r) {
		writeScanAlert(w, "warning", "Inbox monitoring is not configured.", "Set it up in Settings first.")
		return nil, nil, 0, nil, false
	}
	if s.historyStore == nil {
		writeScanAlert(w, "error", "Database not available.", "")
		return nil, nil, 0, nil, false
	}
	if days, ok = formDays(w, r, 30); !ok {
		return nil, nil, 0, nil, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	m = inbox.NewMonitor(s.getConfig().InboxForProfile(s.activeProfile(r)), s.brokers().Brokers, s.getConfig().OwnAddresses()...)
	if err := m.Connect(ctx); err != nil {
		cancel()
		writeScanAlert(w, "error", "Failed to connect to inbox:", err.Error())
		return nil, nil, 0, nil, false
	}
	return ctx, m, days, func() { _ = m.Disconnect(); cancel() }, true
}

// handleAPIUnmatched is `delistd monitor --unmatched`: list mail that looks
// like a reply but matched no broker, each with a box to name its broker.
func (s *Server) handleAPIUnmatched(w http.ResponseWriter, r *http.Request) {
	ctx, m, days, done, ok := s.unmatchedMonitor(w, r)
	if !ok {
		return
	}
	defer done()
	list, err := m.Unmatched(ctx, s.historyStore, days)
	if err != nil {
		writeScanAlert(w, "error", "Failed to fetch emails:", err.Error())
		return
	}
	if len(list) == 0 {
		writeScanAlert(w, "info", "No unmatched replies found.", fmt.Sprintf("Nothing in the last %d days looks like a reply that Delistd could not place.", days))
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="alert alert-info"><strong>%d unmatched reply(ies).</strong>
		<p class="mt-1 text-sm">Delistd could not tell which broker these answer. Read one, then type the broker and file it: a reply you file counts as coming from that broker.</p>
		<datalist id="unmatched-brokers">`, len(list))
	sorted := append([]broker.Broker(nil), s.brokers().Brokers...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	for _, br := range sorted {
		fmt.Fprintf(&b, `<option value="%s">%s</option>`, template.HTMLEscapeString(br.ID), template.HTMLEscapeString(br.Name))
	}
	b.WriteString(`</datalist><ul class="mt-3 space-y-3">`)
	for _, e := range list {
		id := template.HTMLEscapeString(e.MessageID)
		fmt.Fprintf(&b, `<li class="text-sm"><div><span class="font-semibold">%s</span> - %s, %s</div>
			<div class="text-muted text-xs">%s</div>
			<form class="row-tight mt-1" hx-post="/api/inbox/unmatched/attach" hx-target="closest li" hx-swap="innerHTML">
				<input type="hidden" name="message_id" value="%s"><input type="hidden" name="days" value="%d">
				<input class="input w-64" name="broker" list="unmatched-brokers" placeholder="Broker" required>
				<button class="btn btn-secondary" type="submit">File under this broker</button>
			</form></li>`,
			template.HTMLEscapeString(e.Subject), template.HTMLEscapeString(e.From), e.ReceivedAt.Local().Format("2006-01-02"),
			template.HTMLEscapeString(inbox.Snippet(e, 200)), id, days)
	}
	b.WriteString(`</ul></div>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, b.String())
}

// handleAPIUnmatchedAttach is `delistd monitor --attach`: the person read the
// mail and named the broker, so it is filed as that broker's reply.
func (s *Server) handleAPIUnmatchedAttach(w http.ResponseWriter, r *http.Request) {
	msgID, brokerID := strings.TrimSpace(r.FormValue("message_id")), strings.TrimSpace(r.FormValue("broker"))
	if msgID == "" || brokerID == "" {
		writeScanAlert(w, "error", "Pick a broker for this reply.", "")
		return
	}
	ctx, m, days, done, ok := s.unmatchedMonitor(w, r)
	if !ok {
		return
	}
	defer done()
	c, err := m.AttachReply(ctx, s.historyStore, days, msgID, brokerID)
	switch {
	case errors.Is(err, inbox.ErrNoSuchReply):
		writeScanAlert(w, "warning", "That reply is no longer in the unmatched list.", "It may already be filed. Run the list again.")
	case err != nil:
		writeScanAlert(w, "error", "Could not file the reply:", err.Error())
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<span class="text-success text-sm"><strong>Filed under %s.</strong> Classified as %s.</span>`,
			template.HTMLEscapeString(brokerID), template.HTMLEscapeString(string(c.Type)))
	}
}
