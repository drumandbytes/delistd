// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"bytes"
	"cmp"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/drumandbytes/delistd/internal/i18n"
)

// langCookie holds the web UI's language choice. Without it the browser's
// Accept-Language decides; English when nothing matches.
const langCookie = "delistd_lang"

type langOption struct{ Code, Name string }

var langOptions = func() []langOption {
	var o []langOption
	for c, n := range i18n.Names {
		o = append(o, langOption{c, n})
	}
	slices.SortFunc(o, func(a, b langOption) int { return cmp.Compare(a.Name, b.Name) })
	return o
}()

var latinAmerica = map[string]bool{"419": true, "mx": true, "ar": true, "co": true, "cl": true, "pe": true,
	"ve": true, "ec": true, "uy": true, "py": true, "bo": true, "cr": true, "pa": true, "gt": true, "do": true,
	"sv": true, "hn": true, "ni": true, "cu": true, "pr": true, "us": true}

func requestLang(r *http.Request) string {
	if c, err := r.Cookie(langCookie); err == nil && i18n.Supported(c.Value) {
		return c.Value
	}
	type cand struct {
		lang string
		q    float64
	}
	var cands []cand
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			q, _ = strconv.ParseFloat(v, 64)
		}
		base, region, _ := strings.Cut(strings.ToLower(tag), "-")
		switch {
		case base == "nb" || base == "nn":
			base = "no"
		case base == "pt" && region == "br":
			base += "-" + region
		case base == "es" && latinAmerica[region]:
			base = "es-419"
		}
		if i18n.Supported(base) && q > 0 {
			cands = append(cands, cand{base, q})
		}
	}
	slices.SortStableFunc(cands, func(a, b cand) int { return cmp.Compare(b.q, a.q) })
	if len(cands) > 0 {
		return cands[0].lang
	}
	return "en"
}

// secureCookie says whether a cookie for this request should carry the Secure flag:
// only when the page was served over TLS, directly or through a TLS-terminating proxy.
// The UI is normally plain HTTP on loopback, where a Secure cookie would never be sent back.
func secureCookie(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// handleAPISetLang stores the language choice and returns to the page it came from.
func (s *Server) handleAPISetLang(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	if l := r.FormValue("lang"); i18n.Supported(l) {
		http.SetCookie(w, &http.Cookie{Name: langCookie, Value: l, Path: "/", Secure: secureCookie(r), SameSite: http.SameSiteLaxMode, MaxAge: 365 * 24 * 60 * 60}) //nolint:gosec // language choice carries no secret
	}
	redirect := localPath(r.FormValue("redirect"))
	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// translate renders HTML responses in the request's language. Other
// responses (JSON, downloads, event streams) pass through untouched.
func translate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := requestLang(r)
		if lang == "en" {
			next.ServeHTTP(w, r)
			return
		}
		tw := &translatingWriter{ResponseWriter: w, lang: lang}
		next.ServeHTTP(tw, r)
		tw.finish()
	})
}

type translatingWriter struct {
	http.ResponseWriter
	lang   string
	status int
	buf    bytes.Buffer
	mode   int // 0 undecided, 1 buffering HTML, 2 pass through
}

func (t *translatingWriter) decide() {
	if t.mode != 0 {
		return
	}
	t.mode = 2
	h := t.Header()
	if strings.HasPrefix(h.Get("Content-Type"), "text/html") && h.Get("Content-Encoding") == "" && !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") {
		t.mode = 1
	}
}

func (t *translatingWriter) WriteHeader(code int) {
	t.decide()
	if t.mode == 1 {
		t.status = code
		return
	}
	t.ResponseWriter.WriteHeader(code)
}

func (t *translatingWriter) Write(p []byte) (int, error) {
	t.decide()
	if t.mode == 1 {
		return t.buf.Write(p)
	}
	return t.ResponseWriter.Write(p)
}

func (t *translatingWriter) Flush() {
	if f, ok := t.ResponseWriter.(http.Flusher); ok && t.mode != 1 {
		f.Flush()
	}
}

func (t *translatingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }

func (t *translatingWriter) finish() {
	if t.mode != 1 {
		return
	}
	out := i18n.Translate(t.lang, t.buf.Bytes())
	t.Header().Del("Content-Length")
	if t.status != 0 {
		t.ResponseWriter.WriteHeader(t.status)
	}
	_, _ = t.ResponseWriter.Write(out)
}

// localPath returns s when it is a same-site path safe to redirect to, else "".
// Browsers treat a backslash like a slash, so "/\\host" would leave the site.
func localPath(s string) string {
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") || strings.Contains(s, "\\") {
		return ""
	}
	if u, err := url.Parse(s); err != nil || u.Host != "" || u.Scheme != "" {
		return ""
	}
	return s
}

// translateText runs one plain-text string through the catalog for lang.
func translateText(lang, s string) string {
	out := string(i18n.Translate(lang, []byte("<p>"+html.EscapeString(s)+"</p>")))
	return html.UnescapeString(strings.TrimSuffix(strings.TrimPrefix(out, "<p>"), "</p>"))
}
