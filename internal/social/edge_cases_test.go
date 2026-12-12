// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package social

import (
	"strings"
	"testing"
)

func covPlatform() Platform {
	return Platform{ID: "a", Name: "A", Category: "social", DeleteURL: "https://a.example/del",
		Sources: []string{"https://a.example/help"}, Researched: "2026-11-23"}
}

func TestValidateRejectsMore(t *testing.T) {
	region := func(r Region) func(p *Platform) {
		return func(p *Platform) { p.Regions = []Region{r} }
	}
	cases := map[string]func(p *Platform){
		"lower-case country":      func(p *Platform) { p.Countries = []string{"de"} },
		"three-letter popular_in": func(p *Platform) { p.PopularIn = []string{"DEU"} },
		"popular and popular_in":  func(p *Platform) { p.Popular, p.PopularIn = true, []string{"DE"} },
		"region without country":  region(Region{DeleteURL: "https://a.example/r"}),
		"region bad country":      region(Region{Countries: []string{"x1"}, DeleteURL: "https://a.example/r"}),
		"region http link":        region(Region{Countries: []string{"DE"}, DeleteURL: "http://a.example/r"}),
		"region bad source":       region(Region{Countries: []string{"DE"}, DeleteURL: "https://a.example/r", Sources: []string{"ftp://a"}}),
		"region bad date":         region(Region{Countries: []string{"DE"}, DeleteURL: "https://a.example/r", Researched: "soon"}),
		"region bad mailbox":      region(Region{Countries: []string{"DE"}, DeleteURL: "https://a.example/r", Email: &Mailbox{Address: "nope"}}),
		"source not https":        func(p *Platform) { p.Sources = []string{"http://a.example/help"} },
		"export link not https":   func(p *Platform) { p.ExportURL = "javascript:alert(1)" },
	}
	for name, mut := range cases {
		p := covPlatform()
		mut(&p)
		if err := Validate([]Platform{p}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	both := covPlatform()
	both.Regions = []Region{
		{Countries: []string{"DE", "FR"}, DeleteURL: "https://a.example/eu"},
		{Countries: []string{"FR"}, DeleteURL: "https://a.example/fr"},
	}
	if err := Validate([]Platform{both}); err == nil || !strings.Contains(err.Error(), "two regions") {
		t.Errorf("country in two regions: err = %v", err)
	}
	// a region may lean on the platform's own route
	ok := covPlatform()
	ok.Regions = []Region{{Countries: []string{"DE"}}}
	if err := Validate([]Platform{ok}); err != nil {
		t.Errorf("region inheriting the route rejected: %v", err)
	}
}

func TestParse(t *testing.T) {
	list, err := Parse([]byte("platforms:\n- id: a\n  name: A\n  category: social\n  delete_url: https://a.example/del\n  sources: [https://a.example/h]\n  researched: 2026-11-23\n"))
	if err != nil || len(list) != 1 || list[0].ID != "a" {
		t.Fatalf("Parse = %+v, %v", list, err)
	}
	if _, err := Parse([]byte("platforms: [unclosed")); err == nil {
		t.Error("malformed YAML accepted")
	}
	if _, err := Parse([]byte("platforms:\n- id: Bad Id\n")); err == nil {
		t.Error("invalid entry accepted")
	}
}

func TestNewDraftNeedsAndFallbacks(t *testing.T) {
	p := Platform{Name: "Svc", Email: &Mailbox{Address: "dpo@svc.example", Needs: []string{"account_email", "phone", "name"}, Verified: "2026-11-23"}}
	d, err := NewDraft(p, Person{Login: "me@x.example", Country: "GB"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Email address of the account: me@x.example", "Phone number: [phone number]", "Name: [name]", "Article 17"} {
		if !strings.Contains(d.Body, want) {
			t.Errorf("body missing %q:\n%s", want, d.Body)
		}
	}
	if len(d.Missing) != 2 || d.Missing[0] != "phone" || d.Missing[1] != "name" {
		t.Errorf("Missing = %v, want [phone name]", d.Missing)
	}

	// no declared needs but a login is known: ask for the account email
	p.Email.Needs = nil
	d, _ = NewDraft(p, Person{Login: "me@x.example"})
	if !strings.Contains(d.Body, "me@x.example") || len(d.Missing) != 0 {
		t.Errorf("default need not applied: %+v\n%s", d.Missing, d.Body)
	}
	// nothing to ask for: no detail lines and no signature name
	d, _ = NewDraft(p, Person{})
	if strings.Contains(d.Body, ": ") || !strings.HasSuffix(d.Body, "Thank you\n") {
		t.Errorf("bare draft:\n%s", d.Body)
	}
}

func TestForResolvesRegionAndHidesOthers(t *testing.T) {
	p := covPlatform()
	p.Regions = []Region{{Countries: []string{"DE"}, DeleteURL: "https://a.example/de"}}
	got, ok := p.For("de")
	if !ok || got.DeleteURL != "https://a.example/de" || got.Regions != nil {
		t.Errorf("DE = %+v %v", got, ok)
	}
	if got, ok := p.For("US"); !ok || got.DeleteURL != "https://a.example/del" {
		t.Errorf("US fallback = %+v %v", got, ok)
	}
	limited := covPlatform()
	limited.Countries = []string{"LV"}
	if _, ok := limited.For("DE"); ok {
		t.Error("country-limited entry shown elsewhere")
	}
	if _, ok := limited.For("lv"); !ok {
		t.Error("country-limited entry hidden at home")
	}
}
