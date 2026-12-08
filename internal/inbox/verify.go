package inbox

import (
	"regexp"
	"strings"

	"github.com/drumandbytes/delistd/internal/history"
)

var (
	dmarcPass = regexp.MustCompile(`(?i)\bdmarc=pass\b`)
	dkimPass  = regexp.MustCompile(`(?i)\bdkim=pass\b[^;]*`)
	dkimDom   = regexp.MustCompile(`(?i)\bheader\.(?:d|i)=@?(?:[^\s;@]*@)?([a-z0-9.-]+)`)
)

// Authenticated reports whether the receiving server vouched for the sender's
// domain: dmarc=pass, or dkim=pass signed for the From domain (or a parent or
// child of it). A mail without an Authentication-Results header is not
// authenticated, which is not the same as forged: see verifiedReply.
func (e *Email) Authenticated() bool {
	if dmarcPass.MatchString(e.AuthResults) {
		return true
	}
	from := strings.ToLower(e.FromDomain)
	if from == "" {
		return false
	}
	for _, res := range dkimPass.FindAllString(e.AuthResults, -1) {
		if m := dkimDom.FindStringSubmatch(res); m != nil {
			d := strings.ToLower(m[1])
			if d == from || strings.HasSuffix(from, "."+d) || strings.HasSuffix(d, "."+from) {
				return true
			}
		}
	}
	return false
}

// inRecordedThread reports whether the reply answers a message we sent to this
// broker: only someone who saw our Message-ID can quote it.
func inRecordedThread(store *history.Store, profileID string, e *Email) bool {
	refs := map[string]bool{}
	for _, r := range append([]string{e.InReplyTo}, e.References...) {
		if r = normalizeMessageID(r); r != "" {
			refs[r] = true
		}
	}
	if len(refs) == 0 || e.BrokerID == "" {
		return false
	}
	recs, err := store.GetAllRequests(profileID)
	if err != nil {
		return false
	}
	for _, r := range recs {
		if r.BrokerID == e.BrokerID && refs[normalizeMessageID(r.MessageID)] && r.MessageID != "" {
			return true
		}
	}
	return false
}

func normalizeMessageID(id string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>"))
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
