// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

// AddBrokerResponse stores a classified reply and sets resp.ID.
func (s *Store) AddBrokerResponse(resp *BrokerResponse) error {
	resp.ProfileID = normalizeProfileID(resp.ProfileID)
	now := time.Now()
	result, err := s.exec(`
		INSERT INTO broker_responses (profile_id, broker_id, broker_name, response_type, email_from, email_subject, email_body,
			form_url, confirm_url, confidence, needs_review, unverified, asks_ad_id, asks_id_doc, received_at, processed_at, created_at, message_id, held_reason)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		resp.ProfileID, resp.BrokerID, resp.BrokerName, resp.ResponseType, resp.EmailFrom, resp.EmailSubject, resp.EmailBody,
		resp.FormURL, resp.ConfirmURL, resp.Confidence, boolInt(resp.NeedsReview), boolInt(resp.Unverified), boolInt(resp.AsksAdID), boolInt(resp.AsksIDDoc), resp.ReceivedAt, now, now, resp.MessageID, resp.HeldReason)
	if err != nil {
		return fmt.Errorf("failed to insert broker response: %w", err)
	}
	if resp.ID, err = result.LastInsertId(); err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	return nil
}

// AddBrokerResponseIfNew stores resp unless the same reply (profile, broker,
// subject and received time) is already there, so overlapping or scheduled
// inbox scans do not pile up duplicates. inserted is false for a reply seen
// before, and resp.ID is then the existing row's.
func (s *Store) AddBrokerResponseIfNew(resp *BrokerResponse) (inserted bool, err error) {
	resp.ProfileID = normalizeProfileID(resp.ProfileID)
	now := time.Now()
	// one statement, so two scans racing cannot both pass the existence check
	result, err := s.exec(`
		INSERT INTO broker_responses (profile_id, broker_id, broker_name, response_type, email_from, email_subject, email_body,
			form_url, confirm_url, confidence, needs_review, unverified, asks_ad_id, asks_id_doc, received_at, processed_at, created_at, message_id, held_reason)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM broker_responses
			WHERE profile_id = ? AND broker_id = ? AND email_subject = ? AND received_at = ?)`,
		resp.ProfileID, resp.BrokerID, resp.BrokerName, resp.ResponseType, resp.EmailFrom, resp.EmailSubject, resp.EmailBody,
		resp.FormURL, resp.ConfirmURL, resp.Confidence, boolInt(resp.NeedsReview), boolInt(resp.Unverified), boolInt(resp.AsksAdID), boolInt(resp.AsksIDDoc), resp.ReceivedAt, now, now, resp.MessageID, resp.HeldReason,
		resp.ProfileID, resp.BrokerID, resp.EmailSubject, resp.ReceivedAt)
	if err != nil {
		return false, fmt.Errorf("failed to insert broker response: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 1 {
		resp.ID, err = result.LastInsertId()
		return true, err
	}
	var id int64
	err = s.queryRow(`SELECT id FROM broker_responses
		WHERE profile_id = ? AND broker_id = ? AND email_subject = ? AND received_at = ? LIMIT 1`,
		resp.ProfileID, resp.BrokerID, resp.EmailSubject, resp.ReceivedAt).Scan(&id)
	if err != nil {
		return false, fmt.Errorf("failed to check for existing broker response: %w", err)
	}
	resp.ID = id
	return false, nil
}

// Listing pages do not show bodies and can hold hundreds of rows, so they use
// the variant of the column list that leaves the body out.
const (
	brokerResponseCols = `id, profile_id, broker_id, broker_name, response_type, email_from, email_subject, email_body,
		form_url, confirm_url, confidence, needs_review, unverified, received_at, processed_at, created_at, reviewed, asks_ad_id, asks_id_doc, held_reason`
	brokerResponseColsNoBody = `id, profile_id, broker_id, broker_name, response_type, email_from, email_subject, '' AS email_body,
		form_url, confirm_url, confidence, needs_review, unverified, received_at, processed_at, created_at, reviewed, asks_ad_id, asks_id_doc, held_reason`
)

func scanBrokerResponse(row scanner) (*BrokerResponse, error) {
	var r BrokerResponse
	var review, unverified, reviewed, asksAdID, asksIDDoc int
	var received, processed, created, body, formURL, confirmURL sql.NullString
	if err := row.Scan(&r.ID, &r.ProfileID, &r.BrokerID, &r.BrokerName, &r.ResponseType, &r.EmailFrom, &r.EmailSubject, &body,
		&formURL, &confirmURL, &r.Confidence, &review, &unverified, &received, &processed, &created, &reviewed, &asksAdID, &asksIDDoc, &r.HeldReason); err != nil {
		return nil, err
	}
	r.EmailBody, r.FormURL, r.ConfirmURL = body.String, formURL.String, confirmURL.String
	r.NeedsReview, r.Unverified, r.Reviewed, r.AsksAdID, r.AsksIDDoc = review == 1, unverified == 1, reviewed == 1, asksAdID == 1, asksIDDoc == 1
	r.ReceivedAt, r.ProcessedAt, r.CreatedAt = parseFlexibleTimeString(received), parseFlexibleTimeString(processed), parseFlexibleTimeString(created)
	return &r, nil
}

func (s *Store) queryBrokerResponses(query string, args ...any) ([]BrokerResponse, error) {
	rows, err := s.query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query broker responses: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []BrokerResponse
	for rows.Next() {
		r, err := scanBrokerResponse(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan broker response: %w", err)
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// oneBrokerResponse runs a query for a single reply: nil, nil when there is none.
func (s *Store) oneBrokerResponse(what, query string, args ...any) (*BrokerResponse, error) {
	r, err := scanBrokerResponse(s.queryRow(query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to %s: %w", what, err)
	}
	return r, nil
}

// GetBrokerResponseByID returns the reply, or nil when it does not exist or
// belongs to another profile.
func (s *Store) GetBrokerResponseByID(id int64, profileID string) (*BrokerResponse, error) {
	return s.oneBrokerResponse("get broker response",
		`SELECT `+brokerResponseCols+` FROM broker_responses WHERE id = ? AND profile_id = ?`, id, normalizeProfileID(profileID))
}

// FindBrokerResponseBySubject returns the stored copy of one reply, matched the
// way AddBrokerResponseIfNew dedupes: subject plus received time, since
// brokers reuse subjects like "Re: your request" across distinct replies.
// A row stored without a received time (older versions) still matches on
// subject, after any exact match, so a rescan doesn't store it twice.
func (s *Store) FindBrokerResponseBySubject(profileID, brokerID, subject string, receivedAt time.Time) (*BrokerResponse, error) {
	return s.oneBrokerResponse("find broker response",
		`SELECT `+brokerResponseCols+` FROM broker_responses WHERE profile_id = ? AND broker_id = ? AND email_subject = ?
			AND (received_at = ? OR received_at IS NULL) ORDER BY received_at IS NULL LIMIT 1`,
		normalizeProfileID(profileID), brokerID, subject, receivedAt)
}

// UpdateBrokerResponseClassification changes a reply's verdict. A reply that
// belongs to another profile is left alone.
func (s *Store) UpdateBrokerResponseClassification(id int64, profileID string, responseType string, formURL, confirmURL string, confidence float64, needsReview bool) error {
	_, err := s.exec(`UPDATE broker_responses SET response_type = ?, form_url = ?, confirm_url = ?,
		confidence = ?, needs_review = ?, processed_at = ? WHERE id = ? AND profile_id = ?`,
		responseType, formURL, confirmURL, confidence, boolInt(needsReview), time.Now(), id, normalizeProfileID(profileID))
	if err != nil {
		return fmt.Errorf("failed to update broker response: %w", err)
	}
	return nil
}

// SetBrokerResponseUnverified records whether the reply's sender was
// unverified when it was classified, and why. Another profile's reply is left alone.
func (s *Store) SetBrokerResponseUnverified(id int64, profileID string, unverified bool, heldReason string) error {
	if _, err := s.exec(`UPDATE broker_responses SET unverified = ?, held_reason = ? WHERE id = ? AND profile_id = ?`, boolInt(unverified), heldReason, id, normalizeProfileID(profileID)); err != nil {
		return fmt.Errorf("failed to update broker response: %w", err)
	}
	return nil
}

// UpdateBrokerResponseBody replaces a stored body; another profile's reply is
// left alone.
func (s *Store) UpdateBrokerResponseBody(id int64, profileID string, body string) error {
	if _, err := s.exec(`UPDATE broker_responses SET email_body = ? WHERE id = ? AND profile_id = ?`, body, id, normalizeProfileID(profileID)); err != nil {
		return fmt.Errorf("failed to update broker response body: %w", err)
	}
	return nil
}

// MarkBrokerResponseReviewed is a person accepting a reply: the review flags
// clear, a rescan will not set them again, and a success or no-data verdict
// takes effect the way it would have had the sender been verified (the
// request moves to confirmed / no data held, and a no-data reply resolves its
// tasks). sql.ErrNoRows when no such reply exists for the profile.
func (s *Store) MarkBrokerResponseReviewed(id int64, profileID string) error {
	profileID = normalizeProfileID(profileID)
	r, err := s.GetBrokerResponseByID(id, profileID)
	if err != nil {
		return err
	}
	if r == nil {
		return sql.ErrNoRows
	}
	if _, err := s.exec(`UPDATE broker_responses SET needs_review = 0, unverified = 0, reviewed = 1,
		confidence = CASE WHEN response_type = 'no_data_held' THEN 1.0 ELSE confidence END WHERE id = ? AND profile_id = ?`, id, profileID); err != nil {
		return fmt.Errorf("failed to mark broker response reviewed: %w", err)
	}
	if r.ResponseType == "success" || r.ResponseType == "no_data_held" {
		return s.applyReplyStatus(r, r.ResponseType)
	}
	return nil
}

// manualReplyStatus maps the reply types a person may assign by hand to the
// stage the broker's latest request moves to.
var manualReplyStatus = map[string]PipelineStatus{
	"pending":               PipelineAwaitingResponse,
	"success":               PipelineConfirmed,
	"no_data_held":          PipelineNoData,
	"form_required":         PipelineFormRequired,
	"confirmation_required": PipelineAwaitingConfirmation,
	"rejected":              PipelineRejected,
}

// ManualReplyTypes lists the reply types SetBrokerResponseType accepts, sorted.
func ManualReplyTypes() []string {
	return slices.Sorted(maps.Keys(manualReplyStatus))
}

// ErrBadReplyType is returned by SetBrokerResponseType for a type a person
// cannot assign.
var ErrBadReplyType = errors.New("unknown reply type")

// SetBrokerResponseType is a person classifying a reply the classifier could
// not (or got wrong): the type is stored with full confidence, the review
// flags clear, a rescan leaves it alone, and the broker's request moves to the
// matching stage as if the reply had arrived classified that way. sql.ErrNoRows
// when no such reply exists for the profile.
func (s *Store) SetBrokerResponseType(id int64, profileID, responseType string) error {
	if _, ok := manualReplyStatus[responseType]; !ok {
		return ErrBadReplyType
	}
	profileID = normalizeProfileID(profileID)
	r, err := s.GetBrokerResponseByID(id, profileID)
	if err != nil {
		return err
	}
	if r == nil {
		return sql.ErrNoRows
	}
	if _, err := s.exec(`UPDATE broker_responses SET response_type = ?, confidence = 1.0, needs_review = 0,
		unverified = 0, reviewed = 1, processed_at = ? WHERE id = ? AND profile_id = ?`, responseType, time.Now(), id, profileID); err != nil {
		return fmt.Errorf("failed to set broker response type: %w", err)
	}
	return s.applyReplyStatus(r, responseType)
}

// applyReplyStatus moves the broker's latest request for a person-accepted
// reply. A reply older than the latest send answers an earlier request, and a
// reply with a newer one behind it is out of date, so both leave the stage
// alone (a no-data reply resolves its tasks regardless).
func (s *Store) applyReplyStatus(r *BrokerResponse, responseType string) error {
	if responseType == "no_data_held" {
		return s.ResolveFinalReply(r.ProfileID, r.BrokerID, false)
	}
	bs, err := s.GetBrokerStatus(r.ProfileID, r.BrokerID)
	if err != nil || r.ReceivedAt.Before(bs.LastSent.Truncate(time.Second)) {
		return nil
	}
	var newer int
	if err := s.queryRow(`SELECT COUNT(*) FROM broker_responses WHERE profile_id = ? AND broker_id = ? AND id != ? AND received_at > ?`,
		r.ProfileID, r.BrokerID, r.ID, r.ReceivedAt).Scan(&newer); err != nil || newer > 0 {
		return err
	}
	if err := s.OverridePipelineStatus(r.ProfileID, r.BrokerID, manualReplyStatus[responseType]); err != nil || responseType != "success" {
		return err
	}
	return s.ResolveFinalReply(r.ProfileID, r.BrokerID, false)
}

// GetAllBrokerResponses returns every reply of every profile, for
// reclassification: a full re-scan processes the whole shared inbox no matter
// which profile the caller has open.
func (s *Store) GetAllBrokerResponses() ([]BrokerResponse, error) {
	return s.queryBrokerResponses(`SELECT ` + brokerResponseCols + ` FROM broker_responses ORDER BY created_at DESC, id DESC`)
}

// GetBrokerResponsesForExport returns a profile's replies with bodies, oldest
// first, for `delistd export`.
func (s *Store) GetBrokerResponsesForExport(profileID string) ([]BrokerResponse, error) {
	return s.queryBrokerResponses(`SELECT `+brokerResponseCols+` FROM broker_responses WHERE profile_id = ? ORDER BY received_at ASC, id ASC`, normalizeProfileID(profileID))
}

// GetBrokerResponses lists a profile's newest replies, without bodies,
// optionally of one type or only those needing review.
func (s *Store) GetBrokerResponses(profileID, responseType string, needsReview bool, limit int) ([]BrokerResponse, error) {
	where, args := "profile_id = ?", []any{normalizeProfileID(profileID)}
	if responseType != "" {
		where += " AND response_type = ?"
		args = append(args, responseType)
	}
	if needsReview {
		where += " AND needs_review = 1"
	}
	return s.queryBrokerResponses(`SELECT `+brokerResponseColsNoBody+` FROM broker_responses WHERE `+where+` ORDER BY created_at DESC, id DESC LIMIT ?`, append(args, limit)...)
}

// GetResponseStats counts a profile's replies by type.
func (s *Store) GetResponseStats(profileID string) (map[string]int, error) {
	rows, err := s.query(`SELECT response_type, COUNT(*) FROM broker_responses WHERE profile_id = ? GROUP BY response_type`, normalizeProfileID(profileID))
	if err != nil {
		return nil, fmt.Errorf("failed to query response stats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int{}
	for rows.Next() {
		var kind string
		var n int
		if err := rows.Scan(&kind, &n); err != nil {
			return nil, fmt.Errorf("failed to scan response stat: %w", err)
		}
		out[kind] = n
	}
	return out, rows.Err()
}

// SetBrokerResponseAsks records whether the reply asks for an advertising ID
// and for an identity document. Another profile's reply is left alone.
func (s *Store) SetBrokerResponseAsks(id int64, profileID string, adID, idDoc bool) error {
	_, err := s.exec(`UPDATE broker_responses SET asks_ad_id = ?, asks_id_doc = ? WHERE id = ? AND profile_id = ?`, boolInt(adID), boolInt(idDoc), id, normalizeProfileID(profileID))
	return err
}
