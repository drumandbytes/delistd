// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/fsutil"
)

// noticeEvery is how often options.update_notice asks for the newest release.
const noticeEvery = 24 * time.Hour

// listCheck is ~/.delistd/list-check.json: what the last check found.
type listCheck struct {
	Checked time.Time `json:"checked"`
	InUse   string    `json:"in_use"` // hash of the lists in use at the time
	Newer   time.Time `json:"newer"`  // date of the release found, zero for none
}

func listCheckPath() string { return filepath.Join(filepath.Dir(UserBrokersPath()), "list-check.json") }

func loadListCheck() (c listCheck) {
	if raw, err := os.ReadFile(listCheckPath()); err != nil || json.Unmarshal(raw, &c) != nil {
		return listCheck{}
	}
	return c
}

// NewerLists returns the date of a newer release the last check found. It
// never connects. An update or an app upgrade since then clears it.
func NewerLists() (time.Time, bool) {
	c := loadListCheck()
	if c.Newer.IsZero() || customList() || c.InUse != dataset.Current().Hash() {
		return time.Time{}, false
	}
	return c.Newer, true
}

// CheckForNotice asks base for the newest release at most once a day. Call it
// only when the user turned options.update_notice on. A failed check also waits
// a day, so an outage is not hammered.
func CheckForNotice(ctx context.Context, base string, now time.Time) error {
	prev := loadListCheck()
	if age := now.Sub(prev.Checked); age >= 0 && age < noticeEvery || customList() {
		return nil
	}
	next := listCheck{Checked: now, InUse: dataset.Current().Hash()}
	if prev.InUse == next.InUse {
		next.Newer = prev.Newer
	}
	client, err := releaseClient(base)
	if err != nil {
		return err
	}
	// before connecting: a folder that cannot be written must not mean a request every minute
	if err := next.save(); err != nil {
		return err
	}
	p, err := client.Check(ctx)
	if err != nil {
		return fmt.Errorf("checking for newer lists: %w", err)
	}
	next.Newer = time.Time{}
	if p != nil {
		next.Newer = p.Manifest.IssuedAt
	}
	return next.save()
}

func (c listCheck) save() error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(listCheckPath()), 0o700); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(listCheckPath(), raw, 0o600)
}
