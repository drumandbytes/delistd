// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"fmt"
	"github.com/drumandbytes/delistd/internal/datadir"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// LocalPath holds brokers the user added or corrected themselves. It's kept
// apart from UserBrokersPath because `delistd update` replaces that file
// wholesale - additions written there were silently lost on the next update.
// Entries are merged over whichever list is in use (except an explicit
// --brokers file); same id = the local entry wins.
func LocalPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(datadir.Of(home), "brokers.local.yaml")
}

// LoadLocal returns the user's own entries; a missing file is an empty list.
func LoadLocal() (*BrokerDatabase, error) {
	p := LocalPath()
	if p == "" {
		return &BrokerDatabase{}, nil
	}
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return &BrokerDatabase{}, nil
	}
	return LoadFromFile(p)
}

// SaveLocal adds b to the user's own entries, replacing one with the same id.
func SaveLocal(b Broker) error {
	local, err := LoadLocal()
	if err != nil {
		return err
	}
	if existing := local.FindByID(b.ID); existing != nil {
		*existing = b
	} else {
		local.Brokers = append(local.Brokers, b)
	}
	if err := os.MkdirAll(filepath.Dir(LocalPath()), 0o700); err != nil {
		return err
	}
	return local.Save(LocalPath())
}

func withLocal(db *BrokerDatabase, err error) (*BrokerDatabase, error) {
	if err != nil {
		return db, err
	}
	local, err := LoadLocal()
	if err != nil {
		return nil, fmt.Errorf("your own broker entries (%s): %w", LocalPath(), err)
	}
	dead, err := LoadDeadEmails()
	if err != nil {
		return nil, fmt.Errorf("your dead broker addresses (%s): %w", DeadEmailsPath(), err)
	}
	var kept []Broker
	var migrated []DeadEmail
	for _, b := range local.Brokers {
		existing := db.FindByID(b.ID)
		if existing != nil {
			if d, ok := pinnedByClear(b, *existing); ok {
				migrated = append(migrated, d)
				continue
			}
			*existing = b
		} else {
			db.Brokers = append(db.Brokers, b)
		}
		kept = append(kept, b)
	}
	if len(migrated) > 0 {
		dead = append(dead, migrated...)
		migrateClearCopies(local, kept, migrated)
	}
	db.clearDead(dead)
	return db, nil
}

// migrateClearCopies turns the whole-entry copies cleanup-bounces used to save
// into dead-list entries, once. Best effort: the merge above already treats
// them that way in memory, so a read-only home only means it runs again.
func migrateClearCopies(local *BrokerDatabase, kept []Broker, migrated []DeadEmail) {
	if AddDeadEmails(migrated...) != nil {
		return // keep the copies until their addresses are safely recorded
	}
	local.Brokers = kept
	_ = local.Save(LocalPath())
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// letters that don't decompose into base letter + accent under NFD
var foldLetters = strings.NewReplacer("ß", "ss", "ø", "o", "æ", "ae", "œ", "oe", "ł", "l", "đ", "d", "þ", "th")

// NewID derives an id from a broker name, folding diacritics so EU company
// names stay readable ("Corner Shop OÜ" -> "corner-shop-ou").
func NewID(name string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(foldLetters.Replace(strings.ToLower(strings.TrimSpace(name)))) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return strings.Trim(slugRe.ReplaceAllString(b.String(), "-"), "-")
}
