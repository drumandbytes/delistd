#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Build the docs site locally. CI does the same steps in pages.yml.
#   hugo:  go run github.com/gohugoio/hugo@latest   (or install it)
set -euo pipefail
cd "$(dirname "$0")/.."

go run ./cmd/delistd guides --output site/data
# The latest release's docs, read from its git tag. DOCS_WORKTREE=1 previews the unreleased ones.
go run ./scripts/site-docs ${DOCS_WORKTREE:+-worktree}
mkdir -p site/data
cp data/authorities.yaml site/data/authorities.yaml
cp data/social.yaml site/data/social.yaml
scripts/changelog-page.sh

cd site
if command -v hugo >/dev/null 2>&1; then
  hugo --minify "$@"
else
  go run github.com/gohugoio/hugo@latest --minify "$@"
fi
echo "built site/public/"
