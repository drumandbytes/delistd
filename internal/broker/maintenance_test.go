// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/testenv"
)

func saneList(n int, extra string) string {
	var b strings.Builder
	b.WriteString("brokers:\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "  - {id: b%d, name: B%d, email: b%d@example.com, region: eu}\n", i, i, i)
	}
	b.WriteString(extra)
	return b.String()
}

func TestUpdate(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	body, etag, status := saneList(MinSaneBrokerCount, ""), `"v1"`, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	embedded := CurrentCount()
	if embedded < MinSaneBrokerCount {
		t.Fatalf("embedded list has %d entries", embedded)
	}

	// checkOnly reports an update without writing it.
	res, err := Update(context.Background(), srv.URL, true, false)
	if err != nil || !res.Changed || res.Count != 0 {
		t.Fatalf("checkOnly = %+v, %v", res, err)
	}
	if _, err := os.Stat(UserBrokersPath()); !os.IsNotExist(err) {
		t.Fatal("checkOnly wrote the list")
	}

	// the test list shares no ids with the embedded one: replacing it needs force
	res, err = Update(context.Background(), srv.URL, false, true)
	if err != nil || !res.Changed || res.Count != MinSaneBrokerCount || res.Before != embedded {
		t.Fatalf("update = %+v, %v", res, err)
	}
	if CurrentCount() != MinSaneBrokerCount {
		t.Errorf("CurrentCount after update = %d", CurrentCount())
	}
	if saved, _ := os.ReadFile(etagPath()); string(saved) != etag {
		t.Errorf("etag file = %q", saved)
	}

	// Same ETag: 304, nothing changes.
	if res, err := Update(context.Background(), srv.URL, false, false); err != nil || res.Changed {
		t.Errorf("unchanged = %+v, %v", res, err)
	}

	// A truncated download never replaces the working copy.
	body, etag = saneList(5, ""), `"v2"`
	if _, err := Update(context.Background(), srv.URL, false, false); err == nil || !strings.Contains(err.Error(), "refusing to replace") {
		t.Errorf("truncated list: %v", err)
	}
	if CurrentCount() != MinSaneBrokerCount {
		t.Error("a refused download changed the list")
	}

	status = http.StatusInternalServerError
	if _, err := Update(context.Background(), srv.URL, false, false); err == nil || !strings.Contains(err.Error(), "unexpected response") {
		t.Errorf("server error: %v", err)
	}
	if _, err := Update(context.Background(), "http://127.0.0.1:1/brokers.yaml", false, false); err == nil {
		t.Error("unreachable server: no error")
	}
	if _, err := Update(context.Background(), "://bad", false, false); err == nil || !strings.Contains(err.Error(), "bad URL") {
		t.Errorf("bad URL: %v", err)
	}
	// the list decides recipients and allowlists: plain http only for loopback
	for _, u := range []string{"http://example.com/brokers.yaml", "ftp://example.com/brokers.yaml"} {
		if _, err := Update(context.Background(), u, false, false); err == nil || !strings.Contains(err.Error(), "must use https") {
			t.Errorf("%s: %v", u, err)
		}
	}
}

// ~/.delistd exists as a file: the list can't be written there.
func TestUpdateUnwritableHome(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	if err := os.WriteFile(filepath.Join(home, ".delistd"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(saneList(MinSaneBrokerCount, "")))
	}))
	defer srv.Close()
	if _, err := Update(context.Background(), srv.URL, false, true); err == nil {
		t.Error("expected an error when ~/.delistd is a file")
	}
}

func TestDatabaseEdits(t *testing.T) {
	db := &BrokerDatabase{Brokers: []Broker{
		{ID: "acme", Name: " Acme Data ", Email: "Privacy@Acme.example"},
		{ID: "globex", Name: "Globex", Email: "dpo@globex.example"},
		{ID: "initech", Name: "Initech", Email: "privacy@initech.example"},
	}}

	if err := db.Add(Broker{ID: "acme"}); err == nil {
		t.Error("Add accepted a duplicate id")
	}
	if err := db.Add(Broker{ID: "umbrella", Name: "Umbrella"}); err != nil || len(db.Brokers) != 4 {
		t.Errorf("Add = %v, %d brokers", err, len(db.Brokers))
	}
	if b := db.FindByName("acme data"); b == nil || b.ID != "acme" {
		t.Errorf("FindByName = %+v", b)
	}
	if db.FindByName("nobody") != nil {
		t.Error("FindByName matched a missing name")
	}
}

func TestSaveWithBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "brokers.yaml")
	db := &BrokerDatabase{Brokers: []Broker{{ID: "acme", Name: "Acme", Email: "a@acme.example", Region: "eu"}}}

	if err := db.SaveWithBackup(path); err != nil { // nothing to back up yet
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Error("backup made of a file that didn't exist")
	}
	first, _ := os.ReadFile(path)

	db.Brokers = append(db.Brokers, Broker{ID: "globex", Name: "Globex", Email: "g@globex.example", Region: "eu"})
	if err := db.SaveWithBackup(path); err != nil {
		t.Fatal(err)
	}
	if bak, _ := os.ReadFile(path + ".bak"); string(bak) != string(first) {
		t.Error("backup doesn't hold the previous version")
	}
	if reloaded, err := LoadFromFile(path); err != nil || len(reloaded.Brokers) != 2 {
		t.Errorf("reload = %v, %v", reloaded, err)
	}

	// The backup can't be written where a directory sits.
	if err := os.Mkdir(filepath.Join(dir, "x.yaml.bak"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.yaml"), first, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveWithBackup(filepath.Join(dir, "x.yaml")); err == nil {
		t.Error("expected a backup error")
	}
	if err := db.Save(filepath.Join(dir, "missing", "b.yaml")); err == nil {
		t.Error("Save into a missing directory succeeded")
	}
	if err := db.SaveWithBackup(dir); err == nil {
		t.Error("SaveWithBackup over a directory succeeded")
	}
}

func TestParseDropsNonHTTPURLs(t *testing.T) {
	db, err := Parse([]byte(`brokers:
  - {id: a, name: A, email: a@a.example, region: eu, website: "javascript:alert(1)", opt_out_url: "ftp://a.example/x"}
  - {id: b, name: B, email: b@b.example, region: eu, website: "https://b.example", opt_out_url: "http://b.example/optout"}
  - {id: c, name: C, email: c@c.example, region: eu, website: "http://%zz"}
`))
	if err != nil {
		t.Fatal(err)
	}
	if a := db.FindByID("a"); a.Website != "" || a.OptOutURL != "" {
		t.Errorf("unsafe URLs kept: %+v", a)
	}
	if b := db.FindByID("b"); b.Website == "" || b.OptOutURL == "" {
		t.Errorf("http(s) URLs dropped: %+v", b)
	}
	if c := db.FindByID("c"); c.Website != "" {
		t.Errorf("unparseable URL kept: %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := LoadFromFile(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Error("LoadFromFile of a missing file succeeded")
	}

	home := t.TempDir()
	testenv.SetHome(t, home)
	if err := os.MkdirAll(filepath.Join(home, ".delistd"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(LocalPath(), []byte("brokers: [not: valid: yaml"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(""); err == nil || !strings.Contains(err.Error(), "your own broker entries") {
		t.Errorf("Load with a broken local file: %v", err)
	}
	if err := SaveLocal(Broker{ID: "x"}); err == nil {
		t.Error("SaveLocal over a broken local file succeeded")
	}
}

// With no usable home directory the user paths are empty and the embedded
// list still loads.
func TestNoHomeDirectory(t *testing.T) {
	testenv.SetHome(t, "")
	if UserBrokersPath() != "" || LocalPath() != "" {
		t.Skip("this platform resolves a home directory without $HOME")
	}
	db, err := Load("")
	if err != nil || len(db.Brokers) < MinSaneBrokerCount {
		t.Errorf("Load without a home = %d brokers, %v", len(db.Brokers), err)
	}
	if local, err := LoadLocal(); err != nil || len(local.Brokers) != 0 {
		t.Errorf("LoadLocal without a home = %+v, %v", local, err)
	}
}

func TestCurrentCountBrokenUserList(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	if err := os.MkdirAll(filepath.Join(home, ".delistd"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(UserBrokersPath(), []byte("brokers: [oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := CurrentCount(); got != 0 {
		t.Errorf("CurrentCount over a corrupt list = %d, want 0", got)
	}
}

func TestUpdateRefusesMassEmailChange(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	body := saneList(MinSaneBrokerCount, "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer srv.Close()
	if _, err := Update(context.Background(), srv.URL, false, true); err != nil {
		t.Fatal(err)
	}
	// 30% of the entries now point at another address
	hijacked := strings.Builder{}
	hijacked.WriteString("brokers:\n")
	for i := 0; i < MinSaneBrokerCount; i++ {
		email := fmt.Sprintf("b%d@example.com", i)
		if i%10 < 3 {
			email = fmt.Sprintf("b%d@evil.example", i)
		}
		fmt.Fprintf(&hijacked, "  - {id: b%d, name: B%d, email: %s, region: eu}\n", i, i, email)
	}
	body = hijacked.String()
	res, err := Update(context.Background(), srv.URL, false, false)
	if err == nil || !strings.Contains(err.Error(), "changed their email") || res.EmailsChanged != 60 {
		t.Fatalf("mass change: %+v, %v", res, err)
	}
	if db, _ := loadPublished(); db.Brokers[0].Email != "b0@example.com" {
		t.Error("a refused update replaced the list")
	}
	if res, err := Update(context.Background(), srv.URL, false, true); err != nil || res.EmailsChanged != 60 {
		t.Fatalf("forced: %+v, %v", res, err)
	}
	if db, _ := loadPublished(); db.Brokers[0].Email != "b0@evil.example" {
		t.Error("force did not apply the list")
	}
}

func TestUpdateRestoresDeletedFileAndIgnoresStaleDownload(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write([]byte(saneList(MinSaneBrokerCount, "")))
	}))
	defer srv.Close()
	if _, err := Update(context.Background(), srv.URL, false, true); err != nil {
		t.Fatal(err)
	}
	if CurrentCount() != MinSaneBrokerCount {
		t.Fatal("download not in use")
	}

	// deleted file: the stored ETag must not turn the refetch into a 304
	if err := os.Remove(UserBrokersPath()); err != nil {
		t.Fatal(err)
	}
	if res, err := Update(context.Background(), srv.URL, false, true); err != nil || !res.Changed {
		t.Fatalf("after deleting the file: %+v, %v", res, err)
	}
	if CurrentCount() != MinSaneBrokerCount {
		t.Fatal("file not restored")
	}

	// a binary upgrade changes the embedded list: the old download no longer wins
	if err := os.WriteFile(stampPath(), []byte("from-an-older-binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	if CurrentCount() == MinSaneBrokerCount {
		t.Error("stale download still overrides the embedded list")
	}
	// ...and the next update fetches again despite the ETag
	if res, err := Update(context.Background(), srv.URL, false, true); err != nil || !res.Changed {
		t.Fatalf("after upgrade: %+v, %v", res, err)
	}
	if CurrentCount() != MinSaneBrokerCount {
		t.Error("update after upgrade not applied")
	}
}

func TestEmailsChangedCountsLinksDomainsAndIDs(t *testing.T) {
	base := func() *BrokerDatabase {
		return &BrokerDatabase{Brokers: []Broker{
			{ID: "a", Name: "A", Email: "a@x.example", Website: "https://a.example", OptOutURL: "https://a.example/out"},
			{ID: "b", Name: "B", Email: "b@x.example", Website: "https://b.example"},
		}}
	}
	if n := emailsChanged(base(), base()); n != 0 {
		t.Errorf("identical lists = %d", n)
	}
	site := base()
	site.Brokers[0].Website = "https://evil.example"
	if n := emailsChanged(base(), site); n != 1 {
		t.Errorf("website change = %d, want 1", n)
	}
	opt := base()
	opt.Brokers[0].OptOutURL = "https://evil.example/out"
	if n := emailsChanged(base(), opt); n != 1 {
		t.Errorf("opt_out_url change = %d, want 1", n)
	}
	renamed := base()
	renamed.Brokers[1].ID = "b2"
	if n := emailsChanged(base(), renamed); n != 2 {
		t.Errorf("renamed id = %d, want 2 (one removed, one added)", n)
	}
}

func TestStaleDownloadHintAndLegacyFile(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	if err := os.MkdirAll(filepath.Dir(UserBrokersPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(UserBrokersPath(), []byte(saneList(MinSaneBrokerCount, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	// no stamp, file newer than the embedded list: kept
	if downloadedIsStale() {
		t.Error("a fresh unstamped file was treated as stale")
	}
	// no stamp, file older than the embedded list: stale
	old := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC) // midday: the hint prints the local date
	if err := os.Chtimes(UserBrokersPath(), old, old); err != nil {
		t.Fatal(err)
	}
	if !downloadedIsStale() {
		t.Error("an old unstamped file was kept")
	}

	// the hint goes to stderr when the download loses
	r, w, _ := os.Pipe()
	saved := os.Stderr
	os.Stderr, staleHint = w, sync.Once{}
	n := CurrentCount()
	os.Stderr = saved
	_ = w.Close()
	out, _ := io.ReadAll(r)
	if n == MinSaneBrokerCount || !strings.Contains(string(out), "ignoring the downloaded broker list from 2000-01-01") || !strings.Contains(string(out), "delistd update`") {
		t.Errorf("count %d, stderr %q", n, out)
	}
}

func TestUpdateStampWriteFailureIsAnError(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(saneList(MinSaneBrokerCount, "")))
	}))
	defer srv.Close()
	// a directory where the stamp file goes cannot be replaced by a file
	if err := os.MkdirAll(stampPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(context.Background(), srv.URL, false, true); err == nil || !strings.Contains(err.Error(), "stamp") {
		t.Errorf("err = %v, want a stamp error", err)
	}
}
