#!/usr/bin/env bash
# Measure statement coverage for changed Go packages under internal/usecase/ and internal/adapter/.
set -uo pipefail
cd "$(dirname "$0")/../../../.." || exit 1
BASE="${1:-develop}"
THRESHOLD=80

if ! base_commit=$(git rev-parse --verify "${BASE}^{commit}" 2>/dev/null); then
  printf 'coverage-gate: cannot resolve base ref: %s\n' "$BASE" >&2
  exit 1
fi

changed=$( { git diff --name-only "$base_commit"...HEAD; git diff --name-only; git diff --cached --name-only; git ls-files --others --exclude-standard; } | sort -u | grep -v '^$' || true)
if [ -z "$changed" ]; then
  echo "no changes against $BASE -- nothing to measure."
  exit 0
fi

# Mock-only packages define interfaces and test doubles, so they are excluded from coverage.
pkgs=$(printf '%s\n' "$changed" | grep -E '^internal/(usecase|adapter)/.*\.go$' | grep -v '_test\.go$' | grep -v -E '^internal/(usecase/presenter|adapter/controller/usecase)/' | xargs -r -n1 dirname | sort -u || true)
live_pkgs=''
for p in $pkgs; do
  if find "$p" -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' -print -quit | grep -q .; then
    live_pkgs="${live_pkgs}${p}"$'\n'
  fi
done
pkgs=${live_pkgs%$'\n'}
echo '== Go statement coverage =='
if [ -z "$pkgs" ]; then
  echo '  (no in-scope Go packages changed)'
  exit 0
fi

fail=0
for p in $pkgs; do
  out=$(go test -cover "./$p" 2>&1)
  rc=$?
  line=$(printf '%s\n' "$out" | tail -1)
  pct=$(printf '%s' "$out" | sed -nE 's/.*coverage: ([0-9.]+)% of statements.*/\1/p' | tail -1)
  if [ "$rc" -ne 0 ] || [ -z "$pct" ]; then
    printf '  %-58s %s\n' "$p" "NO RESULT -- $line"
    fail=1
    continue
  fi
  verdict=OK
  awk -v a="$pct" -v b="$THRESHOLD" 'BEGIN{exit !(a+0 < b+0)}' && { verdict="UNDER ${THRESHOLD}%"; fail=1; }
  printf '  %-58s %6s%%  %s\n' "$p" "$pct" "$verdict"
done

if [ "$fail" -eq 0 ]; then
  echo "coverage-gate: PASS (every changed in-scope package at or above ${THRESHOLD}%)"
else
  echo "coverage-gate: FAIL -- add tests for the packages marked above."
fi
exit "$fail"
