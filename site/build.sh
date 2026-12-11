#!/usr/bin/env bash
# Build the docs site locally. CI does the same steps in pages.yml.
#   hugo:  go run github.com/gohugoio/hugo@latest   (or install it)
set -euo pipefail
cd "$(dirname "$0")/.."

go run ./cmd/delistd guides --output site/data
# Versioned docs need the release tags: git fetch --tags if a snapshot is missing.
go run ./scripts/docs-versions
mkdir -p site/data
cp data/authorities.yaml site/data/authorities.yaml
cp data/social.yaml site/data/social.yaml
# CHANGELOG.md is the source; the page is built from it.
{ printf -- '---\ntitle: "Changelog"\ndescription: "What changed in each Delistd release."\n---\n\n'; tail -n +3 CHANGELOG.md; } > site/content/changelog.md

cd site
if command -v hugo >/dev/null 2>&1; then
  hugo --minify "$@"
else
  go run github.com/gohugoio/hugo@latest --minify "$@"
fi
echo "built site/public/"
