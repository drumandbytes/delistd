// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"time"

	"github.com/drumandbytes/delistd/internal/fsutil"
)

// Mail that went out but whose history row could not be written is kept in a
// small journal next to history.db, so a restart still knows not to send it
// again. The next NewStore that can write replays it into the database and
// removes the file. Reads and writes hold a cross-process lock.
const unrecordedFile = "unrecorded-sends.jsonl"

type unrecordedEntry struct {
	Kind      string    `json:"kind"` // "broker" or "account"
	ProfileID string    `json:"profile"`
	TargetID  string    `json:"target"` // broker or platform id
	Name      string    `json:"name,omitempty"`
	To        string    `json:"to,omitempty"`
	Subject   string    `json:"subject,omitempty"`
	Template  string    `json:"template,omitempty"`
	MessageID string    `json:"message_id,omitempty"`
	Minimal   bool      `json:"minimal,omitempty"`
	At        time.Time `json:"at"`
}

func (s *Store) journalLock() (func(), error) {
	return fsutil.Lock(s.journalPath+".lock", 5*time.Second)
}

func (s *Store) appendUnrecorded(e unrecordedEntry) error {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	release, err := s.journalLock()
	if err != nil {
		return err
	}
	defer release()
	f, err := os.OpenFile(s.journalPath, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	// a torn last line (crash mid-write) would swallow this entry too: end it first
	if st, err := f.Stat(); err == nil && st.Size() > 0 {
		var last [1]byte
		if _, err := f.ReadAt(last[:], st.Size()-1); err == nil && last[0] != '\n' {
			line = append([]byte{'\n'}, line...)
		}
	}
	if _, err := f.Write(line); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// JournalUnrecordedSend notes a removal email that went out but could not be
// stored (see Store.Add), for UnrecordedSendSince and the next replay.
func (s *Store) JournalUnrecordedSend(r *Record) error {
	return s.appendUnrecorded(unrecordedEntry{Kind: "broker", ProfileID: normalizeProfileID(r.ProfileID), TargetID: r.BrokerID,
		Name: r.BrokerName, To: r.Email, Template: r.Template, MessageID: r.MessageID, Minimal: r.Minimal, At: r.SentAt})
}

// JournalUnrecordedAccount is JournalUnrecordedSend for an account-deletion email.
func (s *Store) JournalUnrecordedAccount(r *AccountRequest) error {
	return s.appendUnrecorded(unrecordedEntry{Kind: "account", ProfileID: normalizeProfileID(r.ProfileID), TargetID: r.PlatformID,
		To: r.To, Subject: r.Subject, MessageID: r.MessageID, At: r.SentAt})
}

func (s *Store) readUnrecorded() []unrecordedEntry {
	raw, err := os.ReadFile(s.journalPath)
	if err != nil {
		return nil
	}
	var out []unrecordedEntry
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var e unrecordedEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.TargetID != "" { // a torn last line is dropped
			out = append(out, e)
		}
	}
	return out
}

// unrecordedSentSince counts journaled sends of the given profiles at or after
// since: they went out but are not in the database yet, so the daily cap
// must see them.
func (s *Store) unrecordedSentSince(profileIDs []string, since time.Time) int {
	release, err := s.journalLock()
	if err != nil {
		return 0
	}
	defer release()
	n := 0
	for _, e := range s.readUnrecorded() {
		if e.At.Before(since) {
			continue
		}
		for _, id := range profileIDs {
			if e.ProfileID == normalizeProfileID(id) {
				n++
				break
			}
		}
	}
	return n
}

// recorded reports whether the database already holds this entry: same
// profile and target, and the same message id (or send time without one).
func (s *Store) recorded(e unrecordedEntry) bool {
	table, col := "removal_requests", "broker_id"
	if e.Kind == "account" {
		table, col = "account_requests", "platform_id"
	}
	q := `SELECT COUNT(*) FROM ` + table + ` WHERE profile_id = ? AND ` + col + ` = ? AND `
	args := []any{e.ProfileID, e.TargetID}
	if e.MessageID != "" {
		q += `message_id = ?`
		args = append(args, e.MessageID)
	} else {
		q += `sent_at = ?`
		args = append(args, e.At)
	}
	var n int
	return s.queryRow(q, args...).Scan(&n) == nil && n > 0
}

// UnrecordedSendSince returns when the journal says this profile's mail of
// kind ("broker" or "account") to target went out unrecorded within
// ResendCooldown.
func (s *Store) UnrecordedSendSince(kind, profileID, targetID string) (time.Time, bool) {
	release, err := s.journalLock()
	if err != nil {
		return time.Time{}, false
	}
	defer release()
	profileID = normalizeProfileID(profileID)
	for _, e := range s.readUnrecorded() {
		if e.Kind == kind && e.ProfileID == profileID && e.TargetID == targetID && time.Since(e.At) < ResendCooldown {
			return e.At, true
		}
	}
	return time.Time{}, false
}

// replayUnrecorded stores journaled sends and drops them from the file. What
// still fails stays for the next open, unless it is older than ResendCooldown
// (the journal only guards the cooldown, so it must not grow forever). Rows
// already in the database are skipped, so a crash between the inserts and the
// rewrite does not store everything twice.
func (s *Store) replayUnrecorded() {
	if _, err := os.Stat(s.journalPath); err != nil {
		return
	}
	release, err := s.journalLock()
	if err != nil {
		return
	}
	defer release()
	var left []byte
	for _, e := range s.readUnrecorded() {
		if s.recorded(e) {
			continue
		}
		var err error
		switch e.Kind {
		case "account":
			err = s.AddAccountRequest(&AccountRequest{ProfileID: e.ProfileID, PlatformID: e.TargetID, To: e.To, Subject: e.Subject,
				MessageID: e.MessageID, Method: AccountMailSMTP, Status: "sent", SentAt: e.At})
		default:
			err = s.Add(&Record{ProfileID: e.ProfileID, BrokerID: e.TargetID, BrokerName: e.Name, Email: e.To, Template: e.Template,
				Status: StatusSent, MessageID: e.MessageID, SentAt: e.At, Minimal: e.Minimal})
		}
		if err != nil && time.Since(e.At) < ResendCooldown {
			line, _ := json.Marshal(e)
			left = append(left, append(line, '\n')...)
		}
	}
	if len(left) == 0 {
		_ = os.Remove(s.journalPath)
		return
	}
	_ = fsutil.WriteFileAtomic(s.journalPath, left, 0o600)
}
