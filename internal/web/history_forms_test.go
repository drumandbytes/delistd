// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestHistoryPageExportAndComplaintForms(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "DE"
	body := do(t, s, http.MethodGet, "/brokers/history", false).Body.String()
	for _, want := range []string{
		`<form action="/export" method="get"`,
		`name="since"`,
		`name="format" value="json"`,
		`<form action="/export/complaints.zip" method="get"`,
		`name="lang"`,
		`name="broker" value="acme" checked`, // sent 2 months ago: past the deadline
		"Acme Data",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("history page lacks %q", want)
		}
	}
	if strings.Contains(body, "no GDPR or UK GDPR authority") {
		t.Error("DE profile shown as unsupported")
	}
}

func TestHistoryPageComplaintUnsupportedCountry(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "US"
	rec := do(t, s, http.MethodGet, "/brokers/history", false)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "no GDPR or UK GDPR authority") {
		t.Fatalf("got %d, want the page with the unsupported note", rec.Code)
	}
}

func TestHistoryPageWithoutStoreHasNoComplaintForm(t *testing.T) {
	rec := do(t, nilStoreServer(t), http.MethodGet, "/brokers/history", false)
	if strings.Contains(rec.Body.String(), "/export/complaints.zip") {
		t.Error("complaint form shown without a history store")
	}
}

func TestExportSinceFromForm(t *testing.T) {
	s := parityServer(t)
	// An untouched date input submits since= (empty); that must mean "everything".
	if rec := do(t, s, http.MethodGet, "/export?since=&format=json", false); rec.Code != http.StatusOK {
		t.Fatalf("empty since: got %d", rec.Code)
	}
	rec := do(t, s, http.MethodGet, "/export?since=2999-01-01&format=json", false)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"acme"`) {
		t.Fatalf("future since should drop old requests: %d %s", rec.Code, rec.Body.String())
	}
}

func TestComplaintZipPicksBrokerAndLanguage(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "DE"
	if rec := do(t, s, http.MethodGet, "/export/complaints.zip?broker=acme&lang=en", false); rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := do(t, s, http.MethodGet, "/export/complaints.zip?broker=nobody&lang=en", false); rec.Code == http.StatusOK {
		t.Fatal("unknown broker should not produce a zip")
	}
}
