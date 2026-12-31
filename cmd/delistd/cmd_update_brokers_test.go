// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"crypto/ed25519"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestRunUpdateBrokers(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)

	// need >= broker.MinSaneBrokerCount entries to pass the guard
	yaml := "brokers:\n"
	for i := 0; i < broker.MinSaneBrokerCount+5; i++ {
		yaml += "  - {id: b" + itoa(i) + ", name: B" + itoa(i) + ", email: b@x.y, region: us}\n"
	}

	var served int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v1"`)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		served++
		_, _ = w.Write([]byte(yaml))
	}))
	defer srv.Close()

	// First run downloads.
	if err := runUpdateBrokers(srv.URL, false, true); err != nil { // force: shares no ids with the embedded list
		t.Fatalf("first run: %v", err)
	}
	if served != 1 {
		t.Fatalf("expected one download, got %d", served)
	}
	target := filepath.Join(home, ".delistd", "brokers.yaml")
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("brokers.yaml not written: %v", err)
	}
	if etag, _ := os.ReadFile(filepath.Join(home, ".delistd", "brokers.etag")); string(etag) != `"v1"` {
		t.Errorf("etag = %q", etag)
	}

	// Second run: conditional request -> 304, no re-download.
	if err := runUpdateBrokers(srv.URL, false, false); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if served != 1 {
		t.Errorf("304 path re-downloaded: served=%d", served)
	}
}

func TestRunUpdateBrokersRejectsTinyList(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("brokers:\n  - {id: only, name: Only, email: a@b.c, region: us}\n"))
	}))
	defer srv.Close()

	if err := runUpdateBrokers(srv.URL, false, false); err == nil {
		t.Fatal("expected refusal for a too-small list")
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

func TestUpdatePrintsChangedRoutes(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dataset.SetTrustedKeys(pub))
	f := dataset.Current().Files
	var extra strings.Builder
	for i := range maxChangesShown + 2 {
		fmt.Fprintf(&extra, "    - {id: extra%02d, name: Extra, email: e%d@example.com, region: eu}\n", i, i)
	}
	f.Brokers = append(bytes.Clone(f.Brokers), extra.String()...)
	manifest, bundle, err := dataset.Build(f, dataset.Manifest{IssuedAt: time.Now()}, key)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, dataset.ManifestName) {
			_, _ = w.Write(manifest)
			return
		}
		_, _ = w.Write(bundle)
	}))
	defer srv.Close()
	out, err := runCLI(t, "", "update", "--url", srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Signed release of", "brokers/extra00 added", "e0@example.com", "and 2 more")
}
