#!/usr/bin/env bash
set -uo pipefail
HOOK="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/go-commit-gate.sh"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
REPO="$TMP/repo"
BIN="$TMP/bin"
mkdir -p "$REPO" "$BIN"
git -C "$REPO" init -q
git -C "$REPO" config user.email test@example.com
git -C "$REPO" config user.name test

cat >"$BIN/golangci-lint" <<'SH'
#!/usr/bin/env bash
printf 'lint called\n' >>"$CALL_LOG"
printf '%s\n' "${LINT_OUTPUT:-lint ok}"
exit "${LINT_RC:-0}"
SH
cat >"$BIN/go" <<'SH'
#!/usr/bin/env bash
printf 'go called\n' >>"$CALL_LOG"
printf '%s\n' "${GO_OUTPUT:-test ok}"
exit "${GO_RC:-0}"
SH
chmod +x "$BIN/golangci-lint" "$BIN/go"
export CALL_LOG="$TMP/calls"
export PATH="$BIN:$HOME/.local/bin:/usr/bin:/bin"

fail=0
run() {
  local name=$1 command=$2 expected=$3 expect_lint=$4 expect_go=$5 out blocked=pass
  : >"$CALL_LOG"
  out=$(printf '%s' "$command" | jq -Rs '{tool_input:{command:.}}' | bash "$HOOK") || {
    echo "FAIL $name: hook exited nonzero"; fail=1; return
  }
  if ! printf '%s' "$out" | jq -e . >/dev/null 2>&1; then
    echo "FAIL $name: invalid JSON: $out"; fail=1; return
  fi
  printf '%s' "$out" | jq -e '.hookSpecificOutput.permissionDecision == "deny"' >/dev/null 2>&1 && blocked=block
  if [ "$blocked" != "$expected" ]; then echo "FAIL $name expected=$expected got=$blocked: $out"; fail=1; fi
  local lint_count go_count
  lint_count=$(grep -c '^lint called$' "$CALL_LOG" || true)
  go_count=$(grep -c '^go called$' "$CALL_LOG" || true)
  if [ "$lint_count" != "$expect_lint" ] || [ "$go_count" != "$expect_go" ]; then
    echo "FAIL $name calls lint=$lint_count go=$go_count"; fail=1
  else echo "ok $name"; fi
}

echo 'go-commit-gate:'
cd "$REPO"
printf 'plain\n' > note.txt
git add note.txt
run 'non-commit passes without tools' 'git status' pass 0 0
run 'non-Go staged files pass without tools' 'git commit -m x' pass 0 0

git read-tree --empty
printf 'package sample\n' > sample.go
git add sample.go
LINT_RC=0 GO_RC=0 run 'both succeed' 'git commit -m x' pass 1 1
LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=0 run 'lint alone fails' 'git commit -m x' block 1 1
case_out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=0 bash "$HOOK")
printf '%s' "$case_out" | jq -e '.hookSpecificOutput.permissionDecisionReason | contains("golangci-lint failed") and contains("lint diagnosis")' >/dev/null || { echo 'FAIL lint reason is incomplete'; fail=1; }
LINT_RC=0 GO_RC=1 GO_OUTPUT='test diagnosis' run 'test alone fails' 'git commit -m x' block 1 1
case_out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=1 GO_OUTPUT='test diagnosis' bash "$HOOK")
printf '%s' "$case_out" | jq -e '.hookSpecificOutput.permissionDecisionReason | contains("golangci-lint failed") and contains("lint diagnosis") and contains("go test failed") and contains("test diagnosis") and contains("\n") and (contains("\\n") | not)' >/dev/null \
  && echo 'ok both failures include both outputs' || { echo "FAIL combined reason: $case_out"; fail=1; }

# A PATH without golangci-lint must deny, still with valid JSON.
mkdir "$TMP/no-lint"
cp /usr/bin/jq /usr/bin/git /usr/bin/grep /usr/bin/tail /usr/bin/mktemp "$TMP/no-lint/" 2>/dev/null || true
out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env PATH="$TMP/no-lint:$HOME/.local/bin:/usr/bin:/bin" bash "$HOOK")
printf '%s' "$out" | jq -e '.hookSpecificOutput.permissionDecision == "deny" and (.hookSpecificOutput.permissionDecisionReason | contains("golangci-lint"))' >/dev/null \
  && echo 'ok missing golangci-lint denies' || { echo 'FAIL missing golangci-lint was not denied'; fail=1; }

exit "$fail"
