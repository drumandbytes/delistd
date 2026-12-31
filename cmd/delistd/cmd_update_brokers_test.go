// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/dataset/datasettest"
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

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(yaml))
	}))
	defer srv.Close()

	// First run downloads.
	if err := runUpdateBrokers(srv.URL, false, true); err != nil { // force: shares no ids with the embedded list
		t.Fatalf("first run: %v", err)
	}
	target := filepath.Join(home, ".delistd", "brokers.yaml")
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("brokers.yaml not written: %v", err)
	}

	// the same file again is no update: --check would exit 1 for one
	if err := runUpdateBrokers(srv.URL, true, false); err != nil {
		t.Fatalf("second run: %v", err)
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
	var extra strings.Builder
	for i := range maxChangesShown + 2 {
		fmt.Fprintf(&extra, "    - {id: extra%02d, name: Extra, email: e%d@example.com, region: eu}\n", i, i)
	}
	srv := datasettest.New(t, datasettest.WithBrokers(extra.String()))
	out, err := runCLI(t, "", "update", "--url", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Signed release of", "brokers/extra00 added", "e0@example.com", "and 2 more")
}
