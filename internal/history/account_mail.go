// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// AccountRequest is a deletion email sent (or marked sent by hand) to a
// service on the account checklist. It lives apart from the broker tables:
// those are keyed by broker id and feed the Pipeline and History views.
type AccountRequest struct {
	ID         int64
	ProfileID  string
	PlatformID string
	To         string
	Subject    string
	Body       string
	MessageID  string // our Message-ID; empty for a request sent by hand
	Method     string // AccountMailSMTP or AccountMailManual
	Status     string // "sent", "unconfirmed" or "failed"
	Error      string
	SentAt     time.Time
	ReplyType  string // type of the latest reply, empty while waiting
}

// AccountReply is one answer to an AccountRequest.
type AccountReply struct {
	ID         int64
	RequestID  int64
	MessageID  string
	From       string
	Subject    string
	Body       string
	Type       string
	ConfirmURL string
	FormURL    string
	ReceivedAt time.Time
}

const (
	AccountMailSMTP   = "smtp"
	AccountMailManual = "manual"
)

func (s *Store) migrateAccountMail() error {
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS account_logins (
			profile_id TEXT NOT NULL, platform_id TEXT NOT NULL, login TEXT NOT NULL,
			PRIMARY KEY (profile_id, platform_id))`,
		`CREATE TABLE IF NOT EXISTS account_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT, profile_id TEXT NOT NULL, platform_id TEXT NOT NULL,
			to_addr TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL, message_id TEXT NOT NULL DEFAULT '',
			method TEXT NOT NULL, status TEXT NOT NULL, error TEXT NOT NULL DEFAULT '', sent_at DATETIME NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_account_requests_profile ON account_requests (profile_id, platform_id)`,
		`CREATE TABLE IF NOT EXISTS account_replies (
			id INTEGER PRIMARY KEY AUTOINCREMENT, request_id INTEGER NOT NULL, message_id TEXT NOT NULL,
			from_addr TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL, type TEXT NOT NULL,
			confirm_url TEXT NOT NULL DEFAULT '', form_url TEXT NOT NULL DEFAULT '', received_at DATETIME NOT NULL,
			UNIQUE (request_id, message_id))`,
	} {
		if _, err := s.exec(q); err != nil {
			return err
		}
	}
	return nil
}

// ErrBadAccountLogin is returned for a login that is too long or spans lines.
var ErrBadAccountLogin = errors.New("that login is too long or has a line break")

// SetAccountLogin remembers the address or username the account was
// registered under; an empty login forgets it.
func (s *Store) SetAccountLogin(profileID, platformID, login string) error {
	profileID = normalizeProfileID(profileID)
	login = strings.TrimSpace(login)
	if len(login) > 200 || strings.ContainsAny(login, "\r\n") {
		return ErrBadAccountLogin
	}
	if login == "" {
		_, err := s.exec(`DELETE FROM account_logins WHERE profile_id = ? AND platform_id = ?`, profileID, platformID)
		return err
	}
	_, err := s.exec(`INSERT INTO account_logins (profile_id, platform_id, login) VALUES (?, ?, ?)
		ON CONFLICT(profile_id, platform_id) DO UPDATE SET login = excluded.login`, profileID, platformID, login)
	return err
}

// AccountLogins maps platform id to the stored login for one profile.
func (s *Store) AccountLogins(profileID string) (map[string]string, error) {
	rows, err := s.query(`SELECT platform_id, login FROM account_logins WHERE profile_id = ?`, normalizeProfileID(profileID))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var id, login string
		if err := rows.Scan(&id, &login); err != nil {
			return nil, err
		}
		out[id] = login
	}
	return out, rows.Err()
}

// AddAccountRequest stores a request and sets r.ID.
func (s *Store) AddAccountRequest(r *AccountRequest) error {
	r.ProfileID = normalizeProfileID(r.ProfileID)
	res, err := s.exec(`INSERT INTO account_requests (profile_id, platform_id, to_addr, subject, body, message_id, method, status, error, sent_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ProfileID, r.PlatformID, r.To, r.Subject, r.Body, r.MessageID, r.Method, r.Status, r.Error, r.SentAt.UTC())
	if err != nil {
		return fmt.Errorf("failed to store account request: %w", err)
	}
	r.ID, err = res.LastInsertId()
	return err
}

const accountRequestCols = `r.id, r.profile_id, r.platform_id, r.to_addr, r.subject, r.body, r.message_id, r.method, r.status, r.error, r.sent_at,
	COALESCE((SELECT type FROM account_replies WHERE request_id = r.id ORDER BY received_at DESC, id DESC LIMIT 1), '')`

func scanAccountRequests(s *Store, where string, args ...any) ([]AccountRequest, error) {
	rows, err := s.query(`SELECT `+accountRequestCols+` FROM account_requests r WHERE `+where+` ORDER BY r.sent_at, r.id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []AccountRequest
	for rows.Next() {
		var r AccountRequest
		if err := rows.Scan(&r.ID, &r.ProfileID, &r.PlatformID, &r.To, &r.Subject, &r.Body, &r.MessageID, &r.Method,
			&r.Status, &r.Error, &r.SentAt, &r.ReplyType); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// AccountRequests maps platform id to the latest request of one profile,
// failed or not.
func (s *Store) AccountRequests(profileID string) (map[string]AccountRequest, error) {
	return s.accountRequestsWhere(profileID, `r.profile_id = ?`)
}

// SentAccountRequests is AccountRequests limited to requests that went out,
// so a failed retry doesn't hide the cooldown or the replies.
func (s *Store) SentAccountRequests(profileID string) (map[string]AccountRequest, error) {
	return s.accountRequestsWhere(profileID, `r.profile_id = ? AND r.status IN ('sent', 'unconfirmed')`)
}

func (s *Store) accountRequestsWhere(profileID, where string) (map[string]AccountRequest, error) {
	list, err := scanAccountRequests(s, where, normalizeProfileID(profileID))
	if err != nil {
		return nil, err
	}
	out := map[string]AccountRequest{}
	for _, r := range list { // oldest first, so the last one wins
		out[r.PlatformID] = r
	}
	return out, nil
}

// SentAccountRequestsSince lists sent requests of every profile, for matching
// replies in a shared inbox.
func (s *Store) SentAccountRequestsSince(since time.Time) ([]AccountRequest, error) {
	return scanAccountRequests(s, `r.status IN ('sent', 'unconfirmed') AND r.sent_at >= ?`, since.UTC())
}

// AccountReplies lists the replies to one profile's latest sent request for a platform.
func (s *Store) AccountReplies(profileID, platformID string) ([]AccountReply, error) {
	rows, err := s.query(`SELECT p.id, p.request_id, p.message_id, p.from_addr, p.subject, p.body, p.type, p.confirm_url, p.form_url, p.received_at
		FROM account_replies p WHERE p.request_id = (SELECT MAX(id) FROM account_requests WHERE profile_id = ? AND platform_id = ? AND status IN ('sent', 'unconfirmed'))
		ORDER BY p.received_at, p.id`, normalizeProfileID(profileID), platformID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []AccountReply
	for rows.Next() {
		var p AccountReply
		if err := rows.Scan(&p.ID, &p.RequestID, &p.MessageID, &p.From, &p.Subject, &p.Body, &p.Type, &p.ConfirmURL, &p.FormURL, &p.ReceivedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AddAccountReplyIfNew stores a reply unless that message is already stored
// for the request; it reports whether it was new.
func (s *Store) AddAccountReplyIfNew(p *AccountReply) (bool, error) {
	res, err := s.exec(`INSERT OR IGNORE INTO account_replies (request_id, message_id, from_addr, subject, body, type, confirm_url, form_url, received_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.RequestID, p.MessageID, p.From, p.Subject, p.Body, p.Type, p.ConfirmURL, p.FormURL, p.ReceivedAt.UTC())
	if err != nil {
		return false, fmt.Errorf("failed to store account reply: %w", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) countAccountRequestsSince(profileID string, since time.Time) (int, error) {
	var n int
	err := s.queryRow(`SELECT COUNT(*) FROM account_requests WHERE profile_id = ? AND status IN ('sent', 'unconfirmed') AND method = ? AND sent_at >= ?`,
		normalizeProfileID(profileID), AccountMailSMTP, since.UTC()).Scan(&n)
	return n, err
}
