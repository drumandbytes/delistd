// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLatestTag(t *testing.T) {
	for _, tc := range []struct {
		tags []string
		want string
	}{
		{[]string{"v3.9.3", "v3.10.0", "v3.10.2", "v2.7.9", "v0.9.0"}, "v3.10.2"},
		{[]string{"v1.2.0", "v2.0.0-beta.1", "latest", "v3", "4.0.0"}, "v1.2.0"},
		{nil, ""},
	} {
		if got := latestTag(tc.tags); got != tc.want {
			t.Errorf("latestTag(%v) = %q, want %q", tc.tags, got, tc.want)
		}
	}
}

func TestRender(t *testing.T) {
	body := "# Commands\n\nSee [multi-profile](multi-profile.md#setup), [architecture](architecture.md) and [the README](../README.md#top) and [an example](../examples/codex-mcp.toml).\n"
	out := render("commands", body, "v1.2.9", "")
	for _, want := range []string{
		`title: "Commands"`, `description: "Every Delistd command`, "weight: 2\n",
		"](../multi-profile/#setup)",
		"](https://github.com/drumandbytes/delistd/blob/v1.2.9/docs/architecture.md)",
		"](https://github.com/drumandbytes/delistd/blob/v1.2.9/README.md#top)",
		"](https://github.com/drumandbytes/delistd/blob/v1.2.9/examples/codex-mcp.toml)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "# Commands") || strings.Contains(out, "noindex") {
		t.Errorf("heading kept or page hidden:\n%s", out)
	}
	// a file name with a dot in it (upgrading-to-2.0.md) is a doc link too, not a path under the page
	out = render("stability", "# S\n\nsee [guide](upgrading-to-2.0.md)", "v2.3.2", "")
	if !strings.Contains(out, "](https://github.com/drumandbytes/delistd/blob/v2.3.2/docs/upgrading-to-2.0.md)") {
		t.Errorf("dotted doc link not rewritten:\n%s", out)
	}
	out = render("commands", "no heading, see [x](architecture.md)", "main", "")
	if !strings.Contains(out, `title: "commands"`) || !strings.Contains(out, "/blob/main/") {
		t.Errorf("fallback title or main ref wrong:\n%s", out)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...) //nolint:gosec // test runs a fixed command
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestRun(t *testing.T) {
	repo := t.TempDir()
	put := func(name, body string) {
		t.Helper()
		p := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "init", "-q")
	site := filepath.Join(repo, "site")
	if err := run(repo, site, false); err == nil {
		t.Fatal("built release docs without a release")
	}

	release := func(tag, text string) {
		t.Helper()
		put("docs/commands.md", "# Commands\n\n"+text+"\n")
		runGit(t, repo, "add", "docs")
		runGit(t, repo, "commit", "-q", "-m", tag)
		runGit(t, repo, "tag", tag)
	}
	release("v1.9.0", "Old text.")
	put("docs/i18n/de/commands.md", "# Befehle\n")
	release("v1.10.0", "Released text.")
	put("docs/commands.md", "# Commands\n\nUnreleased text.\n")
	put("docs/mcp.md", "# MCP\n")

	// Leftovers from an earlier run go, in both the old and the new layout.
	put("site/content/docs/3.9/commands.md", "stale")
	put("site/content/docs/gone.md", "stale")
	put("site/content/docs/_index.md", "keep")
	put("site/content/docs/_index.de.md", "keep")

	has := func(rel, want string) bool {
		b, err := os.ReadFile(filepath.Join(site, rel)) //nolint:gosec // a path under t.TempDir()
		return err == nil && strings.Contains(string(b), want)
	}
	exists := func(rel string) bool {
		_, err := os.Stat(filepath.Join(site, "content", "docs", rel))
		return err == nil
	}
	if err := run(repo, site, false); err != nil {
		t.Fatal(err)
	}
	if !has("content/docs/commands.md", "Released text.") || !has("content/docs/commands.de.md", "Befehle") || !has("data/docs.json", `"version":"1.10.0"`) {
		t.Error("not the latest release's docs")
	}
	if exists("mcp.md") {
		t.Error("unreleased page published")
	}
	if exists("3.9") || exists("gone.md") {
		t.Error("stale pages kept")
	}
	if !has("content/docs/_index.md", "keep") || !has("content/docs/_index.de.md", "keep") {
		t.Error("index pages lost")
	}

	if err := run(repo, site, true); err != nil {
		t.Fatal(err)
	}
	if !has("content/docs/commands.md", "Unreleased text.") || !exists("mcp.md") || !has("data/docs.json", `"version":"main"`) {
		t.Error("-worktree did not use the working tree")
	}
}

func TestRenderTranslation(t *testing.T) {
	body := "<!-- description: Schritt für Schritt -->\n# Erste Schritte\n\nSiehe [Befehle](../commands/) und [mehr](commands.md) und [mcp](mcp.md).\n"
	out := render("getting-started", body, "v3.0.0", "de")
	for _, want := range []string{`title: "Erste Schritte"`, `description: "Schritt für Schritt"`, "](/de/docs/commands/)", "](/docs/mcp/)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<!--") {
		t.Error("description comment left in the page")
	}
}
