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
case " $* " in *' --allow-serial-runners '*) ;; *) echo 'parallel golangci-lint is running'; exit 3 ;; esac
printf '%s\n' "${LINT_OUTPUT:-lint ok}"
exit "${LINT_RC:-0}"
SH
cat >"$BIN/go" <<'SH'
#!/usr/bin/env bash
printf 'go called\n' >>"$CALL_LOG"
if [ "${GO_RC:-0}" -ne 0 ]; then printf '%s\n' "${GO_OUTPUT:-test failed}"; exit "$GO_RC"; fi
exec "$REAL_GO" "$@"
SH
chmod +x "$BIN/golangci-lint" "$BIN/go"
export CALL_LOG="$TMP/calls"
REAL_GO=$(command -v go || true)
[ -n "$REAL_GO" ] || { echo 'FAIL real go is unavailable'; exit 1; }
export REAL_GO
JQ_BIN=$(dirname "$(command -v jq)")
export PATH="$BIN:$(dirname "$REAL_GO"):$JQ_BIN:$HOME/.local/bin:/usr/bin:/bin"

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
cat > go.mod <<'EOF'
module sample
go 1.20
EOF
cat > sample_test.go <<'EOF'
package sample
import "testing"
func TestSample(t *testing.T) {}
EOF
printf 'package sample\n' > sample.go
git add go.mod sample.go sample_test.go
LINT_RC=0 GO_RC=0 run 'both succeed' 'git commit -m x' pass 1 1
LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=0 run 'lint alone fails' 'git commit -m x' block 1 1
case_out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=0 bash "$HOOK")
printf '%s' "$case_out" | jq -e '.hookSpecificOutput.permissionDecisionReason | contains("golangci-lint failed") and contains("lint diagnosis")' >/dev/null || { echo 'FAIL lint reason is incomplete'; fail=1; }
LINT_RC=0 GO_RC=1 GO_OUTPUT='test diagnosis' run 'test alone fails' 'git commit -m x' block 1 1
case_out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env LINT_RC=1 LINT_OUTPUT='lint diagnosis' GO_RC=1 GO_OUTPUT='test diagnosis' bash "$HOOK")
printf '%s' "$case_out" | jq -e '.hookSpecificOutput.permissionDecisionReason | contains("golangci-lint failed") and contains("lint diagnosis") and contains("go test failed") and contains("test diagnosis") and contains("\n") and (contains("\\n") | not)' >/dev/null \
  && echo 'ok both failures include both outputs' || { echo "FAIL combined reason: $case_out"; fail=1; }

# The gate must run real Go against the staged snapshot, not the working tree.
rm -f sample.go sample_test.go go.mod
cat > go.mod <<'EOF'
module stagedsample
go 1.20
EOF
cat > sample_test.go <<'EOF'
package stagedsample
import "testing"
func TestSample(t *testing.T) { t.Fatal("staged failure") }
EOF
printf 'package stagedsample\n' > sample.go
git add go.mod sample.go sample_test.go
cat > sample_test.go <<'EOF'
package stagedsample
import "testing"
func TestSample(t *testing.T) {}
EOF
run 'staged broken test denies despite fixed worktree' 'git commit -m x' block 1 1

git add sample_test.go
cat > sample_test.go <<'EOF'
package stagedsample
import "testing"
func TestSample(t *testing.T) { t.Fatal("worktree failure") }
EOF
run 'staged good test passes despite broken worktree' 'git commit -m x' pass 1 1

git read-tree --empty
cat > sample_test.go <<'EOF'
package stagedsample
import "testing"
func TestSample(t *testing.T) { t.Fatal("staged failure") }
EOF
printf 'package stagedsample\n' > sample.go
git add go.mod sample.go sample_test.go
mkdir -p nested
cd nested || exit 1
run 'nested cwd still denies staged failure' 'git commit -m x' block 1 1
# Denying is not enough: a run from the wrong directory also fails, for want of
# a go.mod. The reason must be the staged test itself.
printf '%s' '{"tool_input":{"command":"git commit -m x"}}' | bash "$HOOK" | grep -q 'staged failure' \
  && echo 'ok nested cwd reports the staged test' || { echo 'FAIL nested cwd denied for another reason'; fail=1; }
cd .. || exit 1

# A PATH without golangci-lint must deny, still with valid JSON.
# Link only the tools the hook needs: a runner may ship its own go in /usr/bin.
isolated_bin() {
  mkdir "$1"
  local tool
  for tool in bash env git jq grep tail mktemp rm cat; do ln -s "$(command -v "$tool")" "$1/$tool"; done
}
isolated_bin "$TMP/no-lint"
ln -s "$BIN/go" "$TMP/no-lint/go"
out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env PATH="$TMP/no-lint" bash "$HOOK")
printf '%s' "$out" | jq -e '.hookSpecificOutput.permissionDecision == "deny" and (.hookSpecificOutput.permissionDecisionReason | contains("unavailable: golangci-lint."))' >/dev/null \
  && echo 'ok missing golangci-lint denies' || { echo 'FAIL missing golangci-lint was not denied'; fail=1; }

isolated_bin "$TMP/no-go"
ln -s "$BIN/golangci-lint" "$TMP/no-go/golangci-lint"
out=$(printf '%s' 'git commit -m x' | jq -Rs '{tool_input:{command:.}}' | env PATH="$TMP/no-go" bash "$HOOK")
printf '%s' "$out" | jq -e '.hookSpecificOutput.permissionDecision == "deny" and (.hookSpecificOutput.permissionDecisionReason | contains("unavailable: go."))' >/dev/null \
  && echo 'ok missing go denies' || { echo 'FAIL missing go was not denied'; fail=1; }

# A list longer than a pipe holds, with a match in its first line: grep -q would leave before git ends.
git read-tree --empty
mkdir long
(cd long && printf 'a%0100d.go\n' $(seq 3000) | xargs touch)
git add long
LINT_RC=1 GO_RC=1 run 'a long list of staged files does not hide Go files' 'git commit -m x' block 1 1

exit "$fail"
