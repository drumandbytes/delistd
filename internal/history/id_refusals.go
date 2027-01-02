// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"time"
)

// IDRefusal is one letter that declined to send an identity document.
type IDRefusal struct {
	ProfileID string
	BrokerID  string
	RequestID int64 // the removal request the broker answered
	SentTo    string
}

// ErrIDRefusalSent means this request already had its refusal letter.
var ErrIDRefusalSent = errors.New("the letter declining an ID document was already sent for this request")

// ClaimIDRefusal takes the one slot for a request before the mail goes out.
// Release it if the send fails.
func (s *Store) ClaimIDRefusal(r IDRefusal) error {
	res, err := s.exec(`INSERT OR IGNORE INTO id_refusals (profile_id, broker_id, request_id, sent_to, sent_at) VALUES (?, ?, ?, ?, ?)`,
		normalizeProfileID(r.ProfileID), r.BrokerID, r.RequestID, r.SentTo, time.Now())
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrIDRefusalSent
	}
	return nil
}

// ReleaseIDRefusal frees a claim whose send failed.
func (s *Store) ReleaseIDRefusal(r IDRefusal) error {
	_, err := s.exec(`DELETE FROM id_refusals WHERE profile_id = ? AND broker_id = ? AND request_id = ?`, normalizeProfileID(r.ProfileID), r.BrokerID, r.RequestID)
	return err
}

// FinishIDRefusal records the Message-ID the letter went out under.
func (s *Store) FinishIDRefusal(r IDRefusal, messageID string) error {
	_, err := s.exec(`UPDATE id_refusals SET message_id = ?, sent_at = ? WHERE profile_id = ? AND broker_id = ? AND request_id = ?`,
		messageID, time.Now(), normalizeProfileID(r.ProfileID), r.BrokerID, r.RequestID)
	return err
}

// IDRefusalSent reports whether the request's slot is taken.
func (s *Store) IDRefusalSent(r IDRefusal) (bool, error) {
	var n int
	err := s.queryRow(`SELECT COUNT(*) FROM id_refusals WHERE profile_id = ? AND broker_id = ? AND request_id = ?`,
		normalizeProfileID(r.ProfileID), r.BrokerID, r.RequestID).Scan(&n)
	return n > 0, err
}

// clockSlack allows for a broker whose clock runs behind ours.
const clockSlack = time.Hour

// RequestAnsweredBy is the removal request a reply received at answers: the
// newest one that had gone out by then, follow-up letters aside. A zero time
// gives the newest. nil, nil when there is none.
func (s *Store) RequestAnsweredBy(profileID, brokerID string, received time.Time) (*Record, error) {
	rows, err := s.queryFullRecords(`SELECT `+requestCols+` FROM removal_requests WHERE profile_id = ? AND broker_id = ? AND status = ?
		ORDER BY sent_at DESC, id DESC`, normalizeProfileID(profileID), brokerID, string(StatusSent))
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		if r.SentAt.IsZero() || IsFollowUp(r.Template) || !received.IsZero() && r.SentAt.After(received.Add(clockSlack)) {
			continue
		}
		return &rows[i], nil
	}
	return nil, nil
}
