#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh

set -uo pipefail
cd "$(dirname "$0")/.."

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal examples recordings)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

# go.mod sits next to node_modules, which can hold Go files, so the packages
# are named and never ./...
step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/... ./examples/...
step "go test" go test -count=1 ./cmd/... ./internal/... ./examples/...
step "pages are in sync" go run ./cmd/sync -check
step prettier pnpm exec prettier --check .
step "astro check" pnpm exec astro check
step build pnpm --silent run build
step "third-party loads" node scripts/check-dist.mjs
step "discovery" node scripts/check-seo.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
