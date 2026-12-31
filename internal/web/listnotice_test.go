// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/dataset/datasettest"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestListNoticeAndChanges(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, datasettest.WithBrokers("    - {id: brand-new, name: \"<b>New</b>\", email: privacy@new.example, region: eu}\n"))

	s := smokeServer(t)
	s.brokerUpdateURL = srv.URL
	home := func() string { return do(t, s, http.MethodGet, "/", false).Body.String() }
	const question, news = "No, thanks", "Newer lists of brokers"

	s.refreshListNotice(context.Background())
	if srv.Hits != 0 {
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
	if srv.Hits != 1 || !strings.Contains(home(), news) {
		t.Errorf("no notice on the dashboard after %d requests", srv.Hits)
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
