package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestGuidesHelpers(t *testing.T) {
	if got := countryName("XX"); got != "XX" {
		t.Errorf("countryName fallback = %q", got)
	}
	if got := countryName("CH"); got != "Switzerland" {
		t.Errorf("countryName(CH) = %q", got)
	}
	if got := joinNames(nil); got != "" {
		t.Errorf("joinNames(nil) = %q", got)
	}
	if got := joinNames([]string{"A"}); got != "A" {
		t.Errorf("joinNames(A) = %q", got)
	}
	if got := joinNames([]string{"A", "B", "C"}); got != "A, B or C" {
		t.Errorf("joinNames = %q", got)
	}
	if got := routeText(broker.Broker{}); got != "No public channel on file" {
		t.Errorf("routeText = %q", got)
	}
}

func TestLetterScopeMixedCountries(t *testing.T) {
	gdpr, ccpa, scope, local, law := letterScope(broker.Broker{Name: "Mix", Countries: []string{"US", "GB", "XX"}})
	if !gdpr || !ccpa {
		t.Errorf("US+GB should offer both letters: gdpr=%v ccpa=%v", gdpr, ccpa)
	}
	mustContain(t, scope, "Mix only processes", "XX")
	mustContain(t, local, "residents of XX", "In XX, cite your national data-protection law")
	if law != "XX: national data-protection law" {
		t.Errorf("law = %q", law)
	}
}

func TestRelatedGuidesSkipsNoindexed(t *testing.T) {
	mk := func(id string) broker.Broker { return broker.Broker{ID: id, Name: id, Category: "people-search"} }
	curated := []broker.Broker{mk("a"), mk("regis24"), mk("b")}
	got := relatedGuides(curated[0], curated, 5)
	if len(got) != 1 || got[0].ID != "b" {
		t.Errorf("related = %+v, want only b", got)
	}
}

func TestRunGuidesErrors(t *testing.T) {
	useBrokers(t, "brokers: []\n")
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runGuides(filepath.Join(file, "data")); err == nil {
		t.Error("data dir under a regular file should fail")
	}
	brokerFile = filepath.Join(t.TempDir(), "missing.yaml")
	if err := runGuides(t.TempDir()); err == nil || !strings.Contains(err.Error(), "failed to load brokers") {
		t.Errorf("err = %v", err)
	}
}
