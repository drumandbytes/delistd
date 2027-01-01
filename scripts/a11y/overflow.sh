#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Builds the website and the web UI against fictional data, then runs the layout
# check (scripts/a11y/overflow.mjs) in every language
# (SHARD=1/2 for half of them). usage: scripts/a11y/overflow.sh [chrome-binary]
set -euo pipefail
export DELISTD_NO_BROWSER=1 # a real browser started with the HOME below would lose its logins
root=$(cd "$(dirname "$0")/../.." && pwd)
work=$(mktemp -d)
pids=()
trap 'kill "${pids[@]}" 2>/dev/null || true; rm -rf "$work"' EXIT

chrome=${1:-${CHROME:-$(command -v google-chrome || command -v chromium || echo "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")}}

DOCS_WORKTREE=1 "$root/site/build.sh" -d "$work/site" >/dev/null
(cd "$root" && go build -o "$work/delistd" ./cmd/delistd && go run ./scripts/a11y/seed "$work/home")
(cd "$root/scripts/a11y" && npm ci --silent)

python3 -m http.server 4000 --directory "$work/site" >/dev/null 2>&1 & pids+=($!)
# a second home with two profiles (the nav gains the switcher) that sends by hand, and an empty one for the setup wizard
cp -R "$work/home" "$work/two"
mkdir "$work/fresh"
HOME="$work/two" "$work/delistd" profile add --id spouse --first-name Alexandra --last-name Longname-Example --email alex@example.com --country LV >/dev/null
HOME="$work/two" "$work/delistd" config set options.send_mode manual >/dev/null
HOME="$work/home" "$work/delistd" serve -p 3999 >"$work/serve.log" 2>&1 & pids+=($!)
HOME="$work/two" "$work/delistd" serve -p 3998 >"$work/two.log" 2>&1 & pids+=($!)
HOME="$work/fresh" "$work/delistd" serve -p 3997 >"$work/fresh.log" 2>&1 & pids+=($!)
for port in 4000 3999 3998 3997; do
  for _ in $(seq 50); do curl -fs -o /dev/null "localhost:$port/" && break; sleep 0.2; done
done

node "$root/scripts/a11y/overflow.mjs" "$chrome" http://localhost:4000 http://localhost:3999 http://localhost:3998 http://localhost:3997
