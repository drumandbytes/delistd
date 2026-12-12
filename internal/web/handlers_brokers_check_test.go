// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/testenv"
)

// Same as `update-brokers --check` / `--force`.
func TestSettingsBrokersCheckAndForce(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	// Most addresses changed: past the 20% safety limit.
	list := strings.ReplaceAll(string(data.BrokersYAML), "email: privacy@", "email: privacy@z.")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(list))
	}))
	t.Cleanup(srv.Close)
	s := smokeServer(t)
	s.brokerUpdateURL = srv.URL

	post := func(form url.Values) string {
		req := httptest.NewRequest(http.MethodPost, "/settings/brokers/update", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		s.handleSettingsBrokersUpdate(rec, req)
		return rec.Body.String()
	}
	if body := post(url.Values{"action": {"check"}}); !strings.Contains(body, "newer broker list is available") {
		t.Errorf("check: %s", body)
	}
	if _, err := os.Stat(broker.UserBrokersPath()); err == nil {
		t.Error("check must not write the list")
	}
	body := post(url.Values{"action": {"apply"}})
	if !strings.Contains(body, "Apply anyway") || !strings.Contains(body, `name="force" value="1"`) {
		t.Errorf("a refused apply should offer Apply anyway: %s", body)
	}
	if _, err := os.Stat(broker.UserBrokersPath()); err == nil {
		t.Error("a refused apply must not write the list")
	}
	if body := post(url.Values{"force": {"1"}}); !strings.Contains(body, "Broker list updated") {
		t.Errorf("force: %s", body)
	}
}

func TestAccountsCountryPickerAndChecked(t *testing.T) {
	cfg := testConfig()
	cfg.Profiles[0].Country = "LV"
	s := newTestServer(t, cfg)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	body := accountsGet(s, "/accounts?country=DE").Body.String()
	if !strings.Contains(body, `<option value="DE" selected>`) || !strings.Contains(body, "Not your profile") || !strings.Contains(body, "country=DE") {
		t.Errorf("the DE view should be selected and keep the country in links:\n%.800s", body)
	}
	if strings.Contains(accountsGet(s, "/accounts?country=zz").Body.String(), "Not your profile") {
		t.Error("an unknown country falls back to the profile's")
	}
	if !strings.Contains(accountsGet(s, "/accounts?q=facebook").Body.String(), "Checked 20") {
		t.Error("each platform shows when and from where it was checked")
	}
}
