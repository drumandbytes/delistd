// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package dpa

import (
	"strings"
	"testing"
)

func TestAll(t *testing.T) {
	all := All()
	if len(all) < 40 {
		t.Fatalf("expected 40+ authorities, got %d", len(all))
	}
	for _, a := range all {
		if a.Country == "" || a.Authority == "" || a.Website == "" || a.Code == "" || a.Region == "" {
			t.Errorf("incomplete entry: %+v", a)
		}
	}
}

func TestForCountry(t *testing.T) {
	cases := map[string]string{
		"Latvia":                   "LV",
		"latvia":                   "LV",
		"LV":                       "LV",
		"Germany":                  "DE",
		"UK":                       "GB",
		"United Kingdom":           "GB",
		"Czechia":                  "CZ",
		"The Netherlands":          "NL",
		"USA":                      "US",
		"United States":            "US",
		"United States of America": "US",
		"US-CA":                    "US-CA",
		"US-CO":                    "US-CO",
		"Canada":                   "CA",
		"Australia":                "AU",
		"Indonesia":                "ID",
		"Taiwan":                   "TW",
		"Hong Kong":                "HK",
	}
	for in, wantCode := range cases {
		got := ForCountry(in)
		if got == nil {
			t.Errorf("ForCountry(%q) = nil", in)
			continue
		}
		if got.Code != wantCode {
			t.Errorf("ForCountry(%q).Code = %q, want %q", in, got.Code, wantCode)
		}
	}
	if ForCountry("Narnia") != nil {
		t.Error("ForCountry(unknown) should be nil")
	}
	if ForCountry("") != nil {
		t.Error("ForCountry(empty) should be nil")
	}
}

func TestDescribe(t *testing.T) {
	lv := ForCountry("Latvia")
	if got := lv.Describe(); got != "Datu valsts inspekcija (Data State Inspectorate) (DVI) - https://www.dvi.gov.lv" {
		t.Errorf("Describe() = %q", got)
	}
}

func TestDescribeWithoutAcronym(t *testing.T) {
	a := Authority{Authority: "Data State Inspectorate", Website: "https://www.dvi.gov.lv"}
	if got := a.Describe(); got != "Data State Inspectorate - https://www.dvi.gov.lv" {
		t.Errorf("Describe = %q", got)
	}
	if ForCountry("  ") != nil || ForCountry("Atlantis") != nil {
		t.Error("ForCountry matched nonsense")
	}
	if a := ForCountry("UK"); a == nil || a.Code != "GB" {
		t.Errorf("UK alias = %+v", a)
	}
}

func TestInGDPRArea(t *testing.T) {
	area := "AT BE BG HR CY CZ DK EE FI FR DE GR HU IS IE IT LV LI LT LU MT NL NO PL PT RO SK SI ES SE GB"
	for _, c := range strings.Fields(area) {
		if !InGDPRArea(c) {
			t.Errorf("%s should be in the GDPR area", c)
		}
	}
	for _, c := range []string{"US", "CH", "BR", "TR", ""} {
		if InGDPRArea(c) {
			t.Errorf("%q should not be", c)
		}
	}
}
