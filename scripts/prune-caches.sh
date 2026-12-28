#!/usr/bin/env bash
# Copyright the Delistd contributors.
# SPDX-License-Identifier: MIT
# Deletes GitHub Actions caches nothing can use any more. Without --delete it only
# lists them. Needs gh, jq and GO_MOD_HASH, hashFiles('go.mod') on main.
#
#   closed PRs   only that PR could read them
#   Go           caches on main for another go.mod
#   CodeQL       it restores the newest overlay database per language, so all but
#                the newest two of each on main
set -euo pipefail
: "${GO_MOD_HASH:?set it to hashFiles('go.mod')}"
repo=${GITHUB_REPOSITORY:-drumandbytes/delistd}

# the caches first: a PR opened in between then counts as open
caches=$(gh api --paginate "repos/$repo/actions/caches?per_page=100" --jq '.actions_caches[]' | jq -s .)
open=$(gh api --paginate "repos/$repo/pulls?state=open&per_page=100" --jq '.[].number' | jq -s .)

stale=$(jq -r --argjson open "$open" --arg hash "$GO_MOD_HASH" '
  def main: map(select(.ref == "refs/heads/main"));
  (map(select(.ref | test("^refs/pull/[0-9]+/")) | select((.ref | split("/")[2] | tonumber) as $n | $open | index($n) | not))),
  (main | map(select((.key | test("^(setup-go|go-race)-")) and (.key | endswith($hash) | not)))),
  (main | map(select(.key | startswith("codeql-overlay-base-database-")))
    | group_by(.key | sub("-[0-9a-f]{40}-[0-9]+-[0-9]+$"; ""))
    | map(sort_by(.created_at) | reverse | .[2:]) | add // [])
  | .[] | [.id, .size_in_bytes, .ref, .key] | @tsv' <<<"$caches")

[ -n "$stale" ] || { echo "nothing to delete"; exit 0; }
awk -F'\t' '{ printf "%5.0f MB  %s  %s\n", $2 / 1e6, $3, $4; n++; s += $2 } END { printf "%d caches, %.2f GB\n", n, s / 1e9 }' <<<"$stale"
[ "${1:-}" = --delete ] || exit 0
while IFS=$'\t' read -r id _; do
  # GitHub may have evicted it since the list was read
  gh api -X DELETE "repos/$repo/actions/caches/$id" >/dev/null || echo "could not delete cache $id"
done <<<"$stale"
