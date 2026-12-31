// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// Add records a removal request and sets record.ID.
func (s *Store) Add(record *Record) error {
	record.ProfileID = normalizeProfileID(record.ProfileID)
	if record.SentMethod == "" {
		record.SentMethod = "smtp"
	}
	result, err := s.exec(`
		INSERT INTO removal_requests (profile_id, broker_id, broker_name, email, template, status, message_id, error, sent_at, created_at, sent_method, minimal)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.ProfileID, record.BrokerID, record.BrokerName, record.Email, record.Template, record.Status,
		record.MessageID, record.Error, record.SentAt, time.Now(), record.SentMethod, record.Minimal)
	if err != nil {
		return fmt.Errorf("failed to insert record: %w", err)
	}
	if record.ID, err = result.LastInsertId(); err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	return nil
}

// scanRecord reads the columns of the short request listing: no pipeline
// status or actor.
func scanRecord(row scanner) (*Record, error) {
	var r Record
	var sentAt, createdAt sql.NullTime
	var messageID, errText, method sql.NullString
	if err := row.Scan(&r.ID, &r.ProfileID, &r.BrokerID, &r.BrokerName, &r.Email, &r.Template,
		&r.Status, &messageID, &errText, &sentAt, &createdAt, &method); err != nil {
		return nil, err
	}
	r.MessageID, r.Error, r.SentMethod = messageID.String, errText.String, method.String
	r.SentAt, r.CreatedAt = sentAt.Time, createdAt.Time
	return &r, nil
}

// GetRecentRequests returns the newest requests of a profile, at most limit.
func (s *Store) GetRecentRequests(profileID string, limit int) ([]Record, error) {
	return s.RequestPage(profileID, "", limit, 0)
}

// RequestPage returns one page of a profile's requests, newest first,
// optionally only those with one status.
func (s *Store) RequestPage(profileID string, status Status, limit, offset int) ([]Record, error) {
	where, args := "profile_id = ?", []any{normalizeProfileID(profileID)}
	if status != "" {
		where += " AND status = ?"
		args = append(args, string(status))
	}
	rows, err := s.query(`
		SELECT id, profile_id, broker_id, broker_name, email, template, status, message_id, error, sent_at, created_at, sent_method
		FROM removal_requests WHERE `+where+` ORDER BY sent_at DESC, id DESC LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, fmt.Errorf("failed to query records: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Record
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan record: %w", err)
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

const requestCols = `id, profile_id, broker_id, broker_name, email, template, status,
	message_id, error, sent_at, created_at, pipeline_status, sent_method, pipeline_actor, minimal`

func scanFullRecord(row scanner) (Record, error) {
	var r Record
	var sentAt, createdAt sql.NullTime
	var messageID, errText, stage, method, actor sql.NullString
	if err := row.Scan(&r.ID, &r.ProfileID, &r.BrokerID, &r.BrokerName, &r.Email, &r.Template,
		&r.Status, &messageID, &errText, &sentAt, &createdAt, &stage, &method, &actor, &r.Minimal); err != nil {
		return r, err
	}
	r.MessageID, r.Error, r.SentMethod, r.PipelineActor = messageID.String, errText.String, method.String, actor.String
	r.SentAt, r.CreatedAt, r.PipelineStatus = sentAt.Time, createdAt.Time, PipelineStatus(stage.String)
	return r, nil
}

func (s *Store) queryFullRecords(query string, args ...any) ([]Record, error) {
	rows, err := s.query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query requests: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Record
	for rows.Next() {
		r, err := scanFullRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan request: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetAllRequests returns every request of a profile, oldest first, with the
// pipeline status (GetRecentRequests omits it). `delistd export` builds the
// evidence report from it.
func (s *Store) GetAllRequests(profileID string) ([]Record, error) {
	return s.queryFullRecords(`SELECT `+requestCols+` FROM removal_requests WHERE profile_id = ? ORDER BY sent_at ASC, id ASC`, normalizeProfileID(profileID))
}

// LatestRequests returns each broker's most recent request, newest first.
// Earlier requests to the same broker do not count towards stage totals or the
// drill-down lists, which is also how the stage updates pick their row.
func (s *Store) LatestRequests(profileID string) ([]Record, error) {
	// one index seek per broker for its newest request, not a scan of all of them
	profile := normalizeProfileID(profileID)
	out, err := s.queryFullRecords(`
		SELECT `+requestCols+` FROM removal_requests WHERE id IN (
			SELECT (SELECT id FROM removal_requests r WHERE r.profile_id = ? AND r.broker_id = b.broker_id
				ORDER BY r.sent_at DESC, r.id DESC LIMIT 1)
			FROM (SELECT DISTINCT broker_id FROM removal_requests WHERE profile_id = ?) b)
		ORDER BY sent_at DESC, id DESC`, profile, profile)
	if err != nil {
		return nil, fmt.Errorf("latest pipeline requests: %w", err)
	}
	for i := range out {
		if out[i].PipelineStatus == "" {
			out[i].PipelineStatus = PipelineEmailSent
		}
		if out[i].Status == StatusUnconfirmed && out[i].PipelineStatus == PipelineEmailSent {
			out[i].PipelineStatus = PipelineUnconfirmed
		}
	}
	return out, nil
}

// GetStats counts a profile's requests: all, sent and failed.
func (s *Store) GetStats(profileID string) (total, sent, failed int, err error) {
	// SUM over no rows is NULL, not 0, which is what a new install has
	var sentSum, failedSum sql.NullInt64
	err = s.queryRow(`SELECT COUNT(*), SUM(CASE WHEN status='sent' THEN 1 ELSE 0 END),
		SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) FROM removal_requests WHERE profile_id = ?`,
		normalizeProfileID(profileID)).Scan(&total, &sentSum, &failedSum)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to get stats: %w", err)
	}
	return total, int(sentSum.Int64), int(failedSum.Int64), nil
}

// GetMonthlyStats counts sent and failed requests since the start of this
// month in the local time zone.
func (s *Store) GetMonthlyStats(profileID string) (sent, failed int, err error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	var sentSum, failedSum sql.NullInt64
	err = s.queryRow(`SELECT SUM(CASE WHEN status='sent' THEN 1 ELSE 0 END),
		SUM(CASE WHEN status='failed' THEN 1 ELSE 0 END) FROM removal_requests WHERE profile_id = ? AND sent_at >= ?`,
		normalizeProfileID(profileID), start).Scan(&sentSum, &failedSum)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get monthly stats: %w", err)
	}
	return int(sentSum.Int64), int(failedSum.Int64), nil
}

// CountSentSince counts successful sends since a time; the rolling daily cap
// (a provider's per-day sending limit) is checked against it.
func (s *Store) CountSentSince(profileID string, since time.Time) (int, error) {
	var n int
	err := s.queryRow(`SELECT COUNT(*) FROM removal_requests WHERE profile_id = ? AND status IN (?, ?) AND sent_at >= ?`,
		normalizeProfileID(profileID), string(StatusSent), string(StatusUnconfirmed), since).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("failed to count recent sends: %w", err)
	}
	// account deletion emails go out through the same mailbox, so they count too
	m, err := s.countAccountRequestsSince(profileID, since)
	if err != nil {
		return 0, fmt.Errorf("failed to count recent sends: %w", err)
	}
	return n + m, nil
}

// CountSentSinceProfiles is CountSentSince summed over profiles: the daily cap
// of a mailbox shared by several of them.
func (s *Store) CountSentSinceProfiles(profileIDs []string, since time.Time) (int, error) {
	total := 0
	for _, id := range profileIDs {
		n, err := s.CountSentSince(id, since)
		if err != nil {
			return 0, err
		}
		total += n
	}
	// sends that went out but could not be stored still used the mailbox's quota
	return total + s.unrecordedSentSince(profileIDs, since), nil
}

// LastSuccessfulSendTimes returns each broker's latest send that went out or
// may have.
func (s *Store) LastSuccessfulSendTimes(profileID string) (map[string]time.Time, error) {
	rows, err := s.query(`SELECT broker_id, MAX(sent_at) FROM removal_requests WHERE profile_id = ? AND status IN (?, ?) GROUP BY broker_id`,
		normalizeProfileID(profileID), string(StatusSent), string(StatusUnconfirmed))
	if err != nil {
		return nil, fmt.Errorf("failed to query last send times: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]time.Time{}
	for rows.Next() {
		var id string
		var text sql.NullString
		if err := rows.Scan(&id, &text); err != nil {
			return nil, fmt.Errorf("failed to scan last send time: %w", err)
		}
		if !text.Valid {
			continue
		}
		t, err := parseSQLiteTime(text.String)
		if err != nil {
			return nil, fmt.Errorf("failed to parse last send time %q for broker %q: %w", text.String, id, err)
		}
		out[id] = t
	}
	return out, rows.Err()
}

// MarkFailed turns a broker's latest "sent" or "unconfirmed" request into
// "failed" with a note.
// SMTP accepting a message is not delivery, and without inbox monitoring
// nothing else corrects a later bounce; this stops the resend cooldown from
// counting the broker as contacted. It returns the rows changed (0: nothing to
// fix).
func (s *Store) MarkFailed(profileID, brokerID, note string) (int64, error) {
	result, err := s.exec(`UPDATE removal_requests SET status = ?, error = ? WHERE id = (
			SELECT id FROM removal_requests WHERE profile_id = ? AND broker_id = ? AND status IN (?, ?)
			ORDER BY sent_at DESC, id DESC LIMIT 1)`,
		string(StatusFailed), note, normalizeProfileID(profileID), brokerID, string(StatusSent), string(StatusUnconfirmed))
	if err != nil {
		return 0, fmt.Errorf("failed to mark broker as failed: %w", err)
	}
	return result.RowsAffected()
}

// ResolveProfileForBroker names the profile that emailed brokerID most
// recently, so a reply in a shared inbox goes to the right profile and not
// merely the active one. After DeleteAllHistory no request is left, so it
// falls back to the profile that last got a reply from this broker, then to
// the default profile.
func (s *Store) ResolveProfileForBroker(brokerID string) (string, error) {
	for _, q := range []string{
		`SELECT profile_id FROM removal_requests WHERE broker_id = ? ORDER BY sent_at DESC, id DESC LIMIT 1`,
		`SELECT profile_id FROM broker_responses WHERE broker_id = ? ORDER BY id DESC LIMIT 1`,
	} {
		var id sql.NullString
		err := s.queryRow(q, brokerID).Scan(&id)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("failed to resolve profile for broker %q: %w", brokerID, err)
		}
		return normalizeProfileID(id.String), nil
	}
	return DefaultProfileID, nil
}

// ResolveProfileForReply is ResolveProfileForBroker for a reply that quotes
// message ids (In-Reply-To plus References): the profile whose request to
// brokerID carries one of them owns the reply, however many profiles mailed
// that broker since. Without a match it falls back to the most recent sender.
func (s *Store) ResolveProfileForReply(brokerID string, refs []string) (string, error) {
	var keys []any
	for _, r := range refs {
		if r = strings.ToLower(strings.Trim(strings.TrimSpace(r), "<>")); r != "" {
			keys = append(keys, r)
		}
	}
	if len(keys) > 0 {
		var id sql.NullString
		err := s.queryRow(`SELECT profile_id FROM removal_requests WHERE broker_id = ?
			AND lower(trim(message_id, '<>')) IN (?`+strings.Repeat(",?", len(keys)-1)+`)
			ORDER BY sent_at DESC, id DESC LIMIT 1`, append([]any{brokerID}, keys...)...).Scan(&id)
		switch {
		case err == nil:
			return normalizeProfileID(id.String), nil
		case err != sql.ErrNoRows:
			return "", fmt.Errorf("failed to resolve profile for reply from %q: %w", brokerID, err)
		}
	}
	return s.ResolveProfileForBroker(brokerID)
}

// MessageBroker is the broker a sent request went to.
type MessageBroker struct{ ID, Name string }

// BrokersByMessageID maps each Message-ID we know (lower-case, no angle
// brackets) to its broker, so mail can be traced to a broker by the id it
// quotes: the ids of requests we sent, and of replies a person attached by hand
// (their thread continues for that broker). A request's id wins over a reply's,
// and the newest wins among the same kind.
func (s *Store) BrokersByMessageID() (map[string]MessageBroker, error) {
	rows, err := s.query(`SELECT message_id, broker_id, broker_name FROM (
			SELECT message_id, broker_id, broker_name, 0 AS src, received_at AS at, id FROM broker_responses
				WHERE message_id <> '' AND broker_id <> ''
			UNION ALL
			SELECT message_id, broker_id, broker_name, 1, sent_at, id FROM removal_requests
				WHERE message_id IS NOT NULL AND message_id <> '' AND broker_id <> '')
		ORDER BY src, at, id`)
	if err != nil {
		return nil, fmt.Errorf("failed to query message ids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]MessageBroker{}
	for rows.Next() {
		var id string
		var b MessageBroker
		if err := rows.Scan(&id, &b.ID, &b.Name); err != nil {
			return nil, fmt.Errorf("failed to scan message id: %w", err)
		}
		if id = NormalizeMessageID(id); id != "" {
			out[id] = b
		}
	}
	return out, rows.Err()
}

// NormalizeMessageID lower-cases a Message-ID and strips whitespace and angle
// brackets, the form the lookups above compare in.
func NormalizeMessageID(id string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>"))
}

// HasMessageID reports whether one of the profile's requests to brokerID
// carries one of ids (compared without angle brackets, case-insensitively).
func (s *Store) HasMessageID(profileID, brokerID string, ids []string) bool {
	var keys []any
	for _, id := range ids {
		if id = strings.ToLower(strings.Trim(strings.TrimSpace(id), "<>")); id != "" {
			keys = append(keys, id)
		}
	}
	if len(keys) == 0 || brokerID == "" {
		return false
	}
	var one int
	err := s.queryRow(`SELECT 1 FROM removal_requests WHERE profile_id = ? AND broker_id = ?
		AND lower(trim(message_id, '<>')) IN (?`+strings.Repeat(",?", len(keys)-1)+`) LIMIT 1`,
		append([]any{normalizeProfileID(profileID), brokerID}, keys...)...).Scan(&one)
	return err == nil
}

// ResendCooldown is long enough that resuming a backlog across the daily cap
// skips yesterday's brokers, and short enough for the monthly re-run. It
// guards every outbound path that has no reply pipeline to consult (account
// mail, the journal, batch sends); the broker "eligible" filter uses
// AwaitingWait and ConfirmedRecheck instead.
const ResendCooldown = 25 * 24 * time.Hour

const (
	// AwaitingWait is one calendar month plus a day: a broker with no final
	// answer is not asked again before the first request's deadline has passed.
	AwaitingWait = 31 * 24 * time.Hour
	// ConfirmedRecheck is how long a broker that confirmed deletion or holds
	// nothing is left alone before a re-check, since brokers re-list people.
	ConfirmedRecheck = 180 * 24 * time.Hour
)

// SortBySendPriority puts never-sent items first, then the oldest last send,
// and keeps the given order among ties. Senders cut the list at the daily cap
// afterwards, so runs a cooldown or more apart still reach the tail of the
// list instead of re-sending its head every time.
func SortBySendPriority[T any](items []T, lastSent func(T) time.Time) {
	slices.SortStableFunc(items, func(a, b T) int { return lastSent(a).Compare(lastSent(b)) })
}

const latestPipeline = `(SELECT pipeline_status FROM removal_requests r2 WHERE r2.profile_id = r.profile_id AND r2.broker_id = r.broker_id ORDER BY sent_at DESC, id DESC LIMIT 1)`

const latestTemplate = `(SELECT template FROM removal_requests r2 WHERE r2.profile_id = r.profile_id AND r2.broker_id = r.broker_id ORDER BY sent_at DESC, id DESC LIMIT 1)`

const latestStatus = `(SELECT status FROM removal_requests r2 WHERE r2.profile_id = r.profile_id AND r2.broker_id = r.broker_id ORDER BY sent_at DESC, id DESC LIMIT 1)`

// parseLastSent reads a MAX(sent_at) text. A value that does not parse is
// logged and skipped: one bad row should not blank every broker's status.
func parseLastSent(text sql.NullString, brokerID string) time.Time {
	if !text.Valid {
		return time.Time{}
	}
	t, err := parseSQLiteTime(text.String)
	if err != nil {
		log.Printf("Warning: failed to parse last send time %q for broker %q: %v", text.String, brokerID, err)
	}
	return t
}

// GetAllBrokerStatuses summarises every broker a profile has contacted.
func (s *Store) GetAllBrokerStatuses(profileID string) (map[string]BrokerStatus, error) {
	rows, err := s.query(`SELECT broker_id, MAX(sent_at), `+latestStatus+`, `+latestPipeline+`, `+latestTemplate+`, COUNT(*)
		FROM removal_requests r WHERE profile_id = ? GROUP BY broker_id`, normalizeProfileID(profileID))
	if err != nil {
		return nil, fmt.Errorf("failed to query broker statuses: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := map[string]BrokerStatus{}
	for rows.Next() {
		var bs BrokerStatus
		var last sql.NullString
		var status string
		var pipeline, tmpl sql.NullString
		if err := rows.Scan(&bs.BrokerID, &last, &status, &pipeline, &tmpl, &bs.TotalSent); err != nil {
			return nil, fmt.Errorf("failed to scan broker status: %w", err)
		}
		bs.LastSent, bs.Status, bs.Pipeline = parseLastSent(last, bs.BrokerID), Status(status), PipelineStatus(pipeline.String)
		bs.FollowedUp = IsFollowUp(tmpl.String)
		out[bs.BrokerID] = bs
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.applyLatestChecks(profileID, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetBrokerStatus is GetAllBrokerStatuses for one broker, so the web UI can
// refresh a single row while a send is running.
func (s *Store) GetBrokerStatus(profileID, brokerID string) (BrokerStatus, error) {
	bs := BrokerStatus{BrokerID: brokerID}
	var last, status, pipeline, tmpl sql.NullString
	err := s.queryRow(`SELECT MAX(sent_at), `+latestStatus+`, `+latestPipeline+`, `+latestTemplate+`, COUNT(*) FROM removal_requests r WHERE profile_id = ? AND broker_id = ?`,
		normalizeProfileID(profileID), brokerID).Scan(&last, &status, &pipeline, &tmpl, &bs.TotalSent)
	if err != nil {
		return bs, fmt.Errorf("failed to query broker status: %w", err)
	}
	bs.LastSent = parseLastSent(last, brokerID)
	if status.Valid {
		bs.Status = Status(status.String)
	}
	bs.Pipeline = PipelineStatus(pipeline.String)
	bs.FollowedUp = IsFollowUp(tmpl.String)
	if checks, err := s.ListingChecks(profileID, brokerID); err != nil {
		return bs, err
	} else if n := len(checks); n > 0 {
		bs.LastCheck, bs.LastCheckAt = checks[n-1].Result, checks[n-1].CheckedAt
	}
	return bs, nil
}

// DeleteByStatus deletes a profile's requests with one status.
func (s *Store) DeleteByStatus(profileID string, status Status) (int64, error) {
	result, err := s.exec(`DELETE FROM removal_requests WHERE profile_id = ? AND status = ?`, normalizeProfileID(profileID), string(status))
	if err != nil {
		return 0, fmt.Errorf("failed to delete records: %w", err)
	}
	return result.RowsAffected()
}

// DeleteAllHistory deletes a profile's requests (Settings, Danger Zone);
// replies are kept.
func (s *Store) DeleteAllHistory(profileID string) (int64, error) {
	result, err := s.exec(`DELETE FROM removal_requests WHERE profile_id = ?`, normalizeProfileID(profileID))
	if err != nil {
		return 0, fmt.Errorf("failed to delete history: %w", err)
	}
	return result.RowsAffected()
}

// GetPipelineStats counts each broker's latest request by pipeline stage.
func (s *Store) GetPipelineStats(profileID string) (map[PipelineStatus]int, error) {
	latest, err := s.LatestRequests(profileID)
	if err != nil {
		return nil, err
	}
	stats := map[PipelineStatus]int{}
	for _, r := range latest {
		stats[r.PipelineStatus]++
	}
	return stats, nil
}
