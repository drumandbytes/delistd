// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package datasettest serves signed list releases to tests.
package datasettest

import (
	"bytes"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/dataset"
)

// Server publishes one release at a time, signed with a key the app trusts
// until the test ends.
type Server struct {
	URL    string // the release folder
	Issued time.Time
	Hits   int
	Down   bool   // answer 502
	Other  []byte // served for any other file name
	Key    ed25519.PrivateKey

	manifest, bundle []byte
}

// New swaps the built-in lists for Small and serves them plus the broker
// entries (see WithBrokers). Set a scratch home first (testenv.SetHome).
func New(t testing.TB, entries string) *Server {
	t.Helper()
	t.Cleanup(dataset.SetBuiltIn(Small()))
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dataset.SetTrustedKeys(pub))
	s := &Server{Key: key, Issued: time.Now().UTC().Truncate(time.Second)}
	s.Publish(t, WithBrokers(entries))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Hits++
		switch name := path.Base(r.URL.Path); {
		case s.Down:
			w.WriteHeader(http.StatusBadGateway)
		case name == dataset.ManifestName:
			_, _ = w.Write(s.manifest)
		case name == dataset.BundleName:
			_, _ = w.Write(s.bundle)
		default:
			_, _ = w.Write(s.Other)
		}
	}))
	t.Cleanup(srv.Close)
	s.URL = srv.URL + "/latest/"
	return s
}

// Publish replaces the release, dated a minute after the one before.
func (s *Server) Publish(t testing.TB, files dataset.Files) {
	t.Helper()
	s.Issued = s.Issued.Add(time.Minute)
	var err error
	if s.manifest, s.bundle, err = dataset.Build(files, dataset.Manifest{IssuedAt: s.Issued}, s.Key); err != nil {
		t.Fatal(err)
	}
}

// Small returns the start of each shipped list: enough entries to pass the
// checks for a truncated one, few enough to parse quickly.
func Small() dataset.Files {
	return dataset.Files{
		Brokers: first(300, data.BrokersYAML), BrokersVerified: first(40, data.BrokersVerifiedYAML),
		Social: first(220, data.SocialYAML), Authorities: data.AuthoritiesYAML,
	}
}

var entry = regexp.MustCompile(`(?m)^ +- id:`)

func first(n int, list []byte) []byte {
	at := entry.FindAllIndex(list, n+1)
	return bytes.Clone(list[:at[n][0]])
}

// WithBrokers returns the lists in use plus entries, in brokers.yaml syntax
// ("    - {id: ...}\n" each).
func WithBrokers(entries string) dataset.Files {
	f := dataset.Current().Files
	f.Brokers = append(bytes.Clone(f.Brokers), entries...)
	return f
}
