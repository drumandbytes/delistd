// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/i18n"
)

//go:embed static/*
var staticFS embed.FS

//go:embed templates/*
var templatesFS embed.FS

var templateFuncs = template.FuncMap{
	"pipelineLabel": pipelineLabel,
	"countryName":   country.DisplayIn,
	"langName":      langName,
	"lawName":       lawName,
	"isFollowUp":    history.IsFollowUp,
	"formatTime":    func(t time.Time) string { return t.Local().Format("Jan 2, 2006 3:04 PM") },
	"formatDate":    func(t time.Time) string { return t.Local().Format("Jan 2, 2006") },
	"providerName":  config.ProviderName,
	"countries":     country.All,
	"countryCode": func(name string) string {
		code, _ := country.Code(name)
		return code
	},
	"icon":        icon,
	"card":        card,
	"section":     section,
	"badge":       badge,
	"endcard":     func() template.HTML { return "</div>" },
	"dict":        dict,
	"profileForm": profileFormFor,
	"spinner":     spinner,
	"add":         func(a, b int) int { return a + b },
	// percent shows a 0..1 confidence as a whole-number percentage
	"percent": func(f float64) string { return fmt.Sprintf("%.0f%%", f*100) },
}

const templateDir = "templates"

// loadTemplates parses every template once. The layout and the partials form
// a shared base; each page is a clone of it plus the page's own "content"
// block (so pages can all define "content" without clashing), and each
// partial can also be rendered alone, as an HTMX fragment.
var loadTemplates = sync.OnceValues(func() (map[string]*template.Template, error) {
	base := template.New("").Funcs(templateFuncs)

	layout, err := templatesFS.ReadFile(templateDir + "/layout.html")
	if err != nil {
		return nil, fmt.Errorf("read layout: %w", err)
	}
	if _, err := base.Parse(string(layout)); err != nil {
		return nil, fmt.Errorf("parse layout: %w", err)
	}

	var pages, partials []string // paths under templates/
	err = fs.WalkDir(templatesFS, templateDir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() || !strings.HasSuffix(path, ".html") || path == templateDir+"/layout.html":
		case strings.Contains(path, "/partials/"):
			partials = append(partials, path)
		default:
			pages = append(pages, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}

	// a partial is invoked as {{template "partials/x.html" .}}
	for _, path := range partials {
		src, err := templatesFS.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if _, err := base.New(strings.TrimPrefix(path, templateDir+"/")).Parse(string(src)); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	}

	set := make(map[string]*template.Template, len(pages)+len(partials))
	for _, path := range partials {
		name := strings.TrimPrefix(path, templateDir+"/")
		set[name] = base.Lookup(name)
	}
	for _, path := range pages {
		src, err := templatesFS.ReadFile(path)
		if err != nil {
			return nil, err
		}
		page, err := base.Clone()
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(path, templateDir+"/")
		if _, err := page.Parse(string(src)); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		set[name] = page
	}
	return set, nil
})

// writeHTML sends a rendered page. Rendering into a buffer first means a
// template error gives a clean 500 instead of half a page followed by an
// error message.
func writeHTML(w http.ResponseWriter, t *template.Template, entry string, data any) {
	var buf bytes.Buffer
	var err error
	if entry == "" {
		err = t.Execute(&buf, data)
	} else {
		err = t.ExecuteTemplate(&buf, entry, data)
	}
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

// htmlStatus sets the status after the Content-Type: the translating writer
// decides on the first WriteHeader, so a type set later is lost and the page
// goes out untranslated.
func htmlStatus(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
}

func writeFragment(w http.ResponseWriter, code int, html string) {
	htmlStatus(w, code)
	_, _ = io.WriteString(w, html)
}

func (s *Server) renderPartial(w http.ResponseWriter, name string, data any) {
	t, ok := s.templates[name]
	if !ok {
		http.Error(w, "Template not found: "+name, http.StatusInternalServerError)
		return
	}
	writeHTML(w, t, "", data)
}

func (s *Server) renderWithCSRF(w http.ResponseWriter, r *http.Request, name string, data map[string]interface{}) {
	// the CSRF check is Sec-Fetch-Site based and uses no tokens; the keys stay
	// so a template mentioning {{.CSRFField}} still renders
	accounts, todo := true, 0
	data["CSRFField"] = template.HTML("")

	// always set, even before any config exists (the first /setup visit):
	// the layout takes len .Profiles
	data["Profiles"] = []config.NamedProfile{}
	data["ActiveProfile"] = config.NamedProfile{}
	// where the layout forms (language, profile, notices) return to: a POST-only
	// path has no GET route, so a re-rendered failed POST goes home
	data["CurrentPath"] = "/"
	if r.Method == http.MethodGet {
		data["CurrentPath"] = returnPath(r.URL)
	}
	data["Version"] = Version
	data["Lang"] = requestLang(r)
	data["LangOptions"] = langOptions
	if cfg := s.getConfig(); cfg != nil {
		data["Profiles"] = cfg.GetProfiles()
		data["ActiveProfile"] = s.activeProfile(r)
		data["LawNotice"] = lawNoticeFor(cfg, s.activeProfile(r))
		accounts = cfg.Social.On()
		if s.historyStore != nil && cfg.HasProfile() {
			if actions, err := s.historyStore.GetActionItems(s.activeProfile(r).ID); err == nil {
				batches, _ := s.approvals()
				todo = actions.Total() + len(batches)
			}
		}
		// one-time question after an upgrade; not on the pages that run before there is a config
		data["SocialPrompt"] = !cfg.Social.Asked() && !strings.HasPrefix(r.URL.Path, "/setup") && r.URL.Path != "/unlock" && len(cfg.GetProfiles()) > 0
	}

	data["Nav"], data["SubNav"], data["TodoCount"] = navFor(r.URL.Path, accounts), subNavFor(r.URL.Path), todo

	t, ok := s.templates[name]
	if !ok {
		http.Error(w, "Template not found: "+name, http.StatusInternalServerError)
		return
	}
	writeHTML(w, t, "layout", data)
}

// returnQueryKeys are the query parameters that are page state (filters,
// paging). Anything else, such as an OAuth ?code=, must not be copied into the
// hidden redirect fields of rendered pages.
var returnQueryKeys = []string{"search", "q", "category", "region", "status", "view", "filter", "type", "needs_review", "missing_email", "show_excluded", "page", "limit"}

func returnPath(u *url.URL) string {
	keep := url.Values{}
	for _, k := range returnQueryKeys {
		if v, ok := u.Query()[k]; ok {
			keep[k] = v
		}
	}
	if len(keep) == 0 {
		return u.EscapedPath()
	}
	return u.EscapedPath() + "?" + keep.Encode()
}

// langName is a language in its own words, and the code if it has none.
func langName(code string) string {
	if n := i18n.Names[code]; n != "" {
		return n
	}
	return code
}

// lawName is what a recorded letter template is called on screen: "gdpr-followup.de"
// is a GDPR letter. A template of the user's own keeps its name.
func lawName(tmpl string) string {
	base, _, _ := strings.Cut(tmpl, ".")
	base = strings.TrimSuffix(base, history.FollowUpSuffix)
	if l, ok := config.LookupLaw(base); ok {
		return l.Name
	}
	switch base {
	case "gdpr", "ccpa", "cpa":
		return strings.ToUpper(base)
	}
	return tmpl
}
