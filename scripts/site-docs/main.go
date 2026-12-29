// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// site-docs writes the site's documentation pages from docs/*.md at the latest
// release's tag, so the site never describes a feature nobody can install yet.
//
//	go run ./scripts/site-docs            # writes site/content/docs/*, site/data/docs.json
//	go run ./scripts/site-docs -worktree  # unreleased docs, for previews and layout checks
package main

import (
	"encoding/json"
	"errors"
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

// sitePages are docs that live as top-level site pages instead of under /docs/.
var sitePages = map[string]string{"languages": "/languages/", "templates": "/templates/", "security": "/security/", "ai-assistants": "/ai-assistants/"}

// Translations are published for these pages only, from docs/i18n/<lang>/<page>.md.
var translatedPages = []string{"getting-started", "commands", "multi-profile", "broker-replies", "stability"}

var siteLangs = strings.Fields("bg cs da de el es et fi fr hr hu is it lt lv nl no pl pt ro ru sk sl sv ar es-419 id ja ko ms pt-br tr vi zh")

const repoURL = "https://github.com/drumandbytes/delistd"

// Prerelease tags don't match: they are not what people install.
var tagRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

// latestTag returns the newest stable release tag, or "" when there is none.
func latestTag(tags []string) string {
	var best string
	var top [3]int
	for _, tag := range tags {
		m := tagRe.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		var v [3]int
		for i := range v {
			v[i], _ = strconv.Atoi(m[i+1])
		}
		if best == "" || slices.Compare(v[:], top[:]) > 0 {
			best, top = tag, v
		}
	}
	return best
}

var descRe = regexp.MustCompile(`<!--\s*description:\s*(.*?)\s*-->\n*`)

var (
	docLink    = regexp.MustCompile(`\]\(([A-Za-z0-9_.-]+)\.md(#[^)]*)?\)`) // dots allowed: upgrading-to-2.0.md
	parentLink = regexp.MustCompile(`\]\(\.\./([A-Za-z0-9_./-]+)(#[^)]*)?\)`)
)

// render turns one markdown doc into a Hugo page. The first heading becomes the
// page title, and relative links are pointed at the site or at GitHub.
// ref is the git tag the doc comes from, or "main".
func render(name, body, ref, lang string) string {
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
			text = strings.ReplaceAll(text, "](../"+p+"/", "]("+prefix+p+"/")
		}
	}

	var fm strings.Builder
	fm.WriteString("---\n")
	fmt.Fprintf(&fm, "title: %s\n", strconv.Quote(title))
	if description != "" {
		fmt.Fprintf(&fm, "description: %s\n", strconv.Quote(description))
	}
	fmt.Fprintf(&fm, "weight: %d\n", slices.Index(pages, name)+1)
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
	"stability":         "What Delistd's semantic versioning promises: the config, CLI, data and API surface that will not break within a major version.",
}

func git(repo string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...) //nolint:gosec // test runs a fixed command
	cmd.Dir = repo
	return cmd.Output()
}

// readDoc reads docs/<page>.md at the tag, or from the working tree when tag is "".
func readDoc(repo, tag, page string) ([]byte, bool) {
	if tag == "" {
		b, err := os.ReadFile(filepath.Join(repo, "docs", page+".md"))
		return b, err == nil
	}
	b, err := git(repo, "show", tag+":docs/"+page+".md")
	return b, err == nil
}

func run(repo, siteDir string, worktree bool) error {
	tag, ref, version := "", "main", "main"
	if !worktree {
		raw, err := git(repo, "tag", "--list", "v*")
		if err != nil {
			return fmt.Errorf("list tags: %w", err)
		}
		tag = latestTag(strings.Fields(string(raw)))
		if tag == "" {
			return errors.New("no release tag found: run git fetch --tags, or pass -worktree")
		}
		ref, version = tag, strings.TrimPrefix(tag, "v")
	}

	content := filepath.Join(siteDir, "content", "docs")
	if err := os.MkdirAll(content, 0o750); err != nil {
		return err
	}
	entries, err := os.ReadDir(content)
	if err != nil {
		return err
	}
	for _, e := range entries { // drop the last run's pages; the hand-written _index files stay
		if !strings.HasPrefix(e.Name(), "_index.") {
			if err := os.RemoveAll(filepath.Join(content, e.Name())); err != nil {
				return err
			}
		}
	}

	write := func(src, dst, page, lang string) error {
		body, ok := readDoc(repo, tag, src)
		if !ok {
			return nil // not in this release
		}
		return os.WriteFile(filepath.Join(content, dst+".md"), []byte(render(page, string(body), ref, lang)), 0o600)
	}
	for _, page := range pages {
		if err := write(page, page, page, ""); err != nil {
			return err
		}
	}
	for _, page := range translatedPages {
		for _, lang := range siteLangs {
			if err := write("i18n/"+lang+"/"+page, page+"."+lang, page, lang); err != nil {
				return err
			}
		}
	}

	data, err := json.Marshal(map[string]string{"version": version})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(siteDir, "data"), 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(siteDir, "data", "docs.json"), append(data, '\n'), 0o600)
}

func main() {
	repo := flag.String("repo", ".", "repository root")
	site := flag.String("site", "site", "Hugo site directory")
	worktree := flag.Bool("worktree", false, "use the working tree's docs instead of the latest release's")
	flag.Parse()
	if err := run(*repo, filepath.Join(*repo, *site), *worktree); err != nil {
		log.Fatal(err)
	}
}
