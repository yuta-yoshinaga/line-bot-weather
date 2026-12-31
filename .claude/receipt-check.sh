#!/usr/bin/env bash
# Checks for work received from a delegate. `dele-receipt` runs this instead of
# its built-in Go commands and shows only the last 10 lines when it fails, so
# the names of the failed checks and their first errors are printed last.
# Usage: .claude/receipt-check.sh [auto|full|quick]
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
mode=${1:-auto}
base=${RECEIPT_BASE:-origin/develop}
export GOFLAGS="${GOFLAGS:--p=2}"
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

format() {
  local files
  files=$(goimports -local github.com/yuta-yoshinaga/line-bot-weather -l cmd internal 2>&1) || { echo "$files"; return 1; }
  [ -z "$files" ] || { echo "not formatted: $files"; return 1; }
}
hooks() {
  local t out rc=0
  for t in .claude/hooks/*.test.sh .agents/hooks/*.test.sh; do
    # A hook test may print the word FAIL while passing, so report by exit code.
    out=$(bash "$t" 2>&1) || { echo "FAIL $t: $(grep -m1 -E '^ *FAIL' <<<"$out")"; rc=1; }
  done
  return "$rc"
}
check() { # check <name> <command...>
  local name=$1; shift
  "$@" >"$logs/$name.log" 2>&1 || touch "$logs/$name.failed"
}
worker_npm() { # worker_npm <npm script>
  if [ ! -d worker/node_modules ]; then
    echo 'worker/node_modules is missing; npm ci is required'
    return 1
  fi
  (cd worker && npm run "$1")
}

check format format
check vet go vet ./...
if [ "$mode" != quick ]; then
  # Two lanes: fast enough to wait for, light enough to share the machine.
  { check test go test ./...; check coverage bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$base"; check worker-check worker_npm check; check worker-typecheck worker_npm typecheck; check worker-coverage worker_npm coverage; } &
  { check lint golangci-lint run --allow-parallel-runners --concurrency 2 ./...; check smoke bash .github/scripts/smoke.sh; check hooks hooks; } &
  wait
fi

failed=0
for name in format vet test coverage worker-check worker-typecheck worker-coverage lint smoke hooks; do
  [ -e "$logs/$name.failed" ] || continue
  failed=1
  printf 'FAILED %s: ' "$name"
  { grep -m1 -E -- '--- FAIL|FAIL|\.go:[0-9]+|not formatted|smoke test:|npm ci is required|error TS|✖|×|ERROR:' "$logs/$name.log" || tail -n 1 "$logs/$name.log"; } | cut -c1-300
done
[ "$failed" -eq 0 ] && echo 'receipt check: ok'
exit "$failed"
