// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

// AdIDHash is what history keeps of an advertising ID: enough to tell two IDs
// apart, not enough to read one back.
func AdIDHash(id string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(id), "-", ""))))
	return hex.EncodeToString(sum[:])
}

// AdIDReply is one advertising-ID reply sent to a broker.
type AdIDReply struct {
	ProfileID string
	BrokerID  string
	IDHash    string
	Label     string
	SentTo    string
	MessageID string
	SentAt    time.Time
}

// ErrAdIDReplySent means this ID was already sent to this broker.
var ErrAdIDReplySent = errors.New("this advertising ID was already sent to this broker")

// ClaimAdIDReply takes the one slot for (profile, broker, ID) before the mail
// goes out. It returns ErrAdIDReplySent if the slot is taken, so a second
// click or a retry cannot send twice. Release it if the send fails.
func (s *Store) ClaimAdIDReply(r AdIDReply) error {
	res, err := s.exec(`INSERT OR IGNORE INTO adid_replies (profile_id, broker_id, id_hash, label, sent_to, sent_at) VALUES (?, ?, ?, ?, ?, ?)`,
		normalizeProfileID(r.ProfileID), r.BrokerID, r.IDHash, r.Label, r.SentTo, time.Now())
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrAdIDReplySent
	}
	return nil
}

// ReleaseAdIDReply frees a claim whose send failed.
func (s *Store) ReleaseAdIDReply(profileID, brokerID, idHash string) error {
	_, err := s.exec(`DELETE FROM adid_replies WHERE profile_id = ? AND broker_id = ? AND id_hash = ?`, normalizeProfileID(profileID), brokerID, idHash)
	return err
}

// FinishAdIDReply records the Message-ID the reply went out under.
func (s *Store) FinishAdIDReply(profileID, brokerID, idHash, messageID string) error {
	_, err := s.exec(`UPDATE adid_replies SET message_id = ?, sent_at = ? WHERE profile_id = ? AND broker_id = ? AND id_hash = ?`,
		messageID, time.Now(), normalizeProfileID(profileID), brokerID, idHash)
	return err
}

// AdIDReplies lists what a profile has sent to one broker.
func (s *Store) AdIDReplies(profileID, brokerID string) ([]AdIDReply, error) {
	rows, err := s.query(`SELECT profile_id, broker_id, id_hash, label, sent_to, message_id, sent_at FROM adid_replies
		WHERE profile_id = ? AND broker_id = ? ORDER BY sent_at`, normalizeProfileID(profileID), brokerID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []AdIDReply
	for rows.Next() {
		var r AdIDReply
		var at sql.NullString
		if err := rows.Scan(&r.ProfileID, &r.BrokerID, &r.IDHash, &r.Label, &r.SentTo, &r.MessageID, &at); err != nil {
			return nil, err
		}
		r.SentAt = parseFlexibleTimeString(at)
		out = append(out, r)
	}
	return out, rows.Err()
}
