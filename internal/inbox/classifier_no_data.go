// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"regexp"
	"strings"
)

func emailBody(email *Email) string {
	if email.Body != "" {
		return email.Body
	}
	return email.HTMLBody
}

// A broker reporting no records is different from refusing an erasure request.
// These patterns are also used when upgrading saved replies.
var noDataPatterns = []pattern{
	newPattern(`(?i)\b(have|hold|store)\s+no\s+(matching\s+)?(personal\s+)?(data|information|records?)\s+(about|for|on|of|concerning|relating\s+to)\s+(you|your)\b`),
	newPattern(`(?i)(we\s+)?(do\s+not|don't)\s+(have|hold|store)\s+(any\s+)?(personal\s+)?(data|information|records?)\s+(about|for|on|of|relating\s+to)\s+you`),
	newPattern(`(?i)no\s+(matching\s+)?(records?|data|information)\s+(was\s+|were\s+)?found`),
	newPattern(`(?i)(you|your\s+(data|information|email|name|address))\s+(was\s+|were\s+|is\s+|are\s+)?not\s+(found|identified)\s+in\s+our\s+(system|database|records)`),
	newPattern(`(?i)(do\s+not|don't)\s+have\s+(any\s+)?records?\s+(of|for|about)\s+(you|your)`),
	newPattern(`(?i)no\s+(matching\s+)?record\s+(of\s+)?(a\s+)?report`),
	newPattern(`(?i)(do\s+not|don't)\s+have\s+(any\s+)?record\s+of\s+(a\s+)?report`),
	newPattern(`(?i)maintains?\s+no\s+(files?|records?|data)`),
	newPattern(`(?i)(we\s+)?(have\s+)?no\s+data\s+(linked|associated|related)\s+to\s+(your|this)`),
	newPattern(`(?i)has\s+never\s+existed\s+in\s+our\s+database`),
	newPattern(`(?i)(your\s+)?(email|name|address|information)\s+was\s+not\s+identified`),
}

var subjectNoDataPatterns = []pattern{
	newPattern(`(?i)\bno\s+(matching\s+)?(records?|data)(\s+(held|found|stored))?\b`),
	newPattern(`(?i)(deletion|removal|erasure).{0,60}not\s+found`),
	newPattern(`(?i)unable\s+to\s+(locate|find)\s+your\s+(data|records?|information|profile)`),
}

// Conditional statements and requests for proof are not a completed search.
var uncertainNoDataPattern = newPattern(`(?i)\b(if|unless|may|might|could|would|si|falls|wenn|peut-être|vielleicht)\b.{0,80}\b(no|not|keine|aucune)\b|\b(cannot|can't|unable\s+to)\s+(locate|find|identify|verify)\b`)
var quotedReplyPattern = regexp.MustCompile(`(?im)^\s*(on .+ wrote:|from:|sent:|de :|von:|le .+écrit\s*:|-{2,}\s*(original message|forwarded message))`)
var blockquotePattern = regexp.MustCompile(`(?is)<blockquote\b[^>]*>.*?</blockquote>`)

func anyPattern(patterns []pattern, t text) bool {
	for _, p := range patterns {
		if p.match(t) {
			return true
		}
	}
	return false
}

// Only use the broker's reply, not a quoted request asking them to confirm
// that they hold no data. Raw content stays intact in the history database.
func noDataReplyText(content string) string {
	content = blockquotePattern.ReplaceAllString(content, "")
	if at := quotedReplyPattern.FindStringIndex(content); at != nil {
		content = content[:at[0]]
	}
	var lines []string
	for _, line := range strings.Split(content, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), ">") {
			lines = append(lines, line)
		}
	}
	return PlainText(strings.Join(lines, "\n"))
}

// noDataVerdict returns a separate, conservative terminal verdict. Generic
// acknowledgments and footer URLs don't outweigh a clear no-records reply;
// competing instructions, a refusal, or a deletion claim require review.
func noDataVerdict(subject, content text) (matched, review bool) {
	bodyMatch := anyPattern(noDataPatterns, content)
	matched = bodyMatch || anyPattern(subjectNoDataPatterns, subject)
	if !matched {
		return false, false
	}
	// An acknowledgment repeating a no-records subject is not a final answer.
	review = (!bodyMatch && (anyPattern(pendingPatterns, content) || anyPattern(subjectPendingPatterns, subject))) ||
		uncertainNoDataPattern.match(content) || uncertainNoDataPattern.match(subject) ||
		(content.raw == "" && strings.Contains(strings.ToLower(subject.raw), "not found")) ||
		anyPattern(formRequiredPatterns, content) || anyPattern(confirmationPatterns, content) ||
		anyPattern(rejectionPatterns, content) || anyPattern(successPatterns, content) ||
		anyPattern(subjectRejectionPatterns, subject) || anyPattern(subjectFormPatterns, subject) ||
		anyPattern(subjectSuccessPatterns, subject)
	return matched, review
}
