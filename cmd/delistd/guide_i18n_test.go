// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

var (
	i18nLine    = regexp.MustCompile(`^(guide_\w+) = (".*")\s*$`)
	placeholder = regexp.MustCompile(`\{\{\s*\.\w+\s*\}\}`)
)

// guideKeys reads the guide_* lines of one site i18n file (a flat TOML of key = "string").
func guideKeys(t *testing.T, lang string) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "site", "i18n", lang+".toml"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		if m := i18nLine.FindStringSubmatch(sc.Text()); m != nil {
			var v string
			if err := json.Unmarshal([]byte(m[2]), &v); err != nil {
				t.Fatalf("%s: %s: %v", lang, m[1], err)
			}
			out[m[1]] = v
		}
	}
	return out
}

func placeholders(s string) []string {
	p := placeholder.FindAllString(s, -1)
	for i := range p {
		p[i] = strings.Join(strings.Fields(p[i]), " ")
	}
	slices.Sort(p)
	return p
}

// Every language that can have a guide needs every guide sentence, with the same {{ .X }} fields, or
// the page shows English or an empty string where a sentence should be.
func TestGuideSentencesInEveryLanguage(t *testing.T) {
	en := guideKeys(t, "en")
	if len(en) < 70 {
		t.Fatalf("read only %d guide keys from en.toml", len(en))
	}
	for _, lang := range allGuideLangs() {
		got := guideKeys(t, lang)
		hasLetter := emailtmpl.ResolveName("gdpr", broker.Broker{Language: lang}) != "gdpr"
		for k, v := range en {
			switch {
			case k == "guide_tl_other" || k == "guide_desc_other": // only the English page can be national-law-only
				continue
			case strings.HasPrefix(k, "guide_ph_") && !hasLetter: // swapped into a localized letter only
				continue
			}
			tr, ok := got[k]
			if !ok || tr == "" {
				t.Errorf("%s.toml misses %s", lang, k)
				continue
			}
			if !slices.Equal(placeholders(tr), placeholders(v)) {
				t.Errorf("%s.toml %s has fields %v, want %v", lang, k, placeholders(tr), placeholders(v))
			}
			if strings.HasPrefix(k, "guide_ph_") && (!strings.HasPrefix(tr, "[") || !strings.HasSuffix(tr, "]")) {
				t.Errorf("%s.toml %s must stay in square brackets: %q", lang, k, tr)
			}
		}
		if n := got["guide_translation_notice"]; !strings.Contains(n, "Delistd") || !strings.Contains(n, "({{ .Link }})") {
			t.Errorf("%s.toml: the translation notice must name Delistd and link the English guide: %q", lang, n)
		}
	}
}
