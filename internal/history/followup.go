// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"fmt"
	"strings"
)

// FollowUpSuffix marks a follow-up letter's template name: "gdpr-followup",
// "gdpr-followup.de".
const FollowUpSuffix = "-followup"

// IsFollowUp reports whether a recorded template name is a follow-up letter.
func IsFollowUp(template string) bool {
	base, _, _ := strings.Cut(template, ".")
	return strings.HasSuffix(base, FollowUpSuffix)
}

// FollowUpOriginal is the request a follow-up letter would refer to: the
// broker's newest request, when it went out, no reply of any kind has been
// stored since, its stage is still "email sent" or "awaiting response", and it
// was not itself a follow-up (one follow-up per original request). nil, nil
// when there is nothing to follow up. Whether the statutory deadline has
// passed is the caller's check, since the deadline depends on the template.
func (s *Store) FollowUpOriginal(profileID, brokerID string) (*Record, error) {
	rows, err := s.queryFullRecords(`SELECT `+requestCols+` FROM removal_requests WHERE profile_id = ? AND broker_id = ?
		ORDER BY sent_at DESC, id DESC LIMIT 1`, normalizeProfileID(profileID), brokerID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	last := rows[0]
	if last.Status != StatusSent || last.SentAt.IsZero() || IsFollowUp(last.Template) {
		return nil, nil
	}
	switch last.PipelineStatus {
	case "", PipelineEmailSent, PipelineAwaitingResponse:
	default:
		return nil, nil
	}
	replies, err := s.queryBrokerResponses(`SELECT `+brokerResponseCols+` FROM broker_responses WHERE profile_id = ? AND broker_id = ?`,
		normalizeProfileID(profileID), brokerID)
	if err != nil {
		return nil, fmt.Errorf("follow-up check: %w", err)
	}
	for _, r := range replies {
		if r.ReceivedAt.IsZero() || !r.ReceivedAt.Before(last.SentAt) {
			return nil, nil
		}
	}
	return &last, nil
}
