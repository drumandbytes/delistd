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
		return st == nil || !st.Status.MayHaveGone() || now.Sub(st.LastSent) >= resendWait(st, recheck)
	}
	return true
}

// ResendDue is when a broker that is not "eligible" yet becomes so.
func ResendDue(st *BrokerStatus, recheck time.Duration) time.Time {
	return st.LastSent.Add(resendWait(st, recheck))
}

// resendWait is how long after a successful send the broker stays out of
// "eligible", by where its reply stands. A rejection is treated like a pending
// answer: it gets the deadline wait, not the long re-check. A bounce or failed
// stage keeps the short ResendCooldown so a bad address is retried soon.
//
// A listed check newer than the last send shortens any wait but the bounce one to AwaitingWait.
//
// A broker still silent after a follow-up gets the long re-check too, not
// another letter after a month: the next step is a complaint to the authority.
func resendWait(st *BrokerStatus, recheck time.Duration) time.Duration {
	long := func() time.Duration {
		if recheck > 0 {
			return recheck
		}
		return ConfirmedRecheck
	}
	// The person saw themselves listed after this send: the broker's answer did
	// not hold, so wait only the deadline period, not the long re-check.
	if st.LastCheck == CheckListed && st.LastCheckAt.After(st.LastSent) && st.Pipeline != PipelineFailed {
		return AwaitingWait
	}
	if st.FollowedUp && st.Pipeline != PipelineFailed {
		return long()
	}
	switch st.Pipeline {
	case PipelineConfirmed, PipelineNoData:
		return long()
	case PipelineFailed:
		return ResendCooldown
	}
	return AwaitingWait
}

// IsSendFilter reports whether s names a status filter a send may use:
// `send --status` and the web review page accept only these four.
func IsSendFilter(s string) bool {
	switch s {
	case "eligible", "never", "failed", "all":
		return true
	}
	return false
}
