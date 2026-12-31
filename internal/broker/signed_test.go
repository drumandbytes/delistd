// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/dataset/datasettest"
	"github.com/drumandbytes/delistd/internal/social"
	"github.com/drumandbytes/delistd/internal/testenv"
)

const brandNew = "    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n"

// The other tests use shortened lists; a release is made of the real ones.
func TestShippedListsPassTheReleaseChecks(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	if err := CheckLists(dataset.Current().Files); err != nil {
		t.Error(err)
	}
}

func TestSignedUpdate(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, "")
	srv.Other = []byte(saneList(MinSaneBrokerCount, "")) // the unsigned file
	base := srv.URL
	update := func(url string, check, force bool) (UpdateResult, error) {
		return Update(context.Background(), url, check, force)
	}
	shipped := dataset.Current().Files
	builtIn := CurrentCount()

	next := datasettest.WithBrokers(brandNew)
	next.Social = append(bytes.Clone(shipped.Social), []byte("  - {id: brand-new, name: Brand New, category: other, delete_url: \"https://new.example/delete\", sources: [\"https://new.example\"], researched: \"2027-01-01\"}\n")...)
	srv.Publish(t, next)

	if res, err := update(base, true, false); err != nil || !res.Changed || CurrentCount() != builtIn {
		t.Fatalf("check = %+v, %v", res, err)
	}
	res, err := update(base, false, false)
	if err != nil || res.Count != builtIn+1 || res.EmailsChanged != 1 || !res.Issued.Equal(srv.Issued) || len(res.Changes) != 2 {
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
		if err := CheckLists(f); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", name, err, c.want)
		}
	}
	f := next
	f.Social = nil
	srv.Publish(t, f)
	if _, err := update(base, false, true); err == nil || !strings.Contains(err.Error(), "account checklist") {
		t.Errorf("a broken list with --force: %v", err)
	}
	f = next
	f.Brokers = bytes.ReplaceAll(shipped.Brokers, []byte("@"), []byte("@x."))
	srv.Publish(t, f)
	if _, err := update(base, false, false); !errors.Is(err, ErrBulkChange) {
		t.Errorf("bulk change: %v", err)
	}
	if CurrentCount() != builtIn+1 {
		t.Error("a refused release changed the list")
	}

	// nothing overrides a bad signature
	_, other, _ := ed25519.GenerateKey(nil)
	srv.Key = other
	srv.Publish(t, next)
	if _, err := update(base, false, true); !errors.Is(err, dataset.ErrSignature) {
		t.Errorf("wrong key with --force: %v", err)
	}
	if _, err := update("http://example.com/", false, false); err == nil || !strings.Contains(err.Error(), "must use https") {
		t.Errorf("plain http: %v", err)
	}
}

func TestListNotice(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, brandNew)
	now := srv.Issued
	check := func(at time.Time) error { return CheckForNotice(context.Background(), srv.URL, at) }
	newer := func() bool { _, ok := NewerLists(); return ok }

	if newer() || srv.Hits != 0 {
		t.Fatal("notice before any check")
	}
	if err := check(now); err != nil || !newer() || srv.Hits != 1 {
		t.Fatalf("first check: %v, newer=%v, hits=%d", err, newer(), srv.Hits)
	}
	if err := check(now.Add(23 * time.Hour)); err != nil || srv.Hits != 1 {
		t.Errorf("asked twice in a day: %v, hits=%d", err, srv.Hits)
	}
	srv.Down = true
	if err := check(now.Add(25 * time.Hour)); err == nil || !newer() {
		t.Errorf("a failed check must report the error and keep the notice: %v, %v", err, newer())
	}
	if err := check(now.Add(26 * time.Hour)); err != nil || srv.Hits != 2 {
		t.Errorf("a failed check was retried within a day: %v, hits=%d", err, srv.Hits)
	}
	srv.Down = false
	res, err := Update(context.Background(), srv.URL, true, false)
	if err != nil || len(dataset.Routes(res.Changes)) != 1 || !newer() {
		t.Errorf("a check must list the changes and install nothing: %+v, %v", res, err)
	}
	if _, err := Update(context.Background(), srv.URL, false, false); err != nil || newer() {
		t.Errorf("the notice survived the update: %v", err)
	}
}

// An unwritable folder must not turn "once a day" into a request every minute.
func TestListNoticeRecordsBeforeConnecting(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, brandNew)
	if err := os.MkdirAll(listCheckPath(), 0o700); err != nil { // a folder where the file belongs
		t.Fatal(err)
	}
	if err := CheckForNotice(context.Background(), srv.URL, srv.Issued); err == nil || srv.Hits != 0 {
		t.Errorf("err = %v after %d requests", err, srv.Hits)
	}
}

// A release older than the app must not bring back what the app dropped.
func TestReleaseOlderThanTheBuild(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, brandNew)
	t.Cleanup(func() { commitDate = "" })
	commitDate = srv.Issued.Add(time.Second).Format(time.RFC3339)
	if res, err := Update(context.Background(), srv.URL, false, false); err != nil || res.Changed {
		t.Errorf("older than the build: %+v, %v", res, err)
	}
	commitDate = srv.Issued.Add(-time.Second).Format(time.RFC3339)
	if res, err := Update(context.Background(), srv.URL, true, false); err != nil || !res.Changed {
		t.Errorf("newer than the build: %+v, %v", res, err)
	}
	// the linker ignores a wrong -X name without a word
	for _, f := range []string{"../../.goreleaser.yaml", "../../Dockerfile"} {
		raw, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(raw), "-X github.com/drumandbytes/delistd/internal/broker.commitDate=") {
			t.Errorf("%s does not set commitDate (%v)", f, err)
		}
	}
}
