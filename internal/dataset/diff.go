// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package dataset

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Change is one difference between two versions of a list.
type Change struct {
	List  string // brokers, brokers_verified, social, authorities
	Entry string // the entry's id or code, through Escape
	Field string // through Escape; "" when the whole entry was added or removed
	Was   string
	Now   string
	// Route is true when an address or link changed: the fields that decide
	// where someone's data or browser goes.
	Route bool
}

// Quote shows look-alike letters and control characters as escapes.
func Quote(s string) string { return strconv.QuoteToASCII(s) }

// Escape is Quote for text that rarely needs it: printable ASCII stays as it is.
func Escape(s string) string {
	if q := Quote(s); q != `"`+s+`"` {
		return q
	}
	return s
}

// Routes keeps only the changes to addresses and links.
func Routes(all []Change) []Change {
	return slices.DeleteFunc(slices.Clone(all), func(c Change) bool { return !c.Route })
}

func (c Change) String() string {
	q := Quote
	switch {
	case c.Field != "":
		return fmt.Sprintf("%s/%s %s: %s -> %s", c.List, c.Entry, c.Field, q(c.Was), q(c.Now))
	case c.Was == "":
		return fmt.Sprintf("%s/%s added: %s", c.List, c.Entry, q(c.Now))
	default:
		return fmt.Sprintf("%s/%s removed: %s", c.List, c.Entry, q(c.Was))
	}
}

// Diff lists every change between two versions, field by field. It works on
// the raw YAML, so a field this build does not know about still shows.
func Diff(old, now Files) ([]Change, error) {
	var out []Change
	for _, l := range []struct {
		name, root, id string
		old, now       []byte
	}{
		{"brokers", "brokers", "id", old.Brokers, now.Brokers},
		{"brokers_verified", "brokers", "id", old.BrokersVerified, now.BrokersVerified},
		{"social", "platforms", "id", old.Social, now.Social},
		{"authorities", "authorities", "code", old.Authorities, now.Authorities},
	} {
		a, err := entries(l.old, l.root, l.id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.name, err)
		}
		b, err := entries(l.now, l.root, l.id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.name, err)
		}
		for _, id := range keysOf(a, b) {
			was, had := a[id]
			is, has := b[id]
			if had != has {
				out = append(out, Change{List: l.name, Entry: Escape(id), Was: routes(was), Now: routes(is), Route: true})
				continue
			}
			for _, f := range keysOf(was, is) {
				if was[f] != is[f] {
					out = append(out, Change{l.name, Escape(id), Escape(f), was[f], is[f], isRoute(was[f]) || isRoute(is[f])})
				}
			}
		}
	}
	return out, nil
}

func keysOf[V any](a, b map[string]V) []string {
	ks := slices.AppendSeq(slices.Collect(maps.Keys(a)), maps.Keys(b))
	slices.SortFunc(ks, cmp.Compare[string])
	return slices.Compact(ks)
}

// entries reads a list into id -> field path -> value.
func entries(raw []byte, root, id string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	if len(raw) == 0 {
		return out, nil
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	list, _ := doc[root].([]any)
	for i, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("entry %d is not a mapping", i)
		}
		key := fmt.Sprint(m[id])
		if _, dup := out[key]; dup {
			key = fmt.Sprintf("%s (entry %d)", key, i)
		}
		fields := map[string]string{}
		flatten("", m, fields)
		out[key] = fields
	}
	return out, nil
}

func flatten(path string, v any, out map[string]string) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			flatten(strings.TrimPrefix(path+"."+k, "."), x, out)
		}
	case []any:
		for i, x := range v {
			flatten(fmt.Sprintf("%s[%d]", path, i), x, out)
		}
	default:
		out[path] = fmt.Sprint(v)
	}
}

// isRoute is true for a whole address or link, not a note that mentions one.
func isRoute(s string) bool {
	return len(strings.Fields(s)) == 1 && (strings.Contains(s, "@") || strings.Contains(s, "://"))
}

// routes sums up an entry that came or went: its name, addresses and links.
func routes(e map[string]string) string {
	if e == nil {
		return ""
	}
	parts := []string{cmp.Or(e["name"], e["authority"], "(no name)")}
	for _, f := range slices.Sorted(maps.Keys(e)) {
		if isRoute(e[f]) && !strings.HasPrefix(f, "sources") {
			parts = append(parts, f+"="+e[f])
		}
	}
	return strings.Join(parts, " ")
}
