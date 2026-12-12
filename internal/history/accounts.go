// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"fmt"
	"time"
)

// Account marks are the person's own notes on the account checklist: which
// services they have an account on and which they have deleted. They stay in
// history.db, not config.yaml, because they reveal where the person has accounts.
const (
	AccountHave    = "have"
	AccountDeleted = "deleted"
)

func (s *Store) migrateAccounts() error {
	_, err := s.exec(`CREATE TABLE IF NOT EXISTS account_marks (
		profile_id TEXT NOT NULL, platform_id TEXT NOT NULL, status TEXT NOT NULL,
		marked_at DATETIME NOT NULL, PRIMARY KEY (profile_id, platform_id)
	)`)
	return err
}

// SetAccountMark records a platform as AccountHave or AccountDeleted; an
// empty status clears the mark.
func (s *Store) SetAccountMark(profileID, platformID, status string) error {
	profileID = normalizeProfileID(profileID)
	switch status {
	case "":
		_, err := s.exec(`DELETE FROM account_marks WHERE profile_id = ? AND platform_id = ?`, profileID, platformID)
		return err
	case AccountHave, AccountDeleted:
		_, err := s.exec(`INSERT INTO account_marks (profile_id, platform_id, status, marked_at) VALUES (?, ?, ?, ?)
			ON CONFLICT(profile_id, platform_id) DO UPDATE SET status = excluded.status, marked_at = excluded.marked_at`,
			profileID, platformID, status, time.Now().UTC())
		return err
	}
	return fmt.Errorf("unknown account status %q", status)
}

// AccountMarks maps platform id to its status for one profile.
func (s *Store) AccountMarks(profileID string) (map[string]string, error) {
	rows, err := s.query(`SELECT platform_id, status FROM account_marks WHERE profile_id = ?`, normalizeProfileID(profileID))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	marks := map[string]string{}
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			return nil, err
		}
		marks[id] = status
	}
	return marks, rows.Err()
}

// DeleteAccountMarks clears every mark of one profile. Requests, replies and
// logins stay, so the send cooldown survives.
func (s *Store) DeleteAccountMarks(profileID string) (int64, error) {
	r, err := s.exec(`DELETE FROM account_marks WHERE profile_id = ?`, normalizeProfileID(profileID))
	if err != nil {
		return 0, fmt.Errorf("failed to clear account marks: %w", err)
	}
	return r.RowsAffected()
}
