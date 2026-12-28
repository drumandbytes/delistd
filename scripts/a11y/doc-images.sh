#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Regenerates the light/dark screenshots in docs/images and .github/images
# (and the per-language hero and wizard cards in site/static/img) as WebP,
# against fictional seed data. Needs cwebp. usage: scripts/a11y/doc-images.sh [chrome-binary]
set -euo pipefail
export DELISTD_NO_BROWSER=1 # a real browser started with the HOME below would lose its logins
root=$(cd "$(dirname "$0")/../.." && pwd)
work=$(mktemp -d)
pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true; rm -rf "$work"' EXIT

chrome=${1:-${CHROME:-$(command -v google-chrome || command -v chromium || echo "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")}}

(cd "$root" && go build -o "$work/delistd" ./cmd/delistd && go run ./scripts/a11y/seed "$work/seeded")
mkdir -p "$work/empty"
(cd "$root/scripts/a11y" && npm ci --silent)

# seeded home for the dashboard and Automation page, empty home for the setup wizard
HOME="$work/seeded" "$work/delistd" serve -p 3997 >"$work/seeded.log" 2>&1 & pids+=($!)
HOME="$work/empty" "$work/delistd" serve -p 3998 >"$work/empty.log" 2>&1 & pids+=($!)
for port in 3997 3998; do
  for _ in $(seq 50); do curl -fs -o /dev/null "localhost:$port/setup" && break; sleep 0.2; done
done

mkdir -p "$work/png"
node "$root/scripts/a11y/capture-docs.mjs" "$chrome" "$root" http://localhost:3997 http://localhost:3998 "$work/png"

# README shots stay at full 2x; the hero is shown at ~1100px and the wizard cards at 420px, so they shrink
webp() { # <dir under png/> <resize width, 0 = keep>
  mkdir -p "$root/$1"
  for f in "$work/png/$1"/*.png; do
    if [ "$2" = 0 ]; then cwebp -quiet -q 82 "$f" -o "$root/$1/$(basename "${f%.png}").webp"
    else cwebp -quiet -q 82 -resize "$2" 0 "$f" -o "$root/$1/$(basename "${f%.png}").webp"; fi
  done
}
webp .github/images 0
webp docs/images 840
webp site/static/img 1600
