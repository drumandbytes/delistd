#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Rebuild site/static/try from a fresh fictional account. Never touches ~/.delistd.
set -euo pipefail
export DELISTD_NO_BROWSER=1
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
port=8098
go build -o "$tmp/delistd" ./cmd/delistd
go run ./scripts/try-snapshot seed "$tmp/data"
"$tmp/delistd" --config "$tmp/data/config.yaml" serve --port "$port" >"$tmp/serve.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; rm -rf "$tmp"' EXIT
curl -fs --retry 20 --retry-connrefused --retry-delay 1 "http://127.0.0.1:$port/healthz" >/dev/null
go run ./scripts/try-snapshot capture "http://127.0.0.1:$port" site/static/try
