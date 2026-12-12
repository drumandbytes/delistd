// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import "time"

// UnrecordedSendsSince is UnrecordedSendSince for every target of one kind
// at once: one lock and one read of the journal instead of one per target.
func (s *Store) UnrecordedSendsSince(kind, profileID string) map[string]time.Time {
	out := map[string]time.Time{}
	release, err := s.journalLock()
	if err != nil {
		return out
	}
	defer release()
	profileID = normalizeProfileID(profileID)
	for _, e := range s.readUnrecorded() {
		if e.Kind == kind && e.ProfileID == profileID && time.Since(e.At) < ResendCooldown {
			out[e.TargetID] = e.At
		}
	}
	return out
}
