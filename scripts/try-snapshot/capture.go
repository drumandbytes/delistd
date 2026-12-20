// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/i18n"
	"github.com/drumandbytes/delistd/internal/social"
)

const prefix = "/try"

//go:embed demo.js demo.css tour.json
var assets embed.FS

var (
	nonAlnumRe = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	// no redirects: a redirected page is not a page of its own
	client   = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	linkRe   = regexp.MustCompile(`(href|action)="(/[^"]*)"`)
	htmxRe   = regexp.MustCompile(`<script[^>]*htmx[^>]*></script>`)
	srcRe    = regexp.MustCompile(`(src|href)="/static/`)
	skipPath = []string{"/api/", "/export", "/setup", "/oauth", "/unlock", "/static/", "/healthz", "/screenshot", "/helper", "/login", "/complete", "/skip", "/delete", "search=", "page=", "/new", "category=", "broker="}
)

// outPath maps a request path and query to the directory it is saved in.
func outPath(u *url.URL) string {
	p := strings.Trim(u.Path, "/")
	if u.RawQuery != "" {
		q := nonAlnumRe.ReplaceAllString(u.RawQuery, "-")
		p = filepath.Join(p, "q-"+strings.Trim(q, "-"))
	}
	return p
}

func langDir(lang string) string {
	if lang == "en" {
		return ""
	}
	return lang
}

func publicURL(u *url.URL, lang string) string {
	return prefix + "/" + filepath.ToSlash(filepath.Join(langDir(lang), outPath(u))) + "/"
}

func skipped(raw string) bool {
	for _, s := range skipPath {
		if strings.Contains(raw, s) {
			return true
		}
	}
	return false
}

func fetch(base, uri, lang string) (string, bool, error) {
	req, err := http.NewRequest("GET", base+uri, nil) //nolint:gosec // test fetches the local server
	if err != nil {
		return "", false, err
	}
	req.AddCookie(&http.Cookie{Name: "delistd_lang", Value: lang}) //nolint:gosec // test client cookie
	resp, err := client.Do(req)                                    //nolint:gosec // test fetches the local server
	if err != nil {
		return "", false, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false, err
	}
	ok := resp.StatusCode == 200 && strings.Contains(resp.Header.Get("Content-Type"), "text/html")
	return string(body), ok, nil
}

func capture(base, out string) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := copyStatic(out); err != nil {
		return err
	}
	if err := writeData(out); err != nil {
		return err
	}
	// English decides which pages exist; every language gets the same set.
	pages := map[string]string{}
	seen := map[string]bool{"/": true}
	letters := 0 // crawl only the first few /brokers/<id>/email pages
	queue := []string{"/"}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		body, ok, err := fetch(base, cur, "en")
		if err != nil {
			return err
		}
		if !ok {
			delete(seen, cur)
			continue
		}
		pages[cur] = body
		for _, m := range linkRe.FindAllStringSubmatch(body, -1) {
			raw := strings.ReplaceAll(m[2], "&amp;", "&")
			if m[1] != "href" || skipped(raw) || seen[raw] || strings.HasPrefix(raw, "//") {
				continue
			}
			if strings.HasPrefix(raw, "/brokers/") {
				if letters++; letters > 8 {
					continue
				}
			}
			seen[raw] = true
			queue = append(queue, raw)
		}
	}
	langs := []string{}
	for l := range i18n.Names {
		langs = append(langs, l)
	}
	slices.Sort(langs)
	n := 0
	for _, lang := range langs {
		for uri := range pages {
			body := pages[uri]
			if lang != "en" {
				var ok bool
				var err error
				if body, ok, err = fetch(base, uri, lang); err != nil || !ok {
					return fmt.Errorf("%s in %s: %v", uri, lang, err)
				}
			}
			u, _ := url.Parse(uri)
			dst := filepath.Join(out, langDir(lang), outPath(u), "index.html")
			if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
				return err
			}
			if err := os.WriteFile(dst, []byte(rewrite(body, seen, lang)), 0o600); err != nil {
				return err
			}
			n++
		}
	}
	fmt.Fprintf(os.Stderr, "captured %d pages in %d languages into %s\n", n, len(langs), out)
	return nil
}

func rewrite(body string, seen map[string]bool, lang string) string {
	body = htmxRe.ReplaceAllString(body, "")
	body = srcRe.ReplaceAllString(body, `$1="`+prefix+`/static/`)
	body = linkRe.ReplaceAllStringFunc(body, func(m string) string {
		sub := linkRe.FindStringSubmatch(m)
		raw := strings.ReplaceAll(sub[2], "&amp;", "&")
		if strings.HasPrefix(raw, prefix+"/static/") {
			return m
		}
		if sub[1] == "href" && seen[raw] {
			u, _ := url.Parse(raw)
			return `href="` + publicURL(u, lang) + `"`
		}
		if sub[1] == "href" {
			return `href="#" data-demo-off`
		}
		return m
	})
	body = strings.Replace(body, "</head>", `<meta name="robots" content="noindex"><link rel="stylesheet" href="`+prefix+`/static/css/demo.css"></head>`, 1)
	return strings.Replace(body, "</body>", `<script src="`+prefix+`/static/js/demo.js"></script></body>`, 1)
}

func copyStatic(out string) error {
	src := "internal/web/static"
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if strings.HasSuffix(rel, "htmx.min.js") {
			return nil
		}
		dst := filepath.Join(out, "static", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			return err
		}
		b, err := os.ReadFile(p) //nolint:gosec // test walks its own source tree
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".css") {
			b = []byte(strings.ReplaceAll(string(b), `url("/static/`, `url("`+prefix+`/static/`))
		}
		return os.WriteFile(dst, b, 0o600)
	})
	if err != nil {
		return err
	}
	for name, dst := range map[string]string{"demo.css": "css/demo.css", "demo.js": "js/demo.js"} {
		b, _ := assets.ReadFile(name)
		if err := os.WriteFile(filepath.Join(out, "static", dst), b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// writeData saves the broker list and the account checklist for the client-side search.
func writeData(out string) error {
	db, err := broker.LoadList("", "", "")
	if err != nil {
		return err
	}
	brokers := [][]any{}
	for i, b := range db.Brokers {
		brokers = append(brokers, []any{b.Name, b.ID, b.Email, b.Category, b.Region, i < sentCount})
	}
	for _, f := range fakes {
		brokers = append(brokers, []any{f.Name, f.ID, "privacy@" + f.ID + ".example.invalid", f.Category, f.Region, true})
	}
	raw, err := os.ReadFile("data/social.yaml")
	if err != nil {
		return err
	}
	platforms, err := social.Parse(raw)
	if err != nil {
		return err
	}
	services := [][]string{}
	for _, p := range platforms {
		link := p.DeleteURL
		if link == "" {
			link = p.RequestURL
		}
		services = append(services, []string{p.Name, p.Category, link})
	}
	dir := filepath.Join(out, "static", "data")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if err := writeTour(dir, len(brokers), len(services)); err != nil {
		return err
	}
	for name, v := range map[string]any{"brokers": brokers, "services": services} {
		b, _ := json.Marshal(v)
		if err := os.WriteFile(filepath.Join(dir, name+".json"), b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// writeTour saves the tour and bar strings of each language.
func writeTour(dir string, brokers, services int) error {
	raw, _ := assets.ReadFile("tour.json")
	var all map[string]map[string]string
	if err := json.Unmarshal(raw, &all); err != nil {
		return err
	}
	fill := strings.NewReplacer("{brokers}", fmt.Sprint(brokers), "{services}", fmt.Sprint(services))
	for lang := range i18n.Names {
		out := map[string]string{}
		for k, v := range all[lang] {
			out[k] = fill.Replace(v)
		}
		b, _ := json.Marshal(out)
		if err := os.WriteFile(filepath.Join(dir, "tour-"+lang+".json"), b, 0o600); err != nil {
			return err
		}
	}
	return nil
}
