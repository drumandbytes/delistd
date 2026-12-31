// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/evidence"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/template"
)

// kvkkFollowUpMaxAge is how long after the original request a KVKK follow-up
// is still sent. Art. 14 closes the Board complaint window 60 days after the
// application; the follow-up gives 7 more days to answer, so past day 53 its
// reserved complaint could be time-barred and a fresh request (new 30/60-day
// clocks) goes out instead.
const kvkkFollowUpMaxAge = 53 * 24 * time.Hour

// Letter is what one send says: a template name and, for a follow-up, when
// the request it refers to went out.
type Letter struct {
	Template string
	Original time.Time // zero unless Template is a follow-up
}

// ChooseLetter is the one place that decides between the configured request
// letter (tmpl) and a follow-up. An AI provider always gets the English
// ai-provider letter, whatever the profile's country or language, unless the
// user's own custom template is configured. With followUp on, it picks the follow-up of
// the broker's last request when that request is still unanswered (no reply of
// any kind, stage "email sent" or "awaiting response"), is not itself a
// follow-up, and its statutory deadline has passed. Anything else, or a
// history error, gives the plain letter, which is what a send did before
// follow-ups existed. A kvkk follow-up is only picked up to kvkkFollowUpMaxAge
// after the original request.
func ChooseLetter(store *history.Store, followUp bool, tmpl, profileID string, b broker.Broker, now time.Time) Letter {
	if template.IsAIProvider(b) && tmpl != template.CustomName {
		tmpl = template.AIProviderName
	}
	plain := Letter{Template: tmpl}
	if !followUp || store == nil {
		return plain
	}
	orig, err := store.FollowUpOriginal(profileID, b.ID)
	if err != nil || orig == nil {
		return plain
	}
	name := template.FollowUpName(orig.Template)
	if name == "" || !now.After(evidence.DeadlineFor(orig.Template, orig.SentAt)) {
		return plain
	}
	if name == "kvkk-followup" && now.Sub(orig.SentAt) > kvkkFollowUpMaxAge {
		return plain
	}
	return Letter{Template: name, Original: orig.SentAt}
}

// Render fills the letter for the profile and broker.
func (l Letter) Render(e *template.Engine, p config.Profile, b broker.Broker) (*template.Email, error) {
	return l.RenderWith(e, p, b, e.Minimal())
}

// RenderWith is Render with minimal_details given, for showing a letter before
// that choice is saved.
func (l Letter) RenderWith(e *template.Engine, p config.Profile, b broker.Broker, minimal bool) (*template.Email, error) {
	if l.Original.IsZero() {
		return e.RenderAt(l.Template, p, b, time.Now(), minimal)
	}
	return e.RenderFollowUpAt(l.Template, p, b, l.Original, time.Now(), minimal)
}
