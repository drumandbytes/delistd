// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package i18n translates rendered HTML pages. Templates stay English (the
// message key is the English text); a catalog per language maps it to that
// language and anything without an entry shows in English.
package i18n

import (
	"embed"
	"encoding/json"
	"html"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/drumandbytes/delistd/internal/country"
	xhtml "golang.org/x/net/html"
)

//go:embed catalogs/*.json
var catalogFS embed.FS

// Names are the languages the UI offers, each in its own language.
var Names = map[string]string{
	"bg": "Български", "cs": "Čeština", "da": "Dansk", "de": "Deutsch", "el": "Ελληνικά",
	"en": "English", "es": "Español", "et": "Eesti", "fi": "Suomi", "fr": "Français",
	"hr": "Hrvatski", "hu": "Magyar", "is": "Íslenska", "it": "Italiano", "lt": "Lietuvių",
	"lv": "Latviešu", "nl": "Nederlands", "no": "Norsk", "pl": "Polski", "pt": "Português",
	"ro": "Română", "ru": "Русский", "sk": "Slovenčina", "sl": "Slovenščina", "sv": "Svenska",
	"ar": "العربية", "es-419": "Español (Latinoamérica)", "id": "Bahasa Indonesia", "ja": "日本語",
	"ko": "한국어", "ms": "Bahasa Melayu", "pt-br": "Português (Brasil)", "tr": "Türkçe",
	"vi": "Tiếng Việt", "zh": "中文",
}

// skipTags hold text that must not be translated.
var skipTags = map[string]bool{"script": true, "style": true, "code": true, "pre": true, "textarea": true, "kbd": true}

// attrs whose value is shown to the user.
var textAttrs = map[string]bool{"title": true, "placeholder": true, "aria-label": true, "alt": true}

type catalog struct {
	exact    map[string]string
	patterns []pattern
}

type pattern struct {
	re  *regexp.Regexp
	out string
}

var (
	mu    sync.Mutex
	cache = map[string]*catalog{}
)

// Supported reports whether lang has a catalog (or is English).
func Supported(lang string) bool { _, ok := Names[lang]; return ok }

func load(lang string) *catalog {
	mu.Lock()
	defer mu.Unlock()
	if c, ok := cache[lang]; ok {
		return c
	}
	c := &catalog{exact: map[string]string{}}
	cache[lang] = c
	raw, err := catalogFS.ReadFile("catalogs/" + lang + ".json")
	if err != nil {
		return c
	}
	var m map[string]string
	if json.Unmarshal(raw, &m) != nil {
		return c
	}
	// Longest key first so the most specific pattern wins; map order would
	// make an overlapping looser pattern win at random.
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		v := m[k]
		if v == "" {
			continue
		}
		if strings.Contains(k, "{}") {
			re := regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(k), `\{\}`, "(.+?)") + "$")
			c.patterns = append(c.patterns, pattern{re, v})
		} else {
			c.exact[k] = v
		}
	}
	return c
}

func norm(s string) string { return strings.Join(strings.Fields(s), " ") }

var placeholderRe = regexp.MustCompile("\x01|https?://[^\\s<]+|[\\w.+-]+@[\\w.-]+\\w|\\d+")

// normalize turns the dates, addresses and numbers in s into "{}" and returns
// the key plus what each placeholder held, in text order (dates localized).
func normalize(lang, s string) (string, []string) {
	dated, dvals := findDates(lang, s)
	var vals []string
	key := placeholderRe.ReplaceAllStringFunc(dated, func(m string) string {
		if m == "\x01" {
			m, dvals = dvals[0], dvals[1:]
		}
		vals = append(vals, m)
		return "{}"
	})
	return key, vals
}

// fill puts vals into the {} slots of tr in one pass, so a {} inside a value
// (a URL, say) is never expanded again.
func fill(tr string, vals []string) string {
	var b strings.Builder
	for _, v := range vals {
		before, after, ok := strings.Cut(tr, "{}")
		if !ok {
			break
		}
		b.WriteString(before)
		b.WriteString(v)
		tr = after
	}
	b.WriteString(tr)
	return b.String()
}

func (c *catalog) lookup(lang, text string) (string, bool) {
	key, vals := normalize(lang, text)
	if v, ok := c.exact[key]; ok {
		return fill(v, vals), true
	}
	for _, p := range c.patterns {
		if m := p.re.FindStringSubmatch(key); m != nil {
			out := p.out
			for _, g := range m[1:] {
				out = strings.Replace(out, "{}", g, 1)
			}
			return fill(out, vals), true
		}
	}
	// a date on its own needs no catalog entry
	if _, dates := findDates(lang, text); len(dates) > 0 && !hasLetters(key) {
		return fill(key, vals), true
	}
	if _, ok := country.Code(text); ok {
		if n := country.DisplayIn(text, lang); n != text {
			return n, true
		}
	}
	return "", false
}

// Translate returns doc with its visible text in lang. English, unknown
// languages and untranslated strings come back unchanged.
func Translate(lang string, doc []byte) []byte {
	if lang == "" || lang == "en" || !Supported(lang) {
		return doc
	}
	c := load(lang)
	rtl := rtlLangs[lang]
	var out strings.Builder
	walk(doc, func(raw, key string, isText bool, tok *xhtml.Token, blk *block) {
		switch {
		case blk != nil:
			if tr, ok := c.lookup(lang, key); ok {
				if h, ok := blk.rebuild(tr, rtl); ok {
					lead := raw[:len(raw)-len(strings.TrimLeft(raw, " \t\r\n"))]
					trail := raw[len(strings.TrimRight(raw, " \t\r\n")):]
					out.WriteString(lead + h + trail)
					return
				}
			}
		case isText:
			if tr, ok := c.lookup(lang, key); ok {
				lead := raw[:len(raw)-len(strings.TrimLeft(raw, " \t\r\n"))]
				trail := raw[len(strings.TrimRight(raw, " \t\r\n")):]
				out.WriteString(lead + escape(tr, rtl) + trail)
				return
			}
		case tok != nil:
			changed := false
			for i, a := range tok.Attr {
				if textAttrs[a.Key] || (a.Key == "value" && isButton(tok)) {
					if tr, ok := c.lookup(lang, norm(a.Val)); ok {
						tok.Attr[i].Val, changed = tr, true
					}
				}
			}
			if changed {
				out.WriteString(tok.String())
				return
			}
		}
		out.WriteString(raw)
	})
	return []byte(out.String())
}

// Strings lists every translatable string in doc, for building catalogs.
func Strings(doc []byte) []string {
	var res []string
	walk(doc, func(_, key string, isText bool, tok *xhtml.Token, blk *block) {
		if blk != nil {
			res = append(res, keyOf(key))
		} else if isText {
			res = append(res, keyOf(key))
		} else if tok != nil {
			for _, a := range tok.Attr {
				if (textAttrs[a.Key] || (a.Key == "value" && isButton(tok))) && hasLetters(a.Val) {
					res = append(res, keyOf(norm(a.Val)))
				}
			}
		}
	})
	return res
}

// keyOf is the catalog key for English text: its dates, addresses and numbers
// become "{}".
func keyOf(s string) string { k, _ := normalize("de", s); return k }

func isButton(t *xhtml.Token) bool {
	if t.Data != "input" {
		return false
	}
	for _, a := range t.Attr {
		if a.Key == "type" && (a.Val == "submit" || a.Val == "button") {
			return true
		}
	}
	return false
}

var letters = regexp.MustCompile(`\p{L}{2}`)

func hasLetters(s string) bool { return letters.MatchString(s) }

// rtlLangs are the languages the layout renders right to left.
var rtlLangs = map[string]bool{"ar": true}

var ltrToken = regexp.MustCompile(`\{\{[^{}]*\}\}|\{[A-Za-z_][\w.]*\}|\[[A-Za-z_][\w.:-]*\]`)

// escape HTML-escapes s. In a right-to-left page it also isolates template
// tokens such as {{.FullName}} in <bdi dir="ltr">, so the brackets keep their
// order instead of mirroring.
func escape(s string, rtl bool) string {
	e := html.EscapeString(s)
	if !rtl {
		return e
	}
	return ltrToken.ReplaceAllString(e, `<bdi dir="ltr">$0</bdi>`)
}

// block is an element marked data-t: its inner HTML is translated as one
// sentence. Inline elements inside appear in the key as <a>, <b>, ... in order
// of appearance (</a> closes them, <a/> is a void one), so a translation can
// reorder them; their real tags are put back by rebuild.
type block struct {
	starts map[string]string // letter -> raw start tag (or void tag)
	ends   map[string]string // letter -> raw end tag
}

var blockTag = regexp.MustCompile(`</?[a-z]/?>`)

// rebuild turns a translated key back into HTML. It fails if the translation
// drops, repeats or invents a tag.
func (b *block) rebuild(tr string, rtl bool) (string, bool) {
	var out strings.Builder
	used := map[string]int{}
	last := 0
	for _, loc := range blockTag.FindAllStringIndex(tr, -1) {
		out.WriteString(escape(html.UnescapeString(tr[last:loc[0]]), rtl))
		last = loc[1]
		tag := tr[loc[0]:loc[1]]
		letter := strings.Trim(tag, "</>")
		switch {
		case strings.HasPrefix(tag, "</"):
			e, ok := b.ends[letter]
			if !ok {
				return "", false
			}
			out.WriteString(e)
		default:
			st, ok := b.starts[letter]
			if !ok {
				return "", false
			}
			used[letter]++
			out.WriteString(st)
		}
	}
	out.WriteString(escape(html.UnescapeString(tr[last:]), rtl))
	for l := range b.starts {
		if used[l] != 1 {
			return "", false
		}
	}
	return out.String(), true
}

func hasAttr(t xhtml.Token, name string) bool {
	for _, a := range t.Attr {
		if a.Key == name {
			return true
		}
	}
	return false
}

// opaque elements are never translated inside a block (code, keyboard keys).
var opaque = map[string]bool{"code": true, "kbd": true}

// readOpaque returns the raw HTML after an element's start tag up to and
// including its matching end tag.
func readOpaque(z *xhtml.Tokenizer, name string) string {
	var b strings.Builder
	depth := 1
	for depth > 0 {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			break
		}
		b.Write(z.Raw())
		switch tt {
		case xhtml.StartTagToken:
			if t := z.Token(); t.Data == name {
				depth++
			}
		case xhtml.EndTagToken:
			if t := z.Token(); t.Data == name {
				depth--
			}
		}
	}
	return b.String()
}

// readBlock consumes the tokens up to the end tag that closes an element named
// name and returns its inner HTML, the sentence key and the tag table.
func readBlock(z *xhtml.Tokenizer, name string) (inner, key string, blk *block, closeRaw string) {
	blk = &block{starts: map[string]string{}, ends: map[string]string{}}
	var in, k strings.Builder
	var open []string // letters of the open inline elements
	next := byte('a')
	depth := 1
	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			return in.String(), norm(k.String()), blk, ""
		}
		raw := string(z.Raw())
		switch tt {
		case xhtml.TextToken:
			in.WriteString(raw)
			k.WriteString(html.UnescapeString(raw))
			continue
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			t := z.Token()
			letter := string(next)
			next++
			blk.starts[letter] = raw
			if tt == xhtml.SelfClosingTagToken || isVoid(t.Data) {
				k.WriteString("<" + letter + "/>")
			} else if opaque[t.Data] || notranslate(t) {
				// commands, names and other values stay as written: one <x/> in the key
				whole := raw + readOpaque(z, t.Data)
				blk.starts[letter] = whole
				in.WriteString(whole)
				k.WriteString("<" + letter + "/>")
				continue
			} else {
				if t.Data == name {
					depth++
				}
				open = append(open, letter)
				blk.ends[letter] = "</" + t.Data + ">"
				k.WriteString("<" + letter + ">")
			}
		case xhtml.EndTagToken:
			t := z.Token()
			if t.Data == name && depth == 1 {
				return in.String(), norm(k.String()), blk, raw
			}
			if t.Data == name {
				depth--
			}
			if n := len(open); n > 0 {
				k.WriteString("</" + open[n-1] + ">")
				open = open[:n-1]
			}
		}
		in.WriteString(raw)
	}
}

// walk tokenizes doc and calls fn for each translatable text node (isText,
// key = normalized text), each start/self-closing tag (tok set, to inspect
// attributes) and each data-t block (blk set, raw = its inner HTML). raw is
// always the original bytes of the token.
func walk(doc []byte, fn func(raw, key string, isText bool, tok *xhtml.Token, blk *block)) {
	z := xhtml.NewTokenizer(strings.NewReader(string(doc)))
	skip := 0
	var stack []bool // per open element: did it raise skip
	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			return
		}
		raw := string(z.Raw())
		switch tt {
		case xhtml.TextToken:
			key := norm(html.UnescapeString(raw))
			if skip == 0 && hasLetters(key) {
				fn(raw, key, true, nil, nil)
			} else {
				fn(raw, "", false, nil, nil)
			}
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			t := z.Token()
			if tt == xhtml.StartTagToken && skip == 0 && !isVoid(t.Data) && hasAttr(t, "data-t") {
				fn(raw, "", false, &t, nil)
				inner, key, blk, closeRaw := readBlock(z, t.Data)
				if hasLetters(key) {
					fn(inner, key, false, nil, blk)
				} else {
					fn(inner, "", false, nil, nil)
				}
				fn(closeRaw, "", false, nil, nil)
				continue
			}
			s := skipTags[t.Data] || notranslate(t)
			if tt == xhtml.StartTagToken && !isVoid(t.Data) {
				stack = append(stack, s)
				if s {
					skip++
				}
			}
			if skip == 0 || (s && tt == xhtml.SelfClosingTagToken) {
				fn(raw, "", false, &t, nil)
			} else {
				fn(raw, "", false, nil, nil)
			}
		case xhtml.EndTagToken:
			if n := len(stack); n > 0 {
				if stack[n-1] {
					skip--
				}
				stack = stack[:n-1]
			}
			fn(raw, "", false, nil, nil)
		default:
			fn(raw, "", false, nil, nil)
		}
	}
}

func notranslate(t xhtml.Token) bool {
	for _, a := range t.Attr {
		if a.Key == "translate" && a.Val == "no" {
			return true
		}
	}
	return false
}

var void = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

func isVoid(tag string) bool { return void[tag] }
