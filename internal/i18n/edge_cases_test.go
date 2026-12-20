// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func withCatalog(t *testing.T, exact map[string]string) {
	t.Helper()
	Names["zz"] = "test"
	cache["zz"] = &catalog{exact: exact}
	t.Cleanup(func() { delete(Names, "zz"); delete(cache, "zz") })
}

func TestTranslateBlockKeepsOpaqueElementsVerbatim(t *testing.T) {
	withCatalog(t, map[string]string{
		"Run <a/> now, then <b>wait</b>.": "Dann <b>warten</b>: <a/> ausfuehren.",
	})
	doc := `<p data-t>Run <code>delistd <kbd>send</kbd> --all</code> now, then <em>wait</em>.</p>`
	if k := Strings([]byte(doc)); len(k) != 1 || k[0] != "Run <a/> now, then <b>wait</b>." {
		t.Fatalf("keys = %q", k)
	}
	want := `<p data-t>Dann <em>warten</em>: <code>delistd <kbd>send</kbd> --all</code> ausfuehren.</p>`
	if got := string(Translate("zz", []byte(doc))); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestTranslateBlockNoTranslateSpanAndNestedSameTag(t *testing.T) {
	withCatalog(t, map[string]string{
		"Mail <a/> today": "Heute <a/> mailen",
	})
	doc := `<p data-t>Mail <span translate="no">Acme <span>Corp</span></span> today</p>`
	want := `<p data-t>Heute <span translate="no">Acme <span>Corp</span></span> mailen</p>`
	if got := string(Translate("zz", []byte(doc))); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestStringsCollectsTextAttributesAndButtons(t *testing.T) {
	doc := `<div><a title="Open settings" href="/x">Go</a><input type="submit" value="Save Changes"><input type="text" value="Not a label">` +
		`<img alt="Logo mark" src="/l.png"><p>Plain text</p><script>var x = "Skip me";</script><span translate="no">Skip too</span></div>`
	got := strings.Join(Strings([]byte(doc)), "|")
	for _, want := range []string{"Open settings", "Save Changes", "Logo mark", "Plain text", "Go"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, not := range []string{"Not a label", "Skip me", "Skip too"} {
		if strings.Contains(got, not) {
			t.Errorf("%q should not be collected: %q", not, got)
		}
	}
}

func TestTranslateButtonValueOnly(t *testing.T) {
	withCatalog(t, map[string]string{"Save Changes": "Speichern"})
	doc := `<input type="submit" value="Save Changes"><input type="text" value="Save Changes"><p title="Save Changes">Hi</p>`
	out := string(Translate("zz", []byte(doc)))
	if !strings.Contains(out, `type="submit" value="Speichern"`) {
		t.Errorf("button value not translated: %s", out)
	}
	if !strings.Contains(out, `type="text" value="Save Changes"`) {
		t.Errorf("text input value translated: %s", out)
	}
}

func TestLoadCatalogCachesAndToleratesMissing(t *testing.T) {
	c := load("de")
	if len(c.exact) == 0 || len(c.patterns) == 0 {
		t.Fatalf("de catalog empty: %d exact, %d patterns", len(c.exact), len(c.patterns))
	}
	if load("de") != c {
		t.Error("catalog not cached")
	}
	if got := load("nonexistent"); len(got.exact) != 0 || len(got.patterns) != 0 {
		t.Errorf("missing catalog should be empty: %+v", got)
	}
}

func TestNormalizeDates(t *testing.T) {
	for in, want := range map[string]string{
		"Dec 4, 2026 12:05 AM": "4. Dezember 2026 00:05",
		"Dec 4, 2026 12:30 PM": "4. Dezember 2026 12:30",
		"Dec 4, 2026 1:00 PM":  "4. Dezember 2026 13:00",
		"Dec 4, 2026":          "4. Dezember 2026",
		"4 December 2026":      "4. Dezember 2026",
	} {
		key, vals := normalize("de", in)
		if key != "{}" || len(vals) != 1 || vals[0] != want {
			t.Errorf("normalize(%q) = %q %v, want {} [%s]", in, key, vals, want)
		}
	}
	// a language without date data leaves the date text alone
	if out, vals := findDates("xx", "Dec 4, 2026"); out != "Dec 4, 2026" || vals != nil {
		t.Errorf("unsupported language rewrote the date: %q %v", out, vals)
	}
}

func TestRTLIsolatesTemplateTokensAndLTRIsUntouched(t *testing.T) {
	tr := map[string]string{
		"Fields: {{.FullName}} and {Name} in [Subject].": "الحقول: {{.FullName}} و {Name} في [Subject].",
	}
	doc := `<p>Fields: {{.FullName}} and {Name} in [Subject].</p>`
	old, had := cache["ar"]
	cache["ar"] = &catalog{exact: tr}
	t.Cleanup(func() {
		if had {
			cache["ar"] = old
		} else {
			delete(cache, "ar")
		}
	})
	want := `<p>الحقول: <bdi dir="ltr">{{.FullName}}</bdi> و <bdi dir="ltr">{Name}</bdi> في <bdi dir="ltr">[Subject]</bdi>.</p>`
	if got := string(Translate("ar", []byte(doc))); got != want {
		t.Errorf("rtl:\ngot  %s\nwant %s", got, want)
	}
	withCatalog(t, map[string]string{
		"Fields: {{.FullName}} and {Name} in [Subject].": "Felder: {{.FullName}} und {Name} in [Subject].",
	})
	if got := string(Translate("zz", []byte(doc))); strings.Contains(got, "bdi") {
		t.Errorf("ltr language got isolation markup: %s", got)
	}
}

// The History page keys are shared by every country; for Japan the output
// is a phone memo, so ja must not call it a 申立書 (petition document).
func TestJapaneseHistoryKeysAreNeutral(t *testing.T) {
	b, err := os.ReadFile("catalogs/ja.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{
		"Complaint letters",
		"Download complaint letters",
		"Each letter is a GDPR Article {} complaint to {}. Without a language chosen below, it is written in {}.",
		"A complaint written in the authority's language is followed by the same complaint in English.",
		"Add the English text to translated complaint letters",
		"Brokers past their response deadline are ticked. Tick any other broker you have sent a request to if you want a letter for it too.",
		"{} does not take a complaint without your postal address, and your profile has none. Add it to the profile and generate the complaints again, or write it into the letters by hand before sending.",
	} {
		v, ok := m[k]
		if !ok || strings.Contains(v, "申立書") {
			t.Errorf("%q = %q", k, v)
		}
	}
	for k, v := range m {
		if strings.HasSuffix(k, "can get a letter.") && strings.Contains(v, "申立書") {
			t.Errorf("%q = %q", k, v)
		}
	}
}
