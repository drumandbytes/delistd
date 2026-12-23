// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

type guidesFile struct {
	Guides []guideEntry `json:"guides"`
}

func readGuides(t *testing.T, dataDir string) map[string]guideEntry {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dataDir, "guides.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f guidesFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	m := map[string]guideEntry{}
	for _, g := range f.Guides {
		m[g.ID] = g
	}
	return m
}

func useBrokers(t *testing.T, yaml string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "brokers.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func(b string) func() { return func() { brokerFile = b } }(brokerFile))
	brokerFile = path
}

func TestRunGuidesData(t *testing.T) {
	useBrokers(t, `brokers:
  - id: acme
    name: Acme People Finder
    email: privacy@acme.example
    opt_out_url: https://acme.example/opt-out
    region: us
    category: people-search
    notes: Replied 2026-08-01, removed within a week.
  - id: globex-ads
    name: Globex Ads
    email: dpo@globex.example
    region: eu
    category: marketing
  - id: nocontact
    name: No Contact Bureau
    region: us
    category: background-check
    verification: asks for an ID copy
  - id: thin-bureau
    name: Thin Bureau
    email: info@thin.example
    region: eu
    category: financial-b2b
    countries: [LV]
  - id: other-bureau
    name: Other Bureau
    email: info@other.example
    region: eu
    category: financial-b2b
    countries: [EE]
`)
	out := t.TempDir()
	if err := runGuides(out); err != nil {
		t.Fatalf("runGuides: %v", err)
	}

	// people-search and a researched background-check get guides; marketing does not.
	guides := readGuides(t, out)
	if _, ok := guides["acme"]; !ok {
		t.Error("acme has no guide")
	}
	if _, ok := guides["nocontact"]; !ok {
		t.Error("nocontact has no guide")
	}
	if _, ok := guides["globex-ads"]; ok {
		t.Error("marketing broker should not get a guide")
	}
	if _, ok := guides["thin-bureau"]; ok {
		t.Error("an unresearched bureau shares the credit-bureaus page")
	}
	var shared struct{ Merged []mergedEntry }
	raw0, err := os.ReadFile(filepath.Join(out, "guides.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw0, &shared); err != nil {
		t.Fatal(err)
	}
	if m := shared.Merged; len(m) != 2 || m[0].Where != "Estonia" || m[1].Page != "credit-bureaus" || m[1].Where != "Latvia" || !slices.Equal(m[1].Langs, []string{"lv"}) {
		t.Errorf("merged = %+v", m)
	}

	acme := guides["acme"]
	if acme.LastChecked != "2026-08-01" || acme.Window != "us" || acme.RouteKind != "both" || acme.Law != "" {
		t.Errorf("acme entry: %+v", acme)
	}
	for name, want := range map[string]string{"GDPR": "Article 17", "CCPA": "1798.105", "placeholder": "[your first name]"} {
		if !strings.Contains(acme.GDPR+acme.CCPA, want) {
			t.Errorf("letters miss the %s text %q", name, want)
		}
	}

	// The directory lists every broker, with the curated flag set.
	raw, err := os.ReadFile(filepath.Join(out, "brokers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var dir struct {
		Brokers []struct {
			ID      string `json:"id"`
			Curated bool   `json:"curated"`
		} `json:"brokers"`
	}
	if err := json.Unmarshal(raw, &dir); err != nil {
		t.Fatal(err)
	}
	// Notes are the maintainers' reply log and must not reach the site.
	for _, f := range []string{"guides.json", "brokers.json"} {
		b, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "removed within a week") {
			t.Errorf("%s publishes a broker's notes", f)
		}
	}
	if len(dir.Brokers) != 5 {
		t.Fatalf("directory has %d entries, want 5", len(dir.Brokers))
	}
	byID := map[string]bool{}
	for _, e := range dir.Brokers {
		byID[e.ID] = e.Curated
	}
	if !byID["acme"] || byID["globex-ads"] {
		t.Errorf("curated flags wrong: %+v", byID)
	}
}

func TestRelatedGuides(t *testing.T) {
	mk := func(id, cat string) broker.Broker {
		return broker.Broker{ID: id, Name: strings.ToUpper(id), Category: cat}
	}
	curated := []broker.Broker{mk("a", "people-search"), mk("b", "people-search"), mk("c", "background-check"), mk("d", "people-search"), mk("e", "people-search")}

	// Next ones in name order within the category, wrapping, never itself or another category.
	got := relatedGuides(curated[3], curated, 5)
	if len(got) != 3 || got[0].ID != "e" || got[1].ID != "a" || got[2].ID != "b" {
		t.Errorf("related for d = %+v, want e, a, b", got)
	}
	if got := relatedGuides(curated[2], curated, 5); len(got) != 0 {
		t.Errorf("a category of one should have no related guides, got %+v", got)
	}
	if got := relatedGuides(curated[0], curated, 2); len(got) != 2 {
		t.Errorf("limit not applied: %+v", got)
	}
}

func TestGuidesResearchedFields(t *testing.T) {
	useBrokers(t, `brokers:
  - id: adco
    name: Ad Co
    email: privacy@adco.example
    region: us
    category: marketing
    guide: true
    parent: Ad Holdings Inc.
    hq: Austin, USA
    holds: email addresses and device IDs
    verification: none stated
    response_time: 45 days
    sources: ["https://adco.example/privacy", "not a url"]
    researched: "2026-10-25"
  - id: plain
    name: Plain Co
    region: us
    category: marketing
`)
	out := t.TempDir()
	if err := runGuides(out); err != nil {
		t.Fatalf("runGuides: %v", err)
	}
	guides := readGuides(t, out)
	if _, ok := guides["plain"]; ok {
		t.Error("a long-tail broker without guide: true must not get a guide")
	}
	g, ok := guides["adco"]
	if !ok {
		t.Fatal("guide: true broker has no guide")
	}
	if g.Parent != "Ad Holdings Inc." || g.HQ != "Austin, USA" || g.Holds != "email addresses and device IDs" ||
		g.Verification != "none stated" || g.ResponseTime != "45 days" || g.Researched != "2026-10-25" {
		t.Errorf("researched fields not carried: %+v", g)
	}
	// An invalid source URL is dropped when the list is loaded.
	if len(g.Sources) != 1 || g.Sources[0] != "https://adco.example/privacy" {
		t.Errorf("sources = %v", g.Sources)
	}
}

func TestGuidesLetterScope(t *testing.T) {
	useBrokers(t, `brokers:
  - id: ch-only
    name: CH Bureau
    email: info@ch.example
    region: eu
    category: financial-b2b
    guide: true
    countries: [CH]
  - id: de-only
    name: DE Bureau
    email: info@de.example
    region: eu
    category: financial-b2b
    guide: true
    countries: [DE]
  - id: anywhere
    name: Anywhere Co
    email: info@any.example
    region: global
    category: people-search
`)
	out := t.TempDir()
	if err := runGuides(out); err != nil {
		t.Fatalf("runGuides: %v", err)
	}
	g := readGuides(t, out)
	ch := g["ch-only"]
	if ch.GDPR != "" || ch.CCPA != "" {
		t.Error("a Swiss-only broker must not offer GDPR or CCPA letters")
	}
	if !strings.Contains(ch.Scope, "living in Switzerland") || !strings.Contains(ch.LocalLaw, "revFADP") || !strings.Contains(ch.Law, "Switzerland") {
		t.Errorf("Swiss scope not stated: scope=%q local=%q law=%q", ch.Scope, ch.LocalLaw, ch.Law)
	}
	if ch.Window != "other" {
		t.Errorf("a Swiss-only page must not cite GDPR or the CCPA deadline: window %q", ch.Window)
	}
	de := g["de-only"]
	if de.GDPR == "" || de.CCPA != "" || de.LocalLaw != "" || !strings.Contains(de.Scope, "Germany") {
		t.Errorf("German-only broker: gdpr=%v ccpa=%v local=%q scope=%q", de.GDPR != "", de.CCPA != "", de.LocalLaw, de.Scope)
	}
	if a := g["anywhere"]; a.GDPR == "" || a.CCPA == "" || a.Scope != "" {
		t.Errorf("unscoped broker should keep both letters and no scope: %+v", a)
	}
}

func TestGuidesAIProviderLetterEnglishOnly(t *testing.T) {
	useBrokers(t, `brokers:
  - id: some-ai
    name: Some AI
    email: privacy@some-ai.example
    region: global
    category: ai-provider
`)
	out := t.TempDir()
	if err := runGuides(out); err != nil {
		t.Fatalf("runGuides: %v", err)
	}
	g, ok := readGuides(t, out)["some-ai"]
	if !ok {
		t.Fatal("ai-provider is a curated category and must get a guide")
	}
	if !strings.Contains(g.GDPR, "Article 21") || !strings.Contains(g.GDPR, "AI") || g.CCPA != "" || len(g.Langs) != 0 {
		t.Errorf("want the English AI letter only: gdpr=%q ccpa=%q langs=%v", g.GDPR, g.CCPA, g.Langs)
	}
}

func TestDeviceIDBrokersHaveNoGuidePage(t *testing.T) {
	if hasGuide(broker.Broker{Category: broker.DeviceIDCategory, Guide: true}) {
		t.Fatal("device-id-only brokers share one guide section")
	}
}
