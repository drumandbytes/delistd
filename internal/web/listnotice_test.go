// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestListNoticeAndChanges(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	pub, key, _ := ed25519.GenerateKey(nil)
	t.Cleanup(dataset.SetTrustedKeys(pub))
	next := dataset.Current().Files
	next.Brokers = append(bytes.Clone(next.Brokers), []byte("    - {id: brand-new, name: \"<b>New</b>\", email: privacy@new.example, region: eu}\n")...)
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

	s := smokeServer(t)
	s.brokerUpdateURL = srv.URL + "/"
	home := func() string { return do(t, s, http.MethodGet, "/", false).Body.String() }
	const question, news = "No, thanks", "Newer lists of brokers"

	s.refreshListNotice(context.Background())
	if hits != 0 {
		t.Fatal("connected although the notice is off")
	}
	if !strings.Contains(home(), question) {
		t.Fatal("the dashboard does not ask")
	}
	post(t, s, "/api/notices/ack", url.Values{"id": {listNoticeID}, "enable": {"0"}})
	if s.getConfig().Options.UpdateNotice || strings.Contains(home(), question) {
		t.Error("no was not taken for an answer")
	}
	post(t, s, "/api/notices/ack", url.Values{"id": {listNoticeID}, "enable": {"1"}})
	s.refreshListNotice(context.Background())
	if hits != 1 || !strings.Contains(home(), news) {
		t.Errorf("no notice on the dashboard after %d requests", hits)
	}

	for _, action := range []string{"check", "apply"} {
		page := post(t, s, "/settings/brokers/update", url.Values{"action": {action}}).Body.String()
		if !strings.Contains(page, "brokers/brand-new") || !strings.Contains(page, "privacy@new.example") || strings.Contains(page, "<b>New</b>") {
			t.Errorf("%s does not show the change, or shows it unescaped", action)
		}
	}
	if strings.Contains(home(), news) {
		t.Error("the notice is still there after updating")
	}
}
