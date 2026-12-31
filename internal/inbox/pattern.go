// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A reply is checked against several hundred phrases and matches a handful.
// Go's regexp needs a full pass over the text for each, which made a long
// reply take most of a second. A phrase like "we have (removed|deleted)" can
// only match text containing "removed" or "deleted", and looking for a word is
// far cheaper, so the expression runs only when one of its words is there.

// pattern is a regular expression plus words of which any match contains at
// least one (folded, see foldCase). No words means it always has to run.
type pattern struct {
	re    *regexp.Regexp
	words []string
}

func newPattern(expr string) pattern {
	p := pattern{re: regexp.MustCompile(expr)}
	if tree, err := syntax.Parse(expr, syntax.Perl); err == nil {
		p.words = requiredWords(tree)
	}
	return p
}

// text is a reply's text with its folded copy, made once for all patterns.
type text struct{ raw, folded string }

func newText(s string) text { return text{s, foldCase(s)} }

// possible is false when p cannot match t. True means only that it might.
func (p pattern) possible(t text) bool {
	for _, w := range p.words {
		if strings.Contains(t.folded, w) {
			return true
		}
	}
	return len(p.words) == 0
}

func (p pattern) match(t text) bool { return p.possible(t) && p.re.MatchString(t.raw) }

// foldCase maps letters that (?i) treats as equal to one of them. ToLower is
// not enough: it keeps "ς" and "σ" apart, which (?i) does not.
func foldCase(s string) string { return strings.Map(foldRune, s) }

func foldRune(r rune) rune {
	if r < utf8.RuneSelf {
		// the lowest letter that folds with an ASCII one is its capital
		if 'a' <= r && r <= 'z' {
			r -= 'a' - 'A'
		}
		return r
	}
	low := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		low = min(low, f)
	}
	return low
}

// minWord is the shortest word worth looking for; shorter ones are in every text.
const minWord = 3

// requiredWords returns folded words of which every match of re contains at
// least one, or nil when there is no such list.
func requiredWords(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpLiteral:
		if len(re.Rune) >= minWord {
			return []string{foldCase(string(re.Rune))}
		}
	case syntax.OpCapture, syntax.OpPlus:
		return requiredWords(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min > 0 {
			return requiredWords(re.Sub[0])
		}
	case syntax.OpConcat:
		// every part has to match, so any part's words will do: take the rarest
		var best []string
		for _, sub := range re.Sub {
			if words := requiredWords(sub); shortest(words) > shortest(best) {
				best = words
			}
		}
		return best
	case syntax.OpAlternate:
		// one branch without words can match on its own
		var all []string
		for _, sub := range re.Sub {
			words := requiredWords(sub)
			if words == nil {
				return nil
			}
			all = append(all, words...)
		}
		return all
	}
	return nil
}

// shortest is the length of the shortest word: longer words are in fewer texts.
func shortest(words []string) int {
	n := 0
	for _, w := range words {
		if l := utf8.RuneCountInString(w); n == 0 || l < n {
			n = l
		}
	}
	return n
}
