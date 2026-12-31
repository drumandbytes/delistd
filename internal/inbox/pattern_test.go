// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

func allPatterns() []pattern {
	return slices.Concat(successPatterns, formRequiredPatterns, confirmationPatterns, rejectionPatterns, pendingPatterns,
		subjectSuccessPatterns, subjectFormPatterns, subjectRejectionPatterns, subjectPendingPatterns, testEmailPatterns,
		bouncePatterns, noDataPatterns, subjectNoDataPatterns, []pattern{uncertainNoDataPattern, adIDPattern})
}

func TestRequiredWords(t *testing.T) {
	for expr, want := range map[string]string{
		`(?i)has (removed|deleted)`:        "REMOVED DELETED",
		`(?i)(your )?(please )?confirm`:    "CONFIRM",
		`(?i)(online)?form`:                "FORM",
		`(?i)\b(if|unless)\b.{0,80}\bno\b`: "", // "if" is too short to look for
		`(?i)(ticket)*`:                    "",
		`(?i)(ticket){2}`:                  "TICKET",
		`(?i)δεδομένας`:                    foldCase("ΔΕΔΟΜΈΝΑΣ"),
		`[a-z]+`:                           "",
	} {
		if got := strings.Join(newPattern(expr).words, " "); got != want {
			t.Errorf("%s: words %q, want %q", expr, got, want)
		}
	}
}

// (?i) has a few surprising equals: the Greek final sigma, the long s and the
// Kelvin sign. Folding must agree with it, or a match would be skipped.
func TestPatternFoldsLikeRegexp(t *testing.T) {
	for _, c := range [][2]string{
		{`(?i)αριθμός`, "ΑΡΙΘΜΌΣ"}, {`(?i)αριθμόσ`, "αριθμός"}, {`(?i)request`, "requeſt"}, {`(?i)ticket`, "TIC\u212aET"},
		{`(?i)löschung`, "LÖSCHUNG"}, {`(?i)удалены`, "УДАЛЕНЫ"}, {`(?i)request`, "\xffrequest\xff"},
	} {
		p := newPattern(c[0])
		if len(p.words) == 0 || !p.re.MatchString(c[1]) {
			t.Fatalf("%s: bad case", c[0])
		}
		if !p.match(newText(c[1])) {
			t.Errorf("%s: %q skipped", c[0], c[1])
		}
	}
}

// Looking for a pattern's words first never hides a match. Every tenth golden
// case is enough here: TestClassifierMatchesGolden checks the verdicts of all.
func TestPrefilterHidesNoMatch(t *testing.T) {
	patterns := allPatterns()
	unfiltered := 0
	for _, p := range patterns {
		if len(p.words) == 0 {
			unfiltered++
		}
	}
	if unfiltered*20 > len(patterns) {
		t.Errorf("%d of %d patterns always run", unfiltered, len(patterns))
	}
	cases := loadGolden(t)
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	for w := range workers {
		wg.Go(func() {
			for i := w * 10; i < len(cases); i += workers * 10 {
				s := cases[i].In.Subject + "\n" + cases[i].In.Body
				tx := newText(s)
				for _, p := range patterns {
					if !p.possible(tx) && p.re.MatchString(s) {
						t.Errorf("%s matches %q but none of %q is in it", p.re, s, p.words)
					}
				}
			}
		})
	}
	wg.Wait()
}

func BenchmarkClassifyResponse(b *testing.B) {
	line := "Dear Jane, thank you for your message about your account with our company. Our team looks at every message in the order it arrives. "
	for name, size := range map[string]int{"2KB": 2 << 10, "32KB": 32 << 10} {
		e := &Email{From: "privacy@acme.example", FromDomain: "acme.example", Subject: "Re: your message", Body: strings.Repeat(line, size/len(line)+1)}
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				ClassifyResponse(e)
			}
		})
	}
}
