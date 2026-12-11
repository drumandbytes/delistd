#!/usr/bin/env bash
# Writes site/content/changelog.md from CHANGELOG.md. The page is generated, not committed.
set -euo pipefail
cd "$(dirname "$0")/.."
{
  printf -- '---\ntitle: "Changelog"\ndescription: "What changed in each Delistd release."\n---\n\n'
  sed '1{/^# /d;}' CHANGELOG.md
} >site/content/changelog.md
