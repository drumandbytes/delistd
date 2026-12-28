// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/i18n"
)

var (
	jsTCall     = regexp.MustCompile(`\bt\('((?:[^'\\]|\\.)*)'`)
	jsDataKey   = regexp.MustCompile(`data-k="([^"]*)"`)
	jsHook      = regexp.MustCompile(`\[data-([a-z][a-z0-9-]*)`)
	jsGenAttr   = regexp.MustCompile(`(?i)<[a-z][^>]*\son[a-z]+\s*=|setAttribute\(\s*['"]on|javascript:`)
	jsSourceGlb = "static/js/*.js"
)

func jsSources(t *testing.T) map[string]string {
	t.Helper()
	files, _ := filepath.Glob(jsSourceGlb)
	out := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, ".min.js") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	return out
}

// Messages built in JS with t() and a '{}' that is replaced by a link lose the
// link when a translation drops the placeholder. Every t('literal') in
// static/js must be a #js-strings key, a catalog key, and keep its {} count in
// every language.
func TestJSStringsKeepPlaceholdersInEveryCatalog(t *testing.T) {
	layout, err := os.ReadFile("templates/layout.html")
	if err != nil {
		t.Fatal(err)
	}
	jsKeys := map[string]bool{}
	for _, m := range jsDataKey.FindAllStringSubmatch(string(layout), -1) {
		jsKeys[html.UnescapeString(m[1])] = true
	}
	// catalogs are keyed on the normalized text (digits become {})
	catalogKey := func(k string) string {
		if got := i18n.Strings([]byte("<p>" + html.EscapeString(k) + "</p>")); len(got) == 1 {
			return got[0]
		}
		return k
	}
	if len(jsKeys) < 20 {
		t.Fatalf("only %d #js-strings keys found", len(jsKeys))
	}
	for name, src := range jsSources(t) {
		for _, m := range jsTCall.FindAllStringSubmatch(src, -1) {
			key := strings.NewReplacer(`\'`, `'`, `\u0001`, "\u0001").Replace(m[1])
			if !jsKeys[key] {
				t.Errorf("%s: t(%q) is not in #js-strings (layout.html), so it is never translated", name, key)
			}
		}
	}

	var keys []string
	readCatalog(t, "keys.json", &keys)
	inKeys := map[string]bool{}
	for _, k := range keys {
		inKeys[k] = true
	}
	files, _ := filepath.Glob("../i18n/catalogs/*.json")
	for _, f := range files {
		base := filepath.Base(f)
		if base == "keys.json" || base == "en.json" {
			continue
		}
		var cat map[string]string
		readCatalog(t, base, &cat)
		for jk := range jsKeys {
			k := catalogKey(jk)
			if !inKeys[k] {
				t.Errorf("js string %q missing from keys.json", k)
				continue
			}
			if strings.Count(cat[k], "{}") != strings.Count(k, "{}") {
				t.Errorf("%s: %q -> %q changes the {} count; a link or value would vanish", base, k, cat[k])
			}
		}
	}
}

func readCatalog(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../i18n/catalogs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// JS that builds markup must obey the same no-inline-script rule as templates.
func TestJSBuildsNoInlineHandlers(t *testing.T) {
	for name, src := range jsSources(t) {
		if m := jsGenAttr.FindString(src); m != "" {
			t.Errorf("%s: generated inline handler or javascript: URL %q", name, m)
		}
	}
}

// Every [data-x] hook the scripts bind to must be written by a template or a
// Go-built fragment, or the feature silently does nothing.
func TestJSDataHooksExistInMarkup(t *testing.T) {
	var markup strings.Builder
	_ = filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.HasSuffix(p, ".html") || (strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go"))) {
			b, _ := os.ReadFile(p) //nolint:gosec // test walks its own source tree
			markup.Write(b)
		}
		return nil
	})
	// markup a script draws itself (the cancel button) counts, a selector does not
	for _, src := range jsSources(t) {
		markup.WriteString(src)
	}
	emitted := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:^|[^\[])data-([a-z][a-z0-9-]*)`).FindAllStringSubmatch(markup.String(), -1) {
		emitted[m[1]] = true
	}
	for name, src := range jsSources(t) {
		for _, m := range jsHook.FindAllStringSubmatch(src, -1) {
			if !emitted[m[1]] {
				t.Errorf("%s binds to [data-%s] but no template or handler emits it", name, m[1])
			}
		}
	}
}
