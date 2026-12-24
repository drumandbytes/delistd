// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Command iab-check compares the IAB Global Vendor List with what was last
// reviewed for the brokers in vendors.json, and reports what changed. It never
// edits brokers.yaml.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
)

// reviewed is the state of a vendor's entry when someone last looked at it.
type reviewed struct {
	ID      int    `json:"gvl_id"`
	Email   bool   `json:"user_provided_data"` // declares TCF category 7
	Privacy string `json:"privacy,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
}

type vendor struct {
	DataDeclaration []int  `json:"dataDeclaration"`
	DeletedDate     string `json:"deletedDate"`
	URLs            []struct {
		LangID  string `json:"langId"`
		Privacy string `json:"privacy"`
	} `json:"urls"`
}

func (v vendor) state(id int) reviewed {
	r := reviewed{ID: id, Email: slices.Contains(v.DataDeclaration, 7), Deleted: v.DeletedDate != ""}
	for _, u := range v.URLs {
		if u.LangID == "en" || r.Privacy == "" {
			r.Privacy = u.Privacy
		}
	}
	return r
}

// check returns one report line per change and brings seen up to date.
func check(seen map[string]reviewed, vendors map[string]vendor, emailed map[string]bool) []string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(seen)) {
		old := seen[id]
		mail, ok := emailed[id]
		if !ok {
			out = append(out, fmt.Sprintf("- `%s`: no longer in brokers.yaml; dropped from vendors.json.", id))
			delete(seen, id)
			continue
		}
		v, ok := vendors[fmt.Sprint(old.ID)]
		now := reviewed{ID: old.ID, Email: old.Email, Privacy: old.Privacy, Deleted: true}
		if ok {
			now = v.state(old.ID)
		}
		var changes []string
		switch {
		case now.Deleted && !old.Deleted:
			changes = append(changes, "removed from the vendor list")
		case !now.Deleted && old.Deleted:
			changes = append(changes, "back on the vendor list")
		}
		if now.Email && !old.Email && !mail {
			changes = append(changes, "now declares user-provided data, and we do not email it")
		}
		if !now.Email && old.Email && mail {
			changes = append(changes, "no longer declares user-provided data, and we email it")
		}
		if now.Privacy != old.Privacy {
			changes = append(changes, "privacy policy moved to "+now.Privacy)
		}
		if len(changes) > 0 {
			out = append(out, fmt.Sprintf("- `%s` (vendor %d): %s.", id, old.ID, strings.Join(changes, "; ")))
		}
		seen[id] = now
	}
	return out
}

func main() {
	gvl := flag.String("gvl", "https://vendor-list.consensu.org/v3/vendor-list.json", "vendor list URL or file")
	brokers := flag.String("brokers", "data/brokers.yaml", "broker list")
	seenPath := flag.String("seen", "scripts/iab-check/vendors.json", "last reviewed state, updated in place")
	flag.Parse()
	if err := run(*gvl, *brokers, *seenPath, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(gvl, brokersPath, seenPath string, out io.Writer) error {
	raw, err := read(gvl)
	if err != nil {
		return err
	}
	var list struct {
		Vendors map[string]vendor `json:"vendors"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("parsing vendor list: %w", err)
	}
	if len(list.Vendors) == 0 {
		return fmt.Errorf("vendor list is empty")
	}
	db, err := broker.LoadFromFile(brokersPath)
	if err != nil {
		return err
	}
	emailed := map[string]bool{}
	for _, b := range db.Brokers {
		emailed[b.ID] = b.Email != ""
	}
	old, err := os.ReadFile(seenPath)
	if err != nil {
		return err
	}
	seen := map[string]reviewed{}
	if err := json.Unmarshal(old, &seen); err != nil {
		return fmt.Errorf("parsing %s: %w", seenPath, err)
	}
	for _, line := range check(seen, list.Vendors, emailed) {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(seen); err != nil {
		return err
	}
	if bytes.Equal(buf.Bytes(), old) {
		return nil
	}
	return os.WriteFile(seenPath, buf.Bytes(), 0o600)
}

func read(src string) ([]byte, error) {
	if !strings.HasPrefix(src, "https://") {
		return os.ReadFile(src)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(src)
	if err != nil {
		return nil, fmt.Errorf("fetching vendor list: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching vendor list: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}
