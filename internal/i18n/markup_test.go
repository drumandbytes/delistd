// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import "testing"

func TestRebuildRejectsBadTranslations(t *testing.T) {
	b := &block{
		starts: map[string]string{"a": `<a href="/x">`},
		ends:   map[string]string{"a": "</a>"},
	}
	cases := []struct {
		name, tr string
		ok       bool
		want     string
	}{
		{"valid, reordered", "Go <a>here</a> & there", true, `Go <a href="/x">here</a> &amp; there`},
		{"unknown end tag", "Go </b>here</a>", false, ""},
		{"unknown start tag", "Go <b>here</b> <a>x</a>", false, ""},
		{"dropped tag", "Go here", false, ""},
		{"repeated tag", "<a>x</a> <a>y</a>", false, ""},
	}
	for _, c := range cases {
		got, ok := b.rebuild(c.tr, false)
		if ok != c.ok || got != c.want {
			t.Errorf("%s: rebuild(%q) = %q, %v; want %q, %v", c.name, c.tr, got, ok, c.want, c.ok)
		}
	}
}

// A translation that breaks the tag table must leave the English source as is.
func TestTranslateKeepsSourceWhenTranslationInventsATag(t *testing.T) {
	withCatalog(t, map[string]string{"Click <a>here</a> now": "Jetzt <b>hier</b> klicken"})
	doc := `<p data-t>Click <a href="/x">here</a> now</p>`
	if got := string(Translate("zz", []byte(doc))); got != doc {
		t.Errorf("got %s, want the source unchanged", got)
	}
}

// Truncated markup must not hang or panic the walker, and text before the cut survives.
func TestTranslateHandlesUnterminatedElements(t *testing.T) {
	withCatalog(t, map[string]string{"Hello": "Hallo"})
	for _, doc := range []string{
		`<p>Hello</p><p data-t>Open <b>block`,
		`<p data-t>Run <code>nested <code>deep</code> still open`,
		`<p data-t>x <span translate="no">a <span>b`,
	} {
		out := string(Translate("zz", []byte(doc)))
		if out == "" {
			t.Errorf("%q: empty output", doc)
		}
	}
	if got := string(Translate("zz", []byte(`<p>Hello</p><p data-t>Open <b>block`))); got[:12] != "<p>Hallo</p>" {
		t.Errorf("text before the truncation not translated: %q", got)
	}
	if got := string(Translate("zz", []byte(`<p data-t>Run <code>a <code>b</code> c</code> done</p>`))); got != `<p data-t>Run <code>a <code>b</code> c</code> done</p>` {
		t.Errorf("nested opaque element altered: %q", got)
	}
}

func TestSupportedAndUnknownLanguage(t *testing.T) {
	if !Supported("en") || Supported("xx-nope") {
		t.Errorf("Supported en=%v xx-nope=%v", Supported("en"), Supported("xx-nope"))
	}
	doc := `<p>Hello</p>`
	if got := string(Translate("xx-nope", []byte(doc))); got != doc {
		t.Errorf("unknown language changed the page: %q", got)
	}
}
