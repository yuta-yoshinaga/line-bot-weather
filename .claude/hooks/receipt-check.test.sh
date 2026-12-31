#!/usr/bin/env bash
# Self-test for .claude/receipt-check.sh with stub tools in a throwaway copy.
set -uo pipefail
CHECK="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/receipt-check.sh"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin" "$TMP/repo/.claude/hooks" "$TMP/repo/.agents/hooks" "$TMP/repo/.github/scripts" "$TMP/repo/.claude/skills/coverage-gate/scripts" "$TMP/repo/worker/node_modules"
cp "$CHECK" "$TMP/repo/.claude/receipt-check.sh"
export CALLS="$TMP/calls"
stub() { # stub <file> <name>; fails when FAIL_ON is its name
  printf '#!/usr/bin/env bash\nname=%s\n[ "$name" = go ] && name="go-$1"\n[ "$name" = npm ] && name="npm-$2"\necho "$name" >> "$CALLS"\nif [ "${FAIL_ON:-}" = "$name" ]; then seq 1 40; echo "x.go:3: reason for $name"; seq 1 40; exit 1; fi\n' "$2" > "$1"
  chmod +x "$1"
}
stub "$TMP/bin/go" go
stub "$TMP/bin/golangci-lint" lint
stub "$TMP/bin/goimports" format
stub "$TMP/bin/npm" npm
stub "$TMP/repo/.github/scripts/smoke.sh" smoke
stub "$TMP/repo/.claude/skills/coverage-gate/scripts/coverage-gate.sh" coverage
stub "$TMP/repo/.claude/hooks/a.test.sh" hook
stub "$TMP/repo/.agents/hooks/b.test.sh" hook2
export PATH="$TMP/bin:$PATH"
fail=0
expect() { # expect <description> <got> <want>
  if [ "$2" = "$3" ]; then echo "  ok    $1"; else echo "  FAIL  $1: expected '$3', got '$2'"; fail=1; fi
}
run() { : > "$CALLS"; OUT=$(cd / && "$TMP/repo/.claude/receipt-check.sh" "$@" 2>&1); RC=$?; }

echo 'receipt-check:'
run auto
expect 'every check runs once' "$(sort "$CALLS" | paste -sd' ' -)" 'coverage format go-test go-vet hook hook2 lint npm-check npm-coverage npm-typecheck smoke'
expect 'success' "$RC $OUT" '0 receipt check: ok'
run quick
expect 'quick runs only the fast checks' "$(sort "$CALLS" | paste -sd' ' -)" 'format go-vet'
for name in format go-vet go-test coverage npm-check npm-typecheck npm-coverage lint smoke hook hook2; do
  FAIL_ON=$name run auto
  expect "$name failure fails the receipt" "$RC" 1
  expect "$name failure is explained in the last 10 lines" "$(tail -10 <<<"$OUT" | grep -c "reason for $name\|FAIL .*test.sh")" 1
done
rm -rf "$TMP/repo/worker/node_modules"
run auto
expect 'missing worker dependencies fail with npm ci guidance' "$RC ${OUT%%$'\n'*}" '1 FAILED worker-check: worker/node_modules is missing; npm ci is required'
expect 'missing worker dependencies are reported for every worker check' "$(grep -c '^FAILED worker-' <<<"$OUT")" 3
printf '#!/usr/bin/env bash\necho internal/a.go\n' > "$TMP/bin/goimports"
run quick
expect 'an unformatted file fails' "$RC $OUT" '1 FAILED format: not formatted: internal/a.go'
exit "$fail"
