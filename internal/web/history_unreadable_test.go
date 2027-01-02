// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestUnreadableHistoryStopsEverything(t *testing.T) {
	s := nilStoreServer(t)
	s.HistoryUnreadable = true
	for method, path := range map[string]string{http.MethodGet: "/brokers", http.MethodPost: "/send"} {
		rec := do(t, s, method, path, false)
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "could not read your history") {
			t.Errorf("%s %s: %d", method, path, rec.Code)
		}
	}
}
