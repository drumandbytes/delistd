// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/social"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestSignedUpdate(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dataset.SetTrustedKeys(pub))

	release := map[string][]byte{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b := release[path.Base(r.URL.Path)]; b != nil {
			_, _ = w.Write(b)
			return
		}
		_, _ = w.Write([]byte(saneList(MinSaneBrokerCount, ""))) // the unsigned file
	}))
	defer srv.Close()
	base := srv.URL + "/latest/"
	issued := time.Now().UTC().Truncate(time.Second)
	publish := func(f dataset.Files) {
		t.Helper()
		issued = issued.Add(time.Minute)
		m, b, err := dataset.Build(f, dataset.Manifest{IssuedAt: issued}, key)
		if err != nil {
			t.Fatal(err)
		}
		release[dataset.ManifestName], release[dataset.BundleName] = m, b
	}
	update := func(url string, check, force bool) (UpdateResult, error) {
		return Update(context.Background(), url, check, force)
	}
	shipped := dataset.Current().Files
	builtIn := CurrentCount()

	next := shipped
	next.Brokers = append(bytes.Clone(shipped.Brokers), []byte("    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n")...)
	next.Social = append(bytes.Clone(shipped.Social), []byte("  - {id: brand-new, name: Brand New, category: other, delete_url: \"https://new.example/delete\", sources: [\"https://new.example\"], researched: \"2027-01-01\"}\n")...)
	publish(next)

	if res, err := update(base, true, false); err != nil || !res.Changed || CurrentCount() != builtIn {
		t.Fatalf("check = %+v, %v", res, err)
	}
	res, err := update(base, false, false)
	if err != nil || res.Count != builtIn+1 || res.EmailsChanged != 1 || !res.Issued.Equal(issued) || len(res.Changes) != 2 {
		t.Fatalf("update = %+v, %v", res, err)
	}
	if _, ok := social.ByID("brand-new"); !ok {
		t.Error("the account checklist was not updated")
	}
	if res, err := update(base, false, false); err != nil || res.Changed {
		t.Errorf("second run = %+v, %v", res, err)
	}

	// a download left by 3.x goes away even when there is nothing new
	for p, s := range map[string]string{UserBrokersPath(): saneList(MinSaneBrokerCount, ""), stampPath(): "older build"} {
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if res, err := update(base, false, false); err != nil || res.Changed {
		t.Errorf("with a 3.x leftover = %+v, %v", res, err)
	}
	if _, err := os.Stat(UserBrokersPath()); !os.IsNotExist(err) {
		t.Error("the 3.x download is still there")
	}

	// a user's own source hides the release until the next plain update
	if _, err := update(srv.URL+"/brokers.yaml", false, true); err != nil || CurrentCount() != MinSaneBrokerCount {
		t.Fatalf("unsigned source: %v, %d entries", err, CurrentCount())
	}
	if res, err := update(base, true, false); err != nil || !res.Changed {
		t.Errorf("check on an unsigned source = %+v, %v", res, err)
	}
	if res, err := update(base, false, false); err != nil || !res.Changed || CurrentCount() != builtIn+1 {
		t.Errorf("back to signed = %+v, %v", res, err)
	}
	if _, err := os.Stat(UserBrokersPath()); !os.IsNotExist(err) {
		t.Error("the unsigned list is still there")
	}

	// signed is not enough: every list still has to be sane, and a bulk change needs force
	for name, c := range map[string]struct {
		break_ func(*dataset.Files)
		want   string
	}{
		"brokers":     {func(f *dataset.Files) { f.Brokers = []byte("brokers: []") }, "truncated"},
		"verified":    {func(f *dataset.Files) { f.BrokersVerified = nil }, "verified list"},
		"social":      {func(f *dataset.Files) { f.Social = nil }, "account checklist"},
		"authorities": {func(f *dataset.Files) { f.Authorities = []byte("authorities: []") }, "authorities"},
		"bad website": {func(f *dataset.Files) {
			f.Authorities = bytes.Replace(shipped.Authorities, []byte("website: https://"), []byte("website: http://"), 1)
		}, "https"},
	} {
		f := next
		c.break_(&f)
		publish(f)
		if _, err := update(base, false, true); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", name, err, c.want)
		}
	}
	f := next
	f.Brokers = bytes.ReplaceAll(shipped.Brokers, []byte("@"), []byte("@x."))
	publish(f)
	if _, err := update(base, false, false); !errors.Is(err, ErrBulkChange) {
		t.Errorf("bulk change: %v", err)
	}
	if CurrentCount() != builtIn+1 {
		t.Error("a refused release changed the list")
	}

	// nothing overrides a bad signature
	_, other, _ := ed25519.GenerateKey(nil)
	release[dataset.ManifestName], release[dataset.BundleName], _ = dataset.Build(next, dataset.Manifest{IssuedAt: issued.Add(time.Hour)}, other)
	if _, err := update(base, false, true); !errors.Is(err, dataset.ErrSignature) {
		t.Errorf("wrong key with --force: %v", err)
	}
	if _, err := update("http://example.com/", false, false); err == nil || !strings.Contains(err.Error(), "must use https") {
		t.Errorf("plain http: %v", err)
	}
}

func TestListNotice(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	pub, key, _ := ed25519.GenerateKey(nil)
	t.Cleanup(dataset.SetTrustedKeys(pub))

	next := dataset.Current().Files
	next.Brokers = append(bytes.Clone(next.Brokers), []byte("    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n")...)
	now := time.Now().UTC().Truncate(time.Second)
	manifest, bundle, err := dataset.Build(next, dataset.Manifest{IssuedAt: now}, key)
	if err != nil {
		t.Fatal(err)
	}
	hits, down := 0, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch {
		case down:
			w.WriteHeader(http.StatusBadGateway)
		case path.Base(r.URL.Path) == dataset.ManifestName:
			_, _ = w.Write(manifest)
		default:
			_, _ = w.Write(bundle)
		}
	}))
	defer srv.Close()
	check := func(at time.Time) error { return CheckForNotice(context.Background(), srv.URL+"/", at) }
	newer := func() bool { _, ok := NewerLists(); return ok }

	if newer() || hits != 0 {
		t.Fatal("notice before any check")
	}
	if err := check(now); err != nil || !newer() || hits != 1 {
		t.Fatalf("first check: %v, newer=%v, hits=%d", err, newer(), hits)
	}
	if err := check(now.Add(23 * time.Hour)); err != nil || hits != 1 {
		t.Errorf("asked twice in a day: %v, hits=%d", err, hits)
	}
	down = true
	if err := check(now.Add(25 * time.Hour)); err == nil || !newer() {
		t.Errorf("a failed check must report the error and keep the notice: %v, %v", err, newer())
	}
	if err := check(now.Add(26 * time.Hour)); err != nil || hits != 2 {
		t.Errorf("a failed check was retried within a day: %v, hits=%d", err, hits)
	}
	down = false
	res, err := Update(context.Background(), srv.URL+"/", true, false)
	if err != nil || len(dataset.Routes(res.Changes)) != 1 || !newer() {
		t.Errorf("a check must list the changes and install nothing: %+v, %v", res, err)
	}
	if _, err := Update(context.Background(), srv.URL+"/", false, false); err != nil || newer() {
		t.Errorf("the notice survived the update: %v", err)
	}
}
