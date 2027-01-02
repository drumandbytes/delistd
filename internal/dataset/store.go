// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package dataset

import (
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/datadir"
	"github.com/drumandbytes/delistd/internal/fsutil"
)

// ReleaseURL is the folder of the newest release. A release repository of its
// own keeps "latest" from meaning an app release.
const ReleaseURL = "https://github.com/drumandbytes/delistd-data/releases/latest/download/"

// saved is the downloaded release on disk. One file, so a crash cannot leave
// half an update.
type saved struct {
	Manifest json.RawMessage `json:"manifest"`
	Bundle   []byte          `json:"bundle"`
	// Embedded is the hash of the lists built into the binary that saved this.
	// After an app upgrade it differs and the new built-in lists win.
	Embedded string `json:"embedded"`
	// Revoked collects every key id any accepted release revoked.
	Revoked []string `json:"revoked,omitempty"`
}

// Path is where the downloaded release is kept, "" without a home directory.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(datadir.Of(home), "data-release.json")
}

// Lists are the lists in use. Release is nil for the built-in ones.
type Lists struct {
	Files
	Release *Manifest
}

var embedded, embeddedHash = builtIn(Files{
	Brokers: data.BrokersYAML, BrokersVerified: data.BrokersVerifiedYAML,
	Social: data.SocialYAML, Authorities: data.AuthoritiesYAML,
})

func builtIn(f Files) (lists func() *Lists, hash func() string) {
	l := &Lists{Files: f}
	return func() *Lists { return l }, sync.OnceValue(l.Hash)
}

var cache struct {
	sync.Mutex
	path  string
	mod   time.Time
	size  int64
	lists *Lists
}

// Current returns the downloaded release, or the built-in lists when there is
// none, the app was upgraded since, or it no longer verifies. The pointer stays
// the same until the lists change.
func Current() *Lists {
	p := Path()
	st, err := os.Stat(p)
	if p == "" || err != nil {
		return embedded()
	}
	cache.Lock()
	defer cache.Unlock()
	if cache.lists != nil && cache.path == p && cache.mod.Equal(st.ModTime()) && cache.size == st.Size() {
		return cache.lists
	}
	lists := embedded()
	if s, err := load(p); err == nil && s.Embedded == embeddedHash() {
		m, _, err := Verify(s.Manifest, trusted(), s.Revoked)
		if err == nil {
			var f Files
			if f, err = m.Open(s.Bundle); err == nil {
				lists = &Lists{Files: f, Release: &m}
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "ignoring the downloaded lists (%v); run `delistd update` to fetch them again\n", err)
		}
	}
	cache.path, cache.mod, cache.size, cache.lists = p, st.ModTime(), st.Size(), lists
	return lists
}

// Parsed caches what parse makes of the current lists until they change.
func Parsed[T any](parse func(Files) T) func() T {
	var (
		mu   sync.Mutex
		from *Lists
		val  T
	)
	return func() T {
		cur := Current()
		mu.Lock()
		defer mu.Unlock()
		if from != cur {
			from, val = cur, parse(cur.Files)
		}
		return val
	}
}

func load(path string) (saved, error) {
	var s saved
	raw, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

// Client fetches releases from Base over HTTP.
type Client struct {
	HTTP *http.Client
	Base string // ReleaseURL, or a test server; ends in a slash
	// BuiltIn dates the lists in this binary: a release issued before it is
	// older than what the user already has.
	BuiltIn time.Time
	Now     func() time.Time
}

// Pending is a verified release that differs from the lists in use.
type Pending struct {
	Manifest Manifest
	client   Client
	raw      []byte
	revoked  []string
}

// Check fetches and verifies the newest manifest. It returns nil when the lists
// in use are already current.
func (c Client) Check(ctx context.Context) (*Pending, error) {
	keys := trusted()
	if len(keys) == 0 {
		return nil, ErrNoKeys
	}
	raw, err := c.get(ctx, ManifestName, maxManifest)
	if err != nil {
		return nil, err
	}
	var prev saved
	if p := Path(); p != "" {
		prev, _ = load(p) // missing or damaged: nothing to compare with
	}
	m, _, err := Verify(raw, keys, prev.Revoked)
	if err != nil {
		return nil, err
	}
	if m.IssuedAt.After(c.Now().Add(maxFuture)) {
		return nil, fmt.Errorf("the release is dated in the future (%s); check this computer's clock", m.IssuedAt.Format(time.DateOnly))
	}
	revoked := slices.Clone(prev.Revoked)
	for _, id := range m.RevokedKeys {
		if !slices.Contains(revoked, id) {
			revoked = append(revoked, id)
		}
	}
	// What the last accepted release says counts only while its key is good, so
	// a stolen key cannot block the release that revokes it.
	if old, _, err := Verify(prev.Manifest, keys, revoked); err == nil {
		if m.IssuedAt.Before(old.IssuedAt) {
			return nil, fmt.Errorf("the server offers an older release (%s) than the one already seen (%s)",
				m.IssuedAt.Format(time.DateOnly), old.IssuedAt.Format(time.DateOnly))
		}
		if m.IssuedAt.Equal(old.IssuedAt) && m.SHA256 != old.SHA256 {
			return nil, errors.New("the server offers a different release under a date already seen")
		}
	}
	seenPath := Path()
	if seenPath != "" {
		seenPath += ".seen"
	}
	cur := Current()
	if m.SHA256 == cur.Hash() && len(revoked) == len(prev.Revoked) {
		if seenPath != "" && os.MkdirAll(filepath.Dir(seenPath), 0o700) == nil {
			_ = fsutil.WriteFileAtomic(seenPath, raw, 0o644) // best effort
		}
		return nil, nil
	}
	if cur.Release == nil && m.IssuedAt.Before(c.BuiltIn) {
		return nil, nil
	}
	// also older than the newest release seen without installing it
	if seenPath != "" {
		if b, err := os.ReadFile(seenPath); err == nil {
			if seen, _, err := Verify(b, keys, revoked); err == nil && m.IssuedAt.Before(seen.IssuedAt) {
				return nil, fmt.Errorf("the server offers an older release (%s) than the one already seen (%s)",
					m.IssuedAt.Format(time.DateOnly), seen.IssuedAt.Format(time.DateOnly))
			}
		}
	}
	return &Pending{Manifest: m, client: c, raw: raw, revoked: revoked}, nil
}

// ErrNoRelease: nothing is published yet.
var ErrNoRelease = errors.New("no release found")

// Latest downloads and verifies the newest release, whatever is in use here.
func (c Client) Latest(ctx context.Context) (Manifest, Files, error) {
	raw, err := c.get(ctx, ManifestName, maxManifest)
	if err != nil {
		return Manifest{}, Files{}, err
	}
	m, _, err := Verify(raw, trusted(), nil)
	if err != nil {
		return m, Files{}, err
	}
	bundle, err := c.get(ctx, BundleName, maxBundle)
	if err != nil {
		return m, Files{}, err
	}
	f, err := m.Open(bundle)
	return m, f, err
}

// Fetch downloads the lists and checks them against the manifest.
func (p *Pending) Fetch(ctx context.Context) (Files, []byte, error) {
	bundle, err := p.client.get(ctx, BundleName, maxBundle)
	if err != nil {
		return Files{}, nil, err
	}
	f, err := p.Manifest.Open(bundle)
	return f, bundle, err
}

// Save makes a fetched bundle the lists in use.
func (p *Pending) Save(bundle []byte) error {
	raw, err := json.Marshal(saved{Manifest: p.raw, Bundle: bundle, Embedded: embeddedHash(), Revoked: p.revoked})
	if err != nil {
		return err
	}
	path := Path()
	if path == "" {
		return errors.New("no home directory to save the lists in")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(path, raw, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	cache.Lock()
	cache.lists = nil
	cache.Unlock()
	return nil
}

func (c Client) get(ctx context.Context, name string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(c.Base, "/")+"/"+name, nil)
	if err != nil {
		return nil, fmt.Errorf("bad URL: %w", err)
	}
	req.Header.Set("User-Agent", "delistd-update-brokers")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNoRelease
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%s is too large", name)
	}
	return b, nil
}

// SetTrustedKeys replaces the built-in keys until the returned func runs. For
// tests, so Build also compresses fast from then on: under the race detector the
// best level takes seconds per release.
func SetTrustedKeys(keys ...ed25519.PublicKey) (restore func()) {
	old := trusted
	compression = gzip.BestSpeed
	trusted = func() []ed25519.PublicKey { return keys }
	cache.Lock()
	cache.lists = nil
	cache.Unlock()
	return func() { trusted = old }
}

// SetBuiltIn replaces the built-in lists until the returned func runs. For
// tests: parsing the real ones takes seconds under the race detector.
func SetBuiltIn(f Files) (restore func()) {
	lists, hash := embedded, embeddedHash
	embedded, embeddedHash = builtIn(f)
	return func() { embedded, embeddedHash = lists, hash }
}
