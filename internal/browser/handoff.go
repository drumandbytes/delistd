// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/fsutil"
)

// A remote Chrome has no window to solve a CAPTCHA in. While a page there waits
// for a person, a file named after its DevTools target says so, and `serve`
// (another process on the same data directory) shows that page and no other:
// the endpoint may be someone's own Chrome, full of unrelated tabs.

// handoffMaxAge drops what a killed process left behind.
const handoffMaxAge = 2 * time.Hour

var targetIDRE = regexp.MustCompile(`^[A-Fa-f0-9]{16,64}$`)

// Handoff is one page waiting for a person.
type Handoff struct {
	ID    string    `json:"-"`
	Host  string    `json:"host"`
	Since time.Time `json:"since"`
}

// HandoffDir is where the waiting pages are noted, next to config.yaml.
func HandoffDir(dataDir string) string { return filepath.Join(dataDir, "handoff") }

// RemoteConfigured reports whether Delistd uses somebody else's Chrome, whose
// pages are reached through the web UI instead of a window.
func RemoteConfigured() bool { return os.Getenv(config.ChromeURLEnv) != "" }

// Handoffs lists the waiting pages, oldest first.
func Handoffs(dir string) []Handoff {
	entries, _ := os.ReadDir(dir)
	var out []Handoff
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > handoffMaxAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
			continue
		}
		if h, ok := FindHandoff(dir, strings.TrimSuffix(e.Name(), ".json")); ok {
			out = append(out, h)
		}
	}
	slices.SortFunc(out, func(a, b Handoff) int { return a.Since.Compare(b.Since) })
	return out
}

// FindHandoff is one waiting page. The ID arrives in a URL, so it is checked
// before it becomes a file name.
func FindHandoff(dir, id string) (Handoff, bool) {
	if !targetIDRE.MatchString(id) {
		return Handoff{}, false
	}
	raw, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return Handoff{}, false
	}
	h := Handoff{ID: id}
	if json.Unmarshal(raw, &h) != nil || time.Since(h.Since) > handoffMaxAge {
		return Handoff{}, false
	}
	return h, true
}

// ForgetHandoff drops the note of a page that no longer exists.
func ForgetHandoff(dir, id string) {
	if targetIDRE.MatchString(id) {
		_ = os.Remove(filepath.Join(dir, id+".json"))
	}
}

// WebAddress is where the web UI was last opened, for a CLI that sends the user
// there: the port published by Docker is unknown inside the container.
func WebAddress(dataDir string) string {
	raw, err := os.ReadFile(webAddressFile(dataDir))
	if addr := string(raw); err == nil && webAddressRE.MatchString(addr) {
		return addr
	}
	return "http://localhost:8080"
}

// SaveWebAddress records it. Anything that isn't a plain origin is ignored: the
// value comes from a request header and ends up in a terminal.
func SaveWebAddress(dataDir, addr string) {
	if webAddressRE.MatchString(addr) {
		_ = fsutil.WriteFileAtomic(webAddressFile(dataDir), []byte(addr), 0o600)
	}
}

var webAddressRE = regexp.MustCompile(`^https?://[A-Za-z0-9.\-\[\]:]{1,255}$`)

func webAddressFile(dataDir string) string { return filepath.Join(dataDir, "web-address") }

// offerHandoff lets the web UI show the current page. It reports false when
// that isn't needed (a local Chrome has its own window) or didn't work.
func (b *Browser) offerHandoff(host string) bool {
	if b.config.RemoteURL == "" || b.config.HandoffDir == "" {
		return false
	}
	c := chromedp.FromContext(b.ctx)
	if c == nil || c.Target == nil {
		return false
	}
	id := string(c.Target.TargetID)
	if !targetIDRE.MatchString(id) {
		return false
	}
	raw, err := json.Marshal(Handoff{Host: host, Since: time.Now()})
	if err != nil || os.MkdirAll(b.config.HandoffDir, 0o700) != nil {
		return false
	}
	path := filepath.Join(b.config.HandoffDir, id+".json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "browser: the web UI can't show this page: %v\n", err)
		return false
	}
	b.handoffFile = path
	return true
}

func (b *Browser) withdrawHandoff() {
	if b.handoffFile != "" {
		_ = os.Remove(b.handoffFile)
		b.handoffFile = ""
	}
}
