#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Builds the website and the web UI against fictional data, then runs the
# axe-core scan over both. usage: scripts/a11y/run.sh [chrome-binary]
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
mkdir "$work/fresh" # no config: the setup wizard
HOME="$work/home" "$work/delistd" serve -p 3999 >"$work/serve.log" 2>&1 & pids+=($!)
HOME="$work/fresh" "$work/delistd" serve -p 3997 >"$work/fresh.log" 2>&1 & pids+=($!)
for port in 4000 3999 3997; do
  for _ in $(seq 50); do curl -fs -o /dev/null "localhost:$port/" && break; sleep 0.2; done
done

site=http://localhost:4000 ui=http://localhost:3999 fresh=http://localhost:3997
node "$root/scripts/a11y/scan.mjs" "$chrome" \
  $site/ $site/brokers/ $site/guides/ $site/docs/ $site/docs/mcp/ $site/authorities/ $site/privacy/ $site/compare/ \
  $site/de/ $site/de/brokers/ $site/de/brokers/acxiom/ $site/ja/brokers/acxiom/ $site/ar/ $site/ar/brokers/ $site/ar/brokers/acxiom/ \
  $ui/ $ui/brokers $ui/send $ui/pipeline "$ui/pipeline?view=actions" $ui/history $ui/tasks $ui/settings $ui/automation \
  $ui/accounts $ui/accounts/facebook/email $ui/brokers/spokeo/email $ui/pipeline/responses/1 $fresh/setup $fresh/setup/profile
