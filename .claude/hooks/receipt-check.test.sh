#!/usr/bin/env bash
# Self-test for .claude/receipt-check.sh with stub tools in a throwaway copy.
set -uo pipefail
CHECK="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/receipt-check.sh"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin" "$TMP/repo/.claude/hooks" "$TMP/repo/.agents/hooks" "$TMP/repo/worker/node_modules"
cp "$CHECK" "$TMP/repo/.claude/receipt-check.sh"
export CALLS="$TMP/calls"
stub() { # stub <file> <name>; fails when FAIL_ON is its name
  printf '#!/usr/bin/env bash\nname=%s\n[ "$name" = npm ] && name="npm-$2"\necho "$name" >> "$CALLS"\nif [ "${FAIL_ON:-}" = "$name" ]; then seq 1 40; echo "ERROR: reason for $name"; seq 1 40; exit 1; fi\n' "$2" > "$1"
  chmod +x "$1"
}
stub "$TMP/bin/npm" npm
stub "$TMP/repo/.claude/hooks/a.test.sh" hook
stub "$TMP/repo/.agents/hooks/b.test.sh" hook2
export PATH="$TMP/bin:$PATH"
fail=0
expect() { if [ "$2" = "$3" ]; then echo "  ok    $1"; else echo "  FAIL  $1: expected '$3', got '$2'"; fail=1; fi; }
run() { : > "$CALLS"; OUT=$(cd / && "$TMP/repo/.claude/receipt-check.sh" "$@" 2>&1); RC=$?; }

echo 'receipt-check:'
run full
expect 'full runs hooks and all Worker checks' "$(sort "$CALLS" | paste -sd' ' -)" 'hook hook2 npm-check npm-coverage npm-typecheck'
expect 'success' "$RC $OUT" '0 receipt check: ok'
run quick
expect 'quick runs only check and typecheck' "$(sort "$CALLS" | paste -sd' ' -)" 'npm-check npm-typecheck'
for name in hook hook2 npm-check npm-typecheck npm-coverage; do
  FAIL_ON=$name run full
  expect "$name failure fails the receipt" "$RC" 1
  expect "$name failure is explained" "$(grep -c "reason for $name\|FAIL .*test.sh" <<<"$OUT")" 1
done
rm -rf "$TMP/repo/worker/node_modules"
run full
expect 'missing worker dependencies fail with npm ci guidance' "$RC ${OUT%%$'\n'*}" '1 FAILED worker-check: worker/node_modules is missing; npm ci is required'
expect 'missing dependencies are reported for every Worker check' "$(grep -c '^FAILED worker-' <<<"$OUT")" 3
exit "$fail"
