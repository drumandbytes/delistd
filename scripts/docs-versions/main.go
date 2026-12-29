// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// docs-versions writes the versioned documentation pages for the site.
//
// The newest release line of the latest and the previous major version gets a
// snapshot of the user-facing docs taken from its newest tag, plus a "next"
// snapshot of the working tree. Only the latest release is published in every
// language. Hugo then builds all of them in one pass with the same layout.
//
//	go run ./scripts/docs-versions            # writes site/content/docs/*, site/data/docs_versions.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// pages are the user-facing docs. Developer notes stay out of the site.
var pages = []string{"getting-started", "commands", "multi-profile", "mcp", "stability", "broker-replies", "account-checklist", "configuration", "ui-cli-parity"}

// sitePages are docs that live as top-level site pages instead of versioned doc pages.
var sitePages = map[string]string{"languages": "/languages/", "templates": "/templates/", "security": "/security/", "ai-assistants": "/ai-assistants/"}

// Translations are published for these pages of the latest release only, from docs/i18n/<lang>/<page>.md.
var translatedPages = []string{"getting-started", "commands", "multi-profile", "broker-replies", "stability"}

var siteLangs = strings.Fields("bg cs da de el es et fi fr hr hu is it lt lv nl no pl pt ro ru sk sl sv ar es-419 id ja ko ms pt-br tr vi zh")

const repoURL = "https://github.com/drumandbytes/delistd"

type Version struct {
	Slug   string   `json:"slug"`
	Label  string   `json:"label"`
	Status string   `json:"status"` // nightly or stable
	Latest bool     `json:"latest,omitempty"`
	Pages  []string `json:"pages"`
	ref    string   // git tag, or "" for the working tree
}

// semver is major, minor, patch.
type semver [3]int

// Prerelease tags don't match: only stable releases get docs.
var tagRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

func parseTag(tag string) (v semver, ok bool) {
	m := tagRe.FindStringSubmatch(tag)
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

// selectVersions returns the dropdown entries: next, then the newest stable
// minor line of the latest and the previous major, newest first.
// site/layouts/index.redirects sends every other version to the latest.
func selectVersions(tags []string) []Version {
	type tagged struct {
		tag string
		v   semver
	}
	var releases []tagged
	for _, tag := range tags {
		// 0.x predates the 1.x stability promise; its docs are not worth a version.
		if v, ok := parseTag(tag); ok && v[0] > 0 {
			releases = append(releases, tagged{tag, v})
		}
	}
	slices.SortFunc(releases, func(a, b tagged) int { return slices.Compare(b.v[:], a.v[:]) })

	out := []Version{{Slug: "next", Label: "Nightly", Status: "nightly"}}
	for i, t := range releases {
		major, minor := t.v[0], t.v[1]
		if i > 0 && (releases[i-1].v[0] == major || major < releases[0].v[0]-1) {
			continue
		}
		slug := fmt.Sprintf("%d.%d", major, minor)
		out = append(out, Version{Slug: slug, Label: slug, Status: "stable", Latest: i == 0, ref: t.tag})
	}
	return out
}

var descRe = regexp.MustCompile(`<!--\s*description:\s*(.*?)\s*-->\n*`)

var (
	docLink    = regexp.MustCompile(`\]\(([A-Za-z0-9_.-]+)\.md(#[^)]*)?\)`) // dots allowed: upgrading-to-2.0.md
	parentLink = regexp.MustCompile(`\]\(\.\./([A-Za-z0-9_./-]+)(#[^)]*)?\)`)
)

// render turns one markdown doc into a Hugo page. The first heading becomes the
// page title, and relative links are pointed at the site or at GitHub.
func render(name, body string, v Version, lang string) string {
	lines := strings.Split(body, "\n")
	title := name
	for i, l := range lines {
		if t, ok := strings.CutPrefix(l, "# "); ok {
			title = strings.TrimSpace(t)
			lines = append(lines[:i], lines[i+1:]...)
			break
		}
	}
	text := strings.Join(lines, "\n")
	ref := "main"
	if v.ref != "" {
		ref = v.ref
	}
	known := map[string]bool{}
	for _, p := range pages {
		known[p] = true
	}
	// Parent links first: the doc-link rewrite emits ../<page>/, which parentLink would also match.
	text = parentLink.ReplaceAllString(text, "]("+repoURL+"/blob/"+ref+"/$1$2)")
	text = docLink.ReplaceAllStringFunc(text, func(m string) string {
		sub := docLink.FindStringSubmatch(m)
		if u, ok := sitePages[sub[1]]; ok {
			return "](" + u + sub[2] + ")"
		}
		if known[sub[1]] {
			return "](../" + sub[1] + "/" + sub[2] + ")"
		}
		return "](" + repoURL + "/blob/" + ref + "/docs/" + sub[1] + ".md" + sub[2] + ")"
	})

	description := docDescriptions[name]
	if lang != "" {
		// a translation carries its own description in a leading <!-- description: ... --> line
		if m := descRe.FindStringSubmatch(text); m != nil {
			description = strings.TrimSpace(m[1])
			text = strings.Replace(text, m[0], "", 1)
		}
		// pages that are translated link to their translation, the rest to English
		for _, p := range pages {
			prefix := "/docs/"
			if slices.Contains(translatedPages, p) {
				prefix = "/" + lang + "/docs/"
			}
			text = strings.ReplaceAll(text, "](../"+p+"/", "]("+prefix+v.Slug+"/"+p+"/")
		}
	}

	var fm strings.Builder
	fm.WriteString("---\n")
	fmt.Fprintf(&fm, "title: %s\n", strconv.Quote(title))
	if description != "" {
		fmt.Fprintf(&fm, "description: %s\n", strconv.Quote(description))
	}
	fmt.Fprintf(&fm, "docs_version: %s\ndocs_page: %s\n", strconv.Quote(v.Slug), strconv.Quote(name))
	if !v.Latest {
		fm.WriteString("robots: noindex\nsitemap:\n  disable: true\n")
	}
	fm.WriteString("---\n\n")
	return fm.String() + strings.TrimLeft(text, "\n")
}

// docDescriptions are the meta descriptions for the published doc pages; the
// first paragraphs of the markdown are code blocks or callouts, so they can't
// be lifted automatically.
var docDescriptions = map[string]string{
	"getting-started":   "Step-by-step setup for first-time users: download Delistd, create a Gmail app password, run the setup wizard and send your first removal requests.",
	"commands":          "Every Delistd command, flag and config.yaml key: sending removal requests, monitoring your inbox, and running the local web UI.",
	"broker-replies":    "How to handle data broker replies to your removal requests: confirmations, ID checks, refusals, and what Delistd classifies automatically.",
	"mcp":               "Run Delistd's local MCP server so an agent can work through broker follow-ups while you review batches and handle verification.",
	"account-checklist": "Where to delete an account, or ask for your data to be deleted, on social media, shopping and other services, from the Delistd command line or web app.",
	"configuration":     "Every config.yaml key Delistd reads: profile, mail, sending limits, browser automation and web UI settings, with defaults.",
	"ui-cli-parity":     "What the Delistd web UI and the command line can each do, and what is deliberately available on only one side.",
	"multi-profile":     "Send and track removal requests for more than one person from a single Delistd install, with fully separate history per profile.",
	"stability":         "What Delistd's semantic versioning promises in 1.x: the config, CLI, data and API surface that will not break between minor releases.",
}

func git(repo string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...) //nolint:gosec // test runs a fixed command
	cmd.Dir = repo
	return cmd.Output()
}

func readDoc(repo string, v Version, page string) ([]byte, bool) {
	if v.ref == "" {
		b, err := os.ReadFile(filepath.Join(repo, "docs", page+".md"))
		return b, err == nil
	}
	b, err := git(repo, "show", v.ref+":docs/"+page+".md")
	return b, err == nil
}

func run(repo, siteDir string) error {
	raw, err := git(repo, "tag", "--list", "v*")
	if err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	versions := selectVersions(strings.Fields(string(raw)))

	content := filepath.Join(siteDir, "content", "docs")
	entries, _ := os.ReadDir(content)
	for _, e := range entries { // drop stale snapshots; _index.md stays
		if e.IsDir() {
			if err := os.RemoveAll(filepath.Join(content, e.Name())); err != nil {
				return err
			}
		}
	}

	for i := range versions {
		v := &versions[i]
		v.Pages = []string{}
		dir := filepath.Join(content, v.Slug)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		for _, page := range pages {
			body, ok := readDoc(repo, *v, page)
			if !ok {
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, page+".md"), []byte(render(page, string(body), *v, "")), 0o600); err != nil {
				return err
			}
			v.Pages = append(v.Pages, page)
		}
		if v.Latest {
			for _, page := range translatedPages {
				for _, lang := range siteLangs {
					body, ok := readDoc(repo, *v, "i18n/"+lang+"/"+page)
					if !ok {
						continue
					}
					if err := os.WriteFile(filepath.Join(dir, page+"."+lang+".md"), []byte(render(page, string(body), *v, lang)), 0o600); err != nil {
						return err
					}
				}
			}
		}
		index := fmt.Sprintf("---\ntitle: %s\ndescription: %s\ndocs_version: %s\ndocs_status: %s\n", strconv.Quote("Delistd "+v.Label+" documentation"), strconv.Quote("Documentation for Delistd "+v.Label+": commands and configuration, broker replies, multi-profile setup, MCP automation and the stability policy."), strconv.Quote(v.Slug), strconv.Quote(v.Status))
		if !v.Latest {
			index += "robots: noindex\nsitemap:\n  disable: true\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "_index.md"), []byte(index+"---\n"), 0o600); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(map[string]any{"versions": versions}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(siteDir, "data"), 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(siteDir, "data", "docs_versions.json"), append(data, '\n'), 0o600)
}

func main() {
	repo := flag.String("repo", ".", "repository root")
	site := flag.String("site", "site", "Hugo site directory")
	flag.Parse()
	if err := run(*repo, filepath.Join(*repo, *site)); err != nil {
		log.Fatal(err)
	}
}
