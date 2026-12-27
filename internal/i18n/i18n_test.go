// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func readJSON(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := catalogFS.ReadFile("catalogs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// Every language has a translation for every source string, with the same
// placeholders and no leftover English-only markup.
func TestCatalogsComplete(t *testing.T) {
	var keys []string
	readJSON(t, "keys.json", &keys)
	if len(keys) < 400 {
		t.Fatalf("only %d keys", len(keys))
	}
	for lang := range Names {
		if lang == "en" {
			continue
		}
		var cat map[string]string
		readJSON(t, lang+".json", &cat)
		for _, k := range keys {
			v := cat[k]
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s: missing %q", lang, k)
				continue
			}
			if strings.Count(v, "{}") != strings.Count(k, "{}") {
				t.Errorf("%s: placeholders differ in %q -> %q", lang, k, v)
			}
			if strings.ContainsAny(v, "<>") && !strings.ContainsAny(k, "<>") {
				t.Errorf("%s: markup in %q -> %q", lang, k, v)
			}
			// a sentence with inline elements keeps each of them, once
			kt, vt := blockTag.FindAllString(k, -1), blockTag.FindAllString(v, -1)
			slices.Sort(kt)
			slices.Sort(vt)
			if !slices.Equal(kt, vt) {
				t.Errorf("%s: tags differ in %q -> %q", lang, k, v)
			}
		}
	}
}

func TestTranslate(t *testing.T) {
	doc := `<html><title>Settings - Delistd</title><body><h1>Request History</h1>
<p>Showing 1–4 of 4</p><input type="submit" value="Save Changes"><a title="Settings" href="/x">Settings</a>
<script>var s = "Request History";</script><code>Request History</code><span translate="no">Request History</span>
<p>Created Dec 4, 2026 6:14 PM</p><p>Germany</p><p>Acme Corp</p></body></html>`
	out := string(Translate("de", []byte(doc)))
	for _, want := range []string{"<script>var s = \"Request History\";</script>", "<code>Request History</code>", `<span translate="no">Request History</span>`, "Acme Corp", "4. Dezember 2026 18:14", "Deutschland"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<h1>Request History</h1>") || strings.Contains(out, ">Settings</a>") || strings.Contains(out, "Showing 1") {
		t.Errorf("not translated:\n%s", out)
	}
	if string(Translate("en", []byte(doc))) != doc || string(Translate("xx", []byte(doc))) != doc {
		t.Error("English and unknown languages must pass through unchanged")
	}
}

func TestTranslateLoneDate(t *testing.T) {
	for lang, want := range map[string]string{"de": "21. Dezember 2026 18:14", "ar": "21 ديسمبر 2026 18:14"} {
		if got := string(Translate(lang, []byte("<p>Dec 21, 2026 6:14 PM</p>"))); !strings.Contains(got, want) {
			t.Errorf("%s: %s, want %s", lang, got, want)
		}
	}
}

func TestNormalize(t *testing.T) {
	key, vals := normalize("fr", "on 1 November 2026, 09:00 UTC to privacy@b00.example (sent)")
	if key != "on {}, {}:{} UTC to {} (sent)" || vals[0] != "1 novembre 2026" || vals[3] != "privacy@b00.example" {
		t.Errorf("%q %v", key, vals)
	}
}

func TestTranslateBlock(t *testing.T) {
	Names["zz"] = "test"
	defer delete(Names, "zz")
	cache["zz"] = &catalog{exact: map[string]string{
		"Open <a>Settings</a> and wait {} days (<b>carefully</b>).": "Wait {} days (<b>carefully</b>) after <a>Settings</a>, ok & done.",
	}}
	defer delete(cache, "zz")
	doc := `<p data-t class="x">Open <a href="/s" class="u">Settings</a> and wait 5 days (<strong>carefully</strong>).</p>`
	got := string(Translate("zz", []byte(doc)))
	want := `<p data-t class="x">Wait 5 days (<strong>carefully</strong>) after <a href="/s" class="u">Settings</a>, ok &amp; done.</p>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if k := Strings([]byte(doc)); len(k) != 1 || k[0] != "Open <a>Settings</a> and wait {} days (<b>carefully</b>)." {
		t.Errorf("keys = %q", k)
	}
	// a translation that drops a tag leaves the English sentence alone
	cache["zz"].exact["Open <a>Settings</a> and wait {} days (<b>carefully</b>)."] = "Wait {} days."
	if got := string(Translate("zz", []byte(doc))); got != doc {
		t.Errorf("broken translation was applied: %s", got)
	}
}

func TestJapanesePPCWarningCallsItAMemo(t *testing.T) {
	raw, err := catalogFS.ReadFile("catalogs/ja.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for k, v := range m {
		if strings.Contains(k, "The Japanese file is a set of notes to read out") && (!strings.Contains(v, "メモ") || strings.Contains(v, "苦情申立書")) {
			t.Errorf("ja PPC warning must call the file a memo: %q", v)
		}
	}
}
