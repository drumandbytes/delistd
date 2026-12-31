// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestCheckListUpdate(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	pub, key, _ := ed25519.GenerateKey(nil)
	t.Cleanup(dataset.SetTrustedKeys(pub))
	next := dataset.Current().Files
	next.Brokers = append(bytes.Clone(next.Brokers), []byte("    - {id: brand-new, name: Brand New, email: privacy@new.example, region: eu}\n")...)
	manifest, bundle, err := dataset.Build(next, dataset.Manifest{IssuedAt: time.Now().UTC().Truncate(time.Second)}, key)
	if err != nil {
		t.Fatal(err)
	}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if path.Base(r.URL.Path) == dataset.ManifestName {
			_, _ = w.Write(manifest)
			return
		}
		_, _ = w.Write(bundle)
	}))
	defer srv.Close()

	s := testService(t)
	s.opts.ListsURL = srv.URL + "/"
	out, err := s.checkListUpdate(context.Background(), emptyInput{})
	if err != nil || out["available"] != true || out["total_changes"] != 1 {
		t.Fatalf("check = %v, %v", out, err)
	}
	if dataset.Current().Release != nil {
		t.Error("the tool installed the release")
	}
	s.demo, hits = &demoState{}, 0
	if out, err := s.checkListUpdate(context.Background(), emptyInput{}); err != nil || out["available"] != false || hits != 0 {
		t.Errorf("demo connected: %v, %v, %d requests", out, err, hits)
	}
}
