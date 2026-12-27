// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/drumandbytes/delistd/internal/fsutil"
)

// DeadEmail is an address that bounced for this user. Keeping the address,
// not a copy of the broker, lets the rest of the published entry keep
// updating, and a corrected address in a later list no longer matches.
type DeadEmail struct {
	Email  string `yaml:"email"`
	Reason string `yaml:"reason,omitempty"`
	Date   string `yaml:"date,omitempty"` // YYYY-MM-DD it was cleared
}

type deadFile struct {
	Emails []DeadEmail `yaml:"emails"`
}

// DeadEmailsPath sits next to LocalPath; "" when there is no home directory.
func DeadEmailsPath() string {
	if p := LocalPath(); p != "" {
		return filepath.Join(filepath.Dir(p), "dead-emails.yaml")
	}
	return ""
}

// LoadDeadEmails returns the user's dead addresses; a missing file is none.
func LoadDeadEmails() ([]DeadEmail, error) {
	p := DeadEmailsPath()
	if p == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f deadFile
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", p, err)
	}
	return f.Emails, nil
}

// AddDeadEmails records addresses as dead, skipping ones already recorded.
func AddDeadEmails(add ...DeadEmail) error {
	if DeadEmailsPath() == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(DeadEmailsPath()), 0o700); err != nil {
		return err
	}
	// cross-process: `bounces clear` and `serve` can both add
	release, err := fsutil.Lock(DeadEmailsPath()+".lock", 10*time.Second)
	if err != nil {
		return err
	}
	defer release()
	have, err := LoadDeadEmails()
	if err != nil {
		return err
	}
	n := len(have)
	for _, d := range add {
		if findDead(have, d.Email) == nil {
			have = append(have, d)
		}
	}
	if len(have) == n {
		return nil
	}
	out, err := yaml.Marshal(deadFile{Emails: have})
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(DeadEmailsPath(), out, 0o644)
}

func findDead(list []DeadEmail, email string) *DeadEmail {
	for i := range list {
		if email != "" && strings.EqualFold(list[i].Email, email) {
			return &list[i]
		}
	}
	return nil
}

// clearDead blanks every broker whose current address is dead, noted the way
// MarkEmailUnreachable notes it.
func (db *BrokerDatabase) clearDead(dead []DeadEmail) {
	for i := range db.Brokers {
		if d := findDead(dead, db.Brokers[i].Email); d != nil {
			markUnreachable(&db.Brokers[i], d.Reason, d.Date)
		}
	}
}

// What MarkEmailUnreachable appends; older cleanup-bounces versions copied the
// whole entry with this note into brokers.local.yaml.
var clearedNoteRe = regexp.MustCompile(`\s*Email (\S+) became undeliverable \((.*), (\d{4}-\d{2}-\d{2})\) - cleared, needs a working address\.$`)

// pinnedByClear reports whether local is a copy cleanup-bounces made of
// published: no email, the cleared note last, and every other field, notes
// before that note included, still equal to the published entry. Anything the
// user changed fails the comparison and the entry is left alone.
func pinnedByClear(local, published Broker) (DeadEmail, bool) {
	m := clearedNoteRe.FindStringSubmatch(local.Notes)
	if local.Email != "" || m == nil {
		return DeadEmail{}, false
	}
	stripped := local
	stripped.Email = published.Email
	stripped.Notes = strings.TrimSpace(strings.TrimSuffix(local.Notes, m[0]))
	published.Notes = strings.TrimSpace(published.Notes)
	if !reflect.DeepEqual(stripped, published) {
		return DeadEmail{}, false
	}
	return DeadEmail{Email: m[1], Reason: m[2], Date: m[3]}, true
}
