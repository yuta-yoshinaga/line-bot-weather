#!/usr/bin/env bash
# Checks delegated Worker changes. Usage: .claude/receipt-check.sh [auto|full|quick]
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
mode=${1:-auto}
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

hooks() {
  local t out rc=0
  for t in .claude/hooks/*.test.sh .agents/hooks/*.test.sh; do
    [ -e "$t" ] || continue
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

if [ "$mode" = quick ]; then
  check worker-check worker_npm check
  check worker-typecheck worker_npm typecheck
else
  { check hooks hooks; check worker-check worker_npm check; } &
  { check worker-typecheck worker_npm typecheck; check worker-coverage worker_npm coverage; } &
  wait
fi

failed=0
for name in hooks worker-check worker-typecheck worker-coverage; do
  [ -e "$logs/$name.failed" ] || continue
  failed=1
  printf 'FAILED %s: ' "$name"
  { grep -m1 -E 'FAIL .*test.sh|npm ci is required|error TS|✖|×|ERROR:' "$logs/$name.log" || tail -n 1 "$logs/$name.log"; } | cut -c1-300
done
[ "$failed" -eq 0 ] && echo 'receipt check: ok'
exit "$failed"
