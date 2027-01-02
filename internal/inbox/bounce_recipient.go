// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"regexp"
	"slices"
	"strings"
)

const addrPattern = `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`

var anyAddress = regexp.MustCompile(addrPattern)

// The wording that introduces the failed address in a bounce notice, most
// specific first. Group 1 is the address.
var recipientCues = func() []*regexp.Regexp {
	cues := []string{
		`(?:the\s+following|these)\s+address(?:es)?\s+(?:had\s+permanent\s+)?(?:fatal\s+)?(?:errors?|failed)[:\s]+`,
		`delivery\s+to\s+(?:the\s+following\s+)?(?:recipient|address)(?:s)?\s+failed[:\s]+`,
		`(?:original|final)[\s-]?recipient[:\s]+(?:rfc822;)?`,
		`(?:failed|rejected)\s+recipient[:\s]+`,
		`undeliverable\s+to[:\s]+`,
		`message\s+could\s+not\s+be\s+delivered\s+to[:\s]+`,
	}
	out := make([]*regexp.Regexp, 0, len(cues)+2)
	for _, c := range cues {
		out = append(out, regexp.MustCompile(`(?i)`+c+`(`+addrPattern+`)`))
	}
	return append(out,
		regexp.MustCompile(`(?i)<(`+addrPattern+`)>.*(?:failed|rejected|undeliverable)`),
		regexp.MustCompile(`(?i)to[:\s]+<?(`+addrPattern+`)>?\s+.*(?:failed|rejected|not\s+exist)`),
	)
}()

// addresses that are never the failed recipient: mail systems, and the
// sender's own mailbox at the big providers
var notTheRecipient = []string{
	"mailer-daemon", "postmaster", "noreply", "no-reply",
	"@gmail.com", "@yahoo.com", "@outlook.com", "@hotmail.com",
}

// ExtractBouncedRecipient returns the address a bounce notice says could not
// be reached, or "" when it cannot tell.
func ExtractBouncedRecipient(email *Email) string {
	if len(email.failedRecipients) > 0 { // the mail server's own statement
		return email.failedRecipients[0][0]
	}
	text := email.Body
	if email.HTMLBody != "" {
		text += " " + PlainText(email.HTMLBody)
	}
	text += " " + email.Subject

	for _, re := range recipientCues {
		if m := re.FindStringSubmatch(text); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	// no cue matched: the first address that is not a mail system's
	for _, addr := range anyAddress.FindAllString(text, -1) {
		if !containsAny(strings.ToLower(addr), notTheRecipient) {
			return addr
		}
	}
	return ""
}

var (
	statusRecipient = regexp.MustCompile(`(?im)^(final|original)-recipient:[^;\r\n]*;[ \t]*<?(` + addrPattern + `)`)
	statusNotFailed = regexp.MustCompile(`(?im)^action:[ \t]*(?:delayed|delivered|relayed|expanded)`)
)

// statusRecipients reads a delivery-status part (RFC 3464): one block per
// failed recipient. The original address, the one we mailed, comes before the
// final one it was forwarded to.
func statusRecipients(text string) [][]string {
	var out [][]string
	for _, block := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		if statusNotFailed.MatchString(block) {
			continue
		}
		var addrs []string
		for _, m := range statusRecipient.FindAllStringSubmatch(block, -1) {
			if strings.EqualFold(m[1], "original") {
				addrs = slices.Insert(addrs, 0, m[2])
			} else {
				addrs = append(addrs, m[2])
			}
		}
		if len(addrs) > 0 {
			out = append(out, addrs)
		}
	}
	return out
}

// Wording that names only the failed address. The looser recipientCues can pick
// the sender, which in a real broker bounce is the user.
var failedAddress = regexp.MustCompile(`(?i)(?:(?:final|original|failed|rejected)[\s-]recipient:\s*(?:rfc822;\s*)?|(?:wasn['’]t|(?:was|could)\s+not(?:\s+be)?|couldn['’]t\s+be)\s+delivered\s+to[:\s]+|undeliverable\s+to[:\s]+|failed(?:\s+permanently)?:\s+)<?(` + addrPattern + `)`)

// ownCopyBounced reports whether e is a bounce about the user's own copy of a
// letter (options.bcc_self) only: it quotes the request, but the broker got it.
func (m *Monitor) ownCopyBounced(e *Email) bool {
	if subject, content := emailText(e); !isBounce(e, subject, content) {
		return false
	}
	failed := e.failedRecipients
	if len(failed) == 0 {
		for _, f := range failedAddress.FindAllStringSubmatch(e.Body+"\n"+PlainText(e.HTMLBody), -1) {
			failed = append(failed, []string{f[1]})
		}
	}
	return len(failed) > 0 && !slices.ContainsFunc(failed, func(addrs []string) bool { return !slices.ContainsFunc(addrs, m.isOwn) })
}

func (m *Monitor) isOwn(addr string) bool { return m.own[strings.ToLower(addr)] }
