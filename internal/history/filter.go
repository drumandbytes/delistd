// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import "time"

// MatchesFilter is the one definition of the broker status filters the CLI's
// `send --status` and the web brokers page share. st is nil for a broker never
// contacted. "pending" is the web UI's word for "never"; an unknown filter
// matches everything, like "all". recheck is options.resend_after_days as a
// duration; 0 means ConfirmedRecheck.
func MatchesFilter(filter string, st *BrokerStatus, now time.Time, recheck time.Duration) bool {
	switch filter {
	case "never", "pending":
		return st == nil
	case "sent":
		return st != nil && st.Status == StatusSent
	case "failed":
		return st != nil && st.Status == StatusFailed
	case "eligible":
		return st == nil || st.Status != StatusSent || now.Sub(st.LastSent) >= resendWait(st.Pipeline, recheck)
	}
	return true
}

// resendWait is how long after a successful send the broker stays out of
// "eligible", by where its reply stands. A rejection is treated like a pending
// answer: it gets the deadline wait, not the long re-check. A bounce or failed
// stage keeps the short ResendCooldown so a bad address is retried soon.
func resendWait(p PipelineStatus, recheck time.Duration) time.Duration {
	switch p {
	case PipelineConfirmed, PipelineNoData:
		if recheck > 0 {
			return recheck
		}
		return ConfirmedRecheck
	case PipelineFailed:
		return ResendCooldown
	}
	return AwaitingWait
}

// IsSendFilter reports whether s names a status filter a send may use:
// `send --status` and the web "Send all" accept only these four.
func IsSendFilter(s string) bool {
	switch s {
	case "eligible", "never", "failed", "all":
		return true
	}
	return false
}
