// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Listing checks are the person's own observations of whether a broker still
// lists them, made in their own browser. They are an append-only log (the
// export wants "listed in March, gone in June"); the latest row wins. They stay
// in history.db because they reveal where the person's data is.
const (
	CheckListed   = "listed"
	CheckNotFound = "not_found"
	CheckUnsure   = "unsure"

	// MaxCheckNote is the longest note, in characters.
	MaxCheckNote = 200
)

// ErrNoteTooLong is returned by AddListingCheck for a note over MaxCheckNote characters.
var ErrNoteTooLong = fmt.Errorf("note is longer than %d characters", MaxCheckNote)

// ListingCheck is one row of the log.
type ListingCheck struct {
	BrokerID  string    `json:"broker_id"`
	Result    string    `json:"result"`
	CheckedAt time.Time `json:"checked_at"`
	Note      string    `json:"note"`
}

// IsCheckResult reports whether s is a stored result word.
func IsCheckResult(s string) bool {
	return s == CheckListed || s == CheckNotFound || s == CheckUnsure
}

func (s *Store) migrateListingChecks() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS listing_checks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id TEXT NOT NULL, broker_id TEXT NOT NULL, result TEXT NOT NULL,
		checked_at DATETIME NOT NULL, note TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_lc_profile_broker ON listing_checks(profile_id, broker_id, checked_at DESC)`)
	return err
}

// AddListingCheck appends a result for one broker. The note is stripped of
// control characters, trimmed and limited to MaxCheckNote characters.
func (s *Store) AddListingCheck(profileID, brokerID, result, note string) error {
	if !IsCheckResult(result) {
		return fmt.Errorf("unknown listing result %q", result)
	}
	note = strings.TrimSpace(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, note))
	if len([]rune(note)) > MaxCheckNote {
		return ErrNoteTooLong
	}
	_, err := s.exec(`INSERT INTO listing_checks (profile_id, broker_id, result, checked_at, note) VALUES (?, ?, ?, ?, ?)`,
		normalizeProfileID(profileID), brokerID, result, time.Now().UTC(), note)
	return err
}

// ListingChecks is the whole log of one profile, oldest first; brokerID limits it to one broker.
func (s *Store) ListingChecks(profileID, brokerID string) ([]ListingCheck, error) {
	q, args := `SELECT broker_id, result, checked_at, note FROM listing_checks WHERE profile_id = ?`, []any{normalizeProfileID(profileID)}
	if brokerID != "" {
		q, args = q+` AND broker_id = ?`, append(args, brokerID)
	}
	rows, err := s.query(q+` ORDER BY checked_at, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query listing checks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []ListingCheck{}
	for rows.Next() {
		var c ListingCheck
		var at sql.NullString
		if err := rows.Scan(&c.BrokerID, &c.Result, &at, &c.Note); err != nil {
			return nil, err
		}
		c.CheckedAt = parseLastSent(at, c.BrokerID)
		out = append(out, c)
	}
	return out, rows.Err()
}

// LatestListingChecks maps broker id to its newest check.
func (s *Store) LatestListingChecks(profileID string) (map[string]ListingCheck, error) {
	all, err := s.ListingChecks(profileID, "")
	if err != nil {
		return nil, err
	}
	out := map[string]ListingCheck{}
	for _, c := range all { // oldest first, so later rows overwrite
		out[c.BrokerID] = c
	}
	return out, nil
}

// DeleteListingChecks clears every check of one profile. Requests and replies stay.
func (s *Store) DeleteListingChecks(profileID string) (int64, error) {
	r, err := s.exec(`DELETE FROM listing_checks WHERE profile_id = ?`, normalizeProfileID(profileID))
	if err != nil {
		return 0, fmt.Errorf("failed to clear listing checks: %w", err)
	}
	return r.RowsAffected()
}

// applyLatestChecks fills LastCheck/LastCheckAt on the statuses of one profile.
func (s *Store) applyLatestChecks(profileID string, out map[string]BrokerStatus) error {
	latest, err := s.LatestListingChecks(profileID)
	if err != nil {
		return err
	}
	for id, c := range latest {
		if bs, ok := out[id]; ok {
			bs.LastCheck, bs.LastCheckAt = c.Result, c.CheckedAt
			out[id] = bs
		}
	}
	return nil
}
