// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package social

import (
	"strings"
	"testing"
)

func TestEmbeddedChecklistIsValid(t *testing.T) {
	all := All()
	if len(all) == 0 {
		t.Fatal("the embedded checklist is empty or invalid")
	}
	if err := Validate(all); err != nil {
		t.Fatal(err)
	}
}

func TestByID(t *testing.T) {
	for _, q := range []string{"facebook", "Facebook", " FACEBOOK "} {
		p, ok := ByID(q)
		if !ok || p.ID != "facebook" {
			t.Errorf("ByID(%q) = %v, %v", q, p.ID, ok)
		}
	}
	if _, ok := ByID("nope"); ok {
		t.Error("ByID found a platform that doesn't exist")
	}
}

func TestSteps(t *testing.T) {
	p := Platform{
		ID: "x", ExportURL: "https://e", DeactivateURL: "https://d",
		DeleteURL: "https://del", RequestURL: "https://r",
	}
	var kinds []string
	for _, s := range p.Steps() {
		kinds = append(kinds, s.Kind)
	}
	want := []string{"export", "deactivate", "delete", "request"}
	if len(kinds) != len(want) {
		t.Fatalf("steps = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("steps = %v, want %v", kinds, want)
		}
	}
	// One page for deactivating and deleting is a single step.
	one := Platform{ID: "y", DeactivateURL: "https://same", DeleteURL: "https://same"}
	if got := one.Steps(); len(got) != 1 || got[0].Kind != "delete" {
		t.Errorf("same-page steps = %+v", got)
	}
}

func TestValidateRejects(t *testing.T) {
	ok := Platform{ID: "a", Name: "A", Category: "social", DeleteURL: "https://a.example/del",
		Sources: []string{"https://a.example/help"}, Researched: "2026-11-23"}
	if err := Validate([]Platform{ok}); err != nil {
		t.Fatalf("valid platform rejected: %v", err)
	}
	cases := map[string]func(p *Platform){
		"bad id":           func(p *Platform) { p.ID = "A b" },
		"no name":          func(p *Platform) { p.Name = "" },
		"bad category":     func(p *Platform) { p.Category = "games" },
		"no way to delete": func(p *Platform) { p.DeleteURL = "" },
		"http link":        func(p *Platform) { p.DeleteURL = "http://a.example/del" },
		"no source":        func(p *Platform) { p.Sources = nil },
		"bad date":         func(p *Platform) { p.Researched = "yesterday" },
		"email not plain":  func(p *Platform) { p.Email = &Mailbox{Address: "A <a@a.example>", Verified: "2026-12-01"} },
		"email no date":    func(p *Platform) { p.Email = &Mailbox{Address: "a@a.example"} },
		"email needs ID": func(p *Platform) {
			p.Email = &Mailbox{Address: "a@a.example", Needs: []string{"id"}, Verified: "2026-12-01"}
		},
	}
	for name, mut := range cases {
		p := ok
		mut(&p)
		if err := Validate([]Platform{p}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	withMail := ok
	withMail.Email = &Mailbox{Address: "privacy@a.example", Needs: []string{"account_email"}, Verified: "2026-12-01"}
	if err := Validate([]Platform{withMail}); err != nil {
		t.Errorf("valid email rejected: %v", err)
	}
	if err := Validate([]Platform{ok, ok}); err == nil {
		t.Error("duplicate id accepted")
	}
}

func TestForCountry(t *testing.T) {
	p := Platform{
		ID: "x", Name: "X", Category: "shopping", RequestURL: "https://x.example/privacy",
		Sources: []string{"https://x.example"}, Researched: "2026-12-05",
		Regions: []Region{
			{Countries: []string{"LV", "EE"}, RequestURL: "https://x.example/baltics", Notes: "Baltic route"},
			{Countries: []string{"DE"}, DeleteURL: "https://x.example/de/delete"},
		},
	}
	if err := Validate([]Platform{p}); err != nil {
		t.Fatal(err)
	}
	if r, ok := p.For("ee"); !ok || r.RequestURL != "https://x.example/baltics" || r.Notes != "Baltic route" || r.Regions != nil {
		t.Errorf("EE = %+v, %v", r, ok)
	}
	if r, ok := p.For("DE"); !ok || r.DeleteURL == "" || r.RequestURL != "" {
		t.Errorf("DE should replace the default route, got %+v", r)
	}
	if r, ok := p.For("FR"); !ok || r.RequestURL != "https://x.example/privacy" {
		t.Errorf("FR should fall back to the default, got %+v", r)
	}
	if _, ok := p.For(""); !ok {
		t.Error("empty country should return the entry")
	}
	// No default route: only the listed countries.
	only := Platform{ID: "y", Name: "Y", Category: "other", Sources: p.Sources, Researched: p.Researched,
		Regions: []Region{{Countries: []string{"RS"}, RequestURL: "https://y.example/p"}}}
	if err := Validate([]Platform{only}); err != nil {
		t.Fatal(err)
	}
	if _, ok := only.For("RS"); !ok {
		t.Error("RS should match")
	}
	if _, ok := only.For("DE"); ok {
		t.Error("DE should not match an entry with no default route")
	}
	// A country limit on a plain entry.
	ltd := Platform{ID: "z", Countries: []string{"PL"}, RequestURL: "https://z.example"}
	if _, ok := ltd.For("DE"); ok {
		t.Error("limited entry applied outside its countries")
	}
	bad := p
	bad.Regions = append(bad.Regions, Region{Countries: []string{"DE"}, RequestURL: "https://x.example/dup"})
	if Validate([]Platform{bad}) == nil {
		t.Error("country in two regions accepted")
	}
	bad = p
	bad.Countries = []string{"lv"}
	if Validate([]Platform{bad}) == nil {
		t.Error("lower-case country code accepted")
	}
}

func TestSearchAndCategoryCounts(t *testing.T) {
	list := []Platform{
		{ID: "spotify", Name: "Spotify", Category: "streaming"},
		{ID: "telegram", Name: "Telegram", Category: "messaging"},
		{ID: "tele2", Name: "Tele2", Category: "tools"},
		{ID: "deezer", Name: "Deezer", Category: "streaming"},
	}
	if got := Search(list, "TELE"); len(got) != 2 || got[0].ID != "tele2" || got[1].ID != "telegram" {
		t.Errorf("Search(TELE) = %v", got)
	}
	if got := Search(list, "tele gram"); len(got) != 1 || got[0].ID != "telegram" {
		t.Errorf("Search(tele gram) = %v, want only telegram", got)
	}
	if got := Search(list, "  "); got != nil {
		t.Errorf("empty query matched %v", got)
	}
	got := CategoryCounts(list)
	if len(got) != 3 || got[0] != (CategoryCount{"streaming", 2}) || got[1].Category != "messaging" {
		t.Errorf("CategoryCounts = %v", got)
	}
}

func TestPopularFor(t *testing.T) {
	g := Platform{Popular: true}
	r := Platform{PopularIn: []string{"CN"}}
	if !g.PopularFor("") || !g.PopularFor("LV") {
		t.Error("popular should show everywhere")
	}
	if r.PopularFor("") || r.PopularFor("LV") || !r.PopularFor("cn") {
		t.Error("popular_in should show only in its countries, not when the country is unknown")
	}
}

func TestPopularValidation(t *testing.T) {
	base := Platform{ID: "x", Name: "X", Category: "social", DeleteURL: "https://x.test/d", Sources: []string{"https://x.test"}, Researched: "2026-12-06"}
	both := base
	both.Popular, both.PopularIn = true, []string{"CN"}
	if err := Validate([]Platform{both}); err == nil {
		t.Error("popular with popular_in should be rejected")
	}
	bad := base
	bad.PopularIn = []string{"cn"}
	if err := Validate([]Platform{bad}); err == nil {
		t.Error("lower-case popular_in code should be rejected")
	}
	ok := base
	ok.PopularIn = []string{"CN"}
	if err := Validate([]Platform{ok}); err != nil {
		t.Errorf("valid popular_in rejected: %v", err)
	}
}

// The default view only works while it is short; this fails before it drifts
// back toward the whole list.
func TestPopularListStaysShort(t *testing.T) {
	list := All()
	global := 0
	byCountry := map[string]int{}
	for _, p := range list {
		if p.Popular {
			global++
		}
		for _, c := range p.PopularIn {
			byCountry[c]++
		}
	}
	if global == 0 || global > 120 {
		t.Errorf("%d globally popular platforms; keep it between 1 and 120", global)
	}
	for c, n := range byCountry {
		if global+n > 160 {
			t.Errorf("the default view for %s would show %d platforms; keep it under 160", c, global+n)
		}
	}
}

func TestPartition(t *testing.T) {
	here, elsewhere := Partition("LV")
	if len(here)+len(elsewhere) != len(All()) {
		t.Fatalf("partition lost entries: %d + %d != %d", len(here), len(elsewhere), len(All()))
	}
	find := func(list []Platform, id string) (Platform, bool) {
		for _, p := range list {
			if p.ID == id {
				return p, true
			}
		}
		return Platform{}, false
	}
	if _, ok := find(here, "facebook"); !ok {
		t.Error("a global service belongs to everyone")
	}
	k, ok := find(elsewhere, "kleinanzeigen")
	if !ok || len(k.Countries) == 0 || len(k.Steps()) == 0 {
		t.Errorf("kleinanzeigen should be elsewhere for LV with its countries and a route: %+v", k)
	}
	if h, e := Partition(""); len(e) != 0 || len(h) != len(All()) {
		t.Error("no country: everything is here")
	}
}

func TestNewDraft(t *testing.T) {
	p := Platform{Name: "Kick", Email: &Mailbox{Address: "support@kick.com", Needs: []string{"username"}, Verified: "2026-11-23"}}
	d, err := NewDraft(p, Person{Name: "Jane Doe", Login: "jane99", Country: "lv"})
	if err != nil || d.To != "support@kick.com" || len(d.Missing) != 0 {
		t.Fatalf("draft = %+v, %v", d, err)
	}
	for _, want := range []string{"Kick account", "Username: jane99", "Article 17 of the GDPR", "Jane Doe"} {
		if !strings.Contains(d.Body, want) {
			t.Errorf("body missing %q:\n%s", want, d.Body)
		}
	}
	d, _ = NewDraft(p, Person{Country: "US"})
	if strings.Contains(d.Body, "GDPR") {
		t.Error("cites GDPR for a US profile")
	}
	if len(d.Missing) != 1 || d.Missing[0] != "username" || !strings.Contains(d.Body, "[username]") {
		t.Errorf("missing login not flagged: %+v\n%s", d.Missing, d.Body)
	}
	if _, err := NewDraft(Platform{Name: "X"}, Person{}); err == nil {
		t.Error("draft without an email route")
	}
}
