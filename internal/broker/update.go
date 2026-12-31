// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/fsutil"
	"github.com/drumandbytes/delistd/internal/social"
)

// DefaultUpdateURL is where `delistd update` and the web UI's update button
// fetch the signed lists from. Releases up to 3.x read data/brokers.yaml on the
// main branch instead, so its format may only gain optional fields.
const DefaultUpdateURL = dataset.ReleaseURL

// ErrBulkChange is Update refusing a list that changes too many entries; force overrides it.
var ErrBulkChange = errors.New("refusing to replace the local copy")

// UpdateResult reports what Update did. Changed is false when the server
// answered 304 (nothing new); with checkOnly, Changed means "an update is
// available" and nothing was written.
type UpdateResult struct {
	Changed bool
	Before  int // entries in the published list before the update
	Count   int // entries in the downloaded list (0 unless written)
	Own     int // the user's own entries (LocalPath), kept across updates
	// EmailsChanged counts entries of the current list whose email, opt-out
	// URL or website domain differs in the download, plus ids added or
	// removed (0 when nothing was downloaded).
	EmailsChanged int
	Path          string
	// Issued is the date of the signed release, zero for an unsigned source.
	Issued time.Time
	// Changes is everything a signed release changes, in all lists. A check and
	// a refusal fill it too.
	Changes []dataset.Change
}

func etagPath() string {
	return filepath.Join(filepath.Dir(UserBrokersPath()), "brokers.etag")
}

// MaxEmailChangeShare is the share of entries whose address, links or id may
// change in one update before it is refused without force: the list decides
// where personal data is mailed, and an honest update moves a few, not a fifth.
const MaxEmailChangeShare = 0.2

// emailsChanged counts the entries whose mailing address or link targets
// moved: a different email, opt_out_url or website host (the fill/confirm
// allowlist, Domains), plus every id removed from or added to the list, so a
// renamed id cannot slip a new address past the check.
func emailsChanged(old, updated *BrokerDatabase) int {
	norm := func(b Broker) string {
		return strings.ToLower(strings.TrimSpace(b.Email)) + "|" + strings.ToLower(strings.TrimSpace(b.OptOutURL)) + "|" + strings.Join(b.Domains(), ",")
	}
	was := make(map[string]string, len(old.Brokers))
	for _, b := range old.Brokers {
		was[strings.ToLower(b.ID)] = norm(b)
	}
	n := 0
	now := make(map[string]bool, len(updated.Brokers))
	for _, b := range updated.Brokers {
		id := strings.ToLower(b.ID)
		now[id] = true
		if prev, ok := was[id]; !ok || prev != norm(b) {
			n++
		}
	}
	for id := range was {
		if !now[id] {
			n++
		}
	}
	return n
}

// CurrentCount is the size of the published list (without the user's own
// entries), 0 if it can't load.
func CurrentCount() int {
	db, err := loadPublished()
	if err != nil {
		return 0
	}
	return len(db.Brokers)
}

// secureSource requires https: the list sets where removal emails go and which
// domains get personal data, so a plain-http download could be swapped on the
// way. Plain http is allowed only to a loopback address (a local test server).
func secureSource(u *url.URL) error {
	if u.Scheme == "https" {
		return nil
	}
	if ip := net.ParseIP(u.Hostname()); u.Scheme == "http" && (ip.IsLoopback() || u.Hostname() == "localhost") {
		return nil
	}
	return fmt.Errorf("broker list URL must use https: %s", u.Redacted())
}

// Update replaces the lists with the ones at url. A url ending in "/" is the
// folder of a signed release (updateSigned). Any other is one unsigned YAML
// file the user chose (updateFrom).
func Update(ctx context.Context, url string, checkOnly, force bool) (UpdateResult, error) {
	if strings.HasSuffix(url, "/") {
		return updateSigned(ctx, url, checkOnly, force)
	}
	return updateFrom(ctx, url, checkOnly, force)
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		return secureSource(next.URL)
	}}
}

// customList reports whether a list from --url is in use. It hides the
// published one until a plain update removes it.
func customList() bool {
	_, err := os.Stat(UserBrokersPath())
	return err == nil && !downloadedIsStale()
}

func releaseClient(base string) (dataset.Client, error) {
	u, err := url.Parse(base)
	if err != nil {
		return dataset.Client{}, fmt.Errorf("bad URL: %w", err)
	}
	return dataset.Client{HTTP: httpClient(), Base: base, BuiltIn: embeddedListDate(), Now: time.Now}, secureSource(u)
}

// updateSigned installs a signed release of all the lists. The signature says
// who made it; the validators and the bulk-change check still apply.
func updateSigned(ctx context.Context, base string, checkOnly, force bool) (UpdateResult, error) {
	res := UpdateResult{Before: CurrentCount(), Path: dataset.Path()}
	if local, err := LoadLocal(); err == nil {
		res.Own = len(local.Brokers)
	}
	client, err := releaseClient(base)
	if err != nil {
		return res, err
	}
	p, err := client.Check(ctx)
	if err != nil {
		return res, err
	}
	res.Changed = p != nil || customList()
	if p != nil {
		bundle, err := reviewRelease(ctx, p, force || checkOnly, &res)
		if err != nil {
			return res, err
		}
		if !checkOnly {
			if err := p.Save(bundle); err != nil {
				return res, err
			}
		}
	}
	if checkOnly {
		return res, nil
	}
	// also when nothing changed: a leftover from 3.x would keep warning that it is ignored
	for _, old := range []string{UserBrokersPath(), etagPath(), stampPath()} {
		if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
			return res, fmt.Errorf("saved the lists, but an older broker list is in the way: %w", err)
		}
	}
	if res.Changed {
		res.Count = CurrentCount()
	}
	return res, nil
}

// reviewRelease downloads a release, runs the checks and records in res what it
// changes. It writes nothing.
func reviewRelease(ctx context.Context, p *dataset.Pending, force bool, res *UpdateResult) ([]byte, error) {
	files, bundle, err := p.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	if err := CheckLists(files); err != nil {
		return nil, fmt.Errorf("refusing to replace the local copy - %w", err)
	}
	cur := dataset.Current().Files
	res.Issued = p.Manifest.IssuedAt
	if res.Changes, err = dataset.Diff(cur, files); err != nil {
		return nil, err
	}
	for _, l := range [][2][]byte{{cur.Brokers, files.Brokers}, {cur.BrokersVerified, files.BrokersVerified}} {
		old, err := Parse(l[0])
		if err != nil {
			return nil, err
		}
		now, err := Parse(l[1])
		if err != nil {
			return nil, err
		}
		n := emailsChanged(old, now)
		res.EmailsChanged = max(res.EmailsChanged, n)
		if err := checkBulk(n, len(old.Brokers), force); err != nil {
			return nil, err
		}
	}
	return bundle, nil
}

var errTruncated = errors.New("looks truncated")

// CheckLists runs every list of a release through its validator. The signing
// tool uses it too, so it cannot publish what clients refuse.
func CheckLists(f dataset.Files) error {
	if _, err := Validate(f.Brokers, MinSaneBrokerCount); err != nil {
		return err
	}
	if _, err := Validate(f.BrokersVerified, MinVerifiedBrokerCount); err != nil {
		return fmt.Errorf("verified list: %w", err)
	}
	if list, err := social.Parse(f.Social); err != nil || len(list) < social.MinSaneCount {
		return fmt.Errorf("account checklist: %d entries: %w", len(list), cmp.Or(err, errTruncated))
	}
	if list, err := dpa.Parse(f.Authorities); err != nil || len(list) < dpa.MinSaneCount {
		return fmt.Errorf("authorities: %d entries: %w", len(list), cmp.Or(err, errTruncated))
	}
	return nil
}

func checkBulk(changed, of int, force bool) error {
	if !force && of > 0 && float64(changed) > MaxEmailChangeShare*float64(of) {
		return fmt.Errorf("%w - %d of %d entries changed their email address (more than %.0f%%); if that is expected, run `delistd update --force`",
			ErrBulkChange, changed, of, MaxEmailChangeShare*100)
	}
	return nil
}

// updateFrom fetches url into UserBrokersPath, conditionally (If-None-Match on the
// last ETag), and only after Validate accepts it - a truncated or malformed
// download never replaces the working copy. A download that changes the email,
// links or ids of more than MaxEmailChangeShare of the current entries is refused unless
// force is set; the result says how many changed.
func updateFrom(ctx context.Context, url string, checkOnly, force bool) (UpdateResult, error) {
	res := UpdateResult{Before: CurrentCount(), Path: UserBrokersPath()}
	if local, err := LoadLocal(); err == nil {
		res.Own = len(local.Brokers)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return res, fmt.Errorf("bad URL: %w", err)
	}
	if err := secureSource(req.URL); err != nil {
		return res, err
	}
	// the ETag only vouches for a file that is still here and still current
	if _, err := os.Stat(res.Path); err != nil || downloadedIsStale() {
		_ = os.Remove(etagPath())
	}
	if saved, _ := os.ReadFile(etagPath()); len(saved) > 0 {
		req.Header.Set("If-None-Match", strings.TrimSpace(string(saved)))
	}
	req.Header.Set("User-Agent", "delistd-update-brokers")

	resp, err := httpClient().Do(req)
	if err != nil {
		return res, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusNotModified:
		return res, nil
	case http.StatusOK:
	default:
		return res, fmt.Errorf("unexpected response: %s", resp.Status)
	}
	res.Changed = true
	if checkOnly {
		return res, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return res, fmt.Errorf("failed to read response: %w", err)
	}
	db, err := Validate(body, MinSaneBrokerCount)
	if err != nil {
		return res, fmt.Errorf("refusing to replace the local copy - %w", err)
	}
	if cur, err := loadPublished(); err == nil {
		res.EmailsChanged = emailsChanged(cur, db)
		if err := checkBulk(res.EmailsChanged, len(cur.Brokers), force); err != nil {
			return res, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(res.Path), 0o700); err != nil {
		return res, fmt.Errorf("failed to create %s: %w", filepath.Dir(res.Path), err)
	}
	if err := fsutil.WriteFileAtomic(res.Path, body, 0o644); err != nil {
		return res, fmt.Errorf("failed to write %s: %w", res.Path, err)
	}
	if err := fsutil.WriteFileAtomic(stampPath(), []byte(embeddedStamp()), 0o644); err != nil {
		// an old stamp would mark the fresh file stale; without one it is judged by its age
		_ = os.Remove(stampPath())
		return res, fmt.Errorf("saved the list but could not record its version stamp: %w", err)
	}
	if etag := resp.Header.Get("ETag"); etag != "" {
		_ = fsutil.WriteFileAtomic(etagPath(), []byte(etag), 0o644)
	}
	res.Count = len(db.Brokers)
	return res, nil
}
