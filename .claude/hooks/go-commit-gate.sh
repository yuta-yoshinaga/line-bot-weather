#!/usr/bin/env bash
# PreToolUse(Bash): run Go lint and tests for commits that stage Go source.
set -uo pipefail
launch_dir=$PWD
hook_dir=${BASH_SOURCE[0]%/*}
hook_dir=$(cd "$hook_dir" && pwd)
source "$hook_dir/lib/commit_target.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
session_root=$PWD

payload=$(cat)
cmd=$(printf '%s' "$payload" | jq -r '.tool_input.command // ""')
resolve_commit_target "$cmd" "$launch_dir" "$session_root"
target_status=$?
if [ "$target_status" -eq 2 ]; then
  jq -nc --arg reason "$COMMIT_TARGET_ERROR" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$reason}}'
  exit 0
fi
if [ "$target_status" -ne 0 ]; then echo '{}'; exit 0; fi
cd "$COMMIT_TARGET" || { echo '{}'; exit 0; }

# No pipe into grep -q: it leaves at the first match, and pipefail turns the broken pipe of git into "no match".
staged=$(git diff --cached --name-only)
if ! grep -qE '(^|/)([^/]+\.go|go\.mod|go\.sum|\.golangci\.yml)$' <<<"$staged"; then
  echo '{}'
  exit 0
fi

missing=''
command -v golangci-lint >/dev/null 2>&1 || missing='golangci-lint'
command -v go >/dev/null 2>&1 || { [ -z "$missing" ] || missing="$missing and "; missing="${missing}go"; }
if [ -n "$missing" ]; then
  jq -nc --arg missing "$missing" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:("Blocked: required command(s) unavailable: " + $missing + ". Install golangci-lint from https://golangci-lint.run/welcome/install/ and install Go from https://go.dev/doc/install.")}}'
  exit 0
fi

tmp_dir=$(mktemp -d) || {
  jq -nc '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:"Blocked: could not create a temporary staged workspace."}}'
  exit 0
}
trap 'rm -rf "$tmp_dir"' EXIT
if ! git checkout-index -a --prefix="$tmp_dir/"; then
  jq -nc '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:"Blocked: could not write the staged index to a temporary workspace."}}'
  exit 0
fi
lint_out=$(mktemp)
test_out=$(mktemp)
trap 'rm -rf "$tmp_dir"; rm -f "$lint_out" "$test_out"' EXIT
# Wait for another golangci-lint instead of failing on its lock.
(cd "$tmp_dir" && golangci-lint run --allow-serial-runners ./...) >"$lint_out" 2>&1 &
lint_pid=$!
(cd "$tmp_dir" && go test ./...) >"$test_out" 2>&1 &
test_pid=$!
wait "$lint_pid"; lint_rc=$?
wait "$test_pid"; test_rc=$?

if [ "$lint_rc" -ne 0 ] || [ "$test_rc" -ne 0 ]; then
  reason=''
  if [ "$lint_rc" -ne 0 ]; then
    tail_text=$(tail -n 30 "$lint_out")
    reason="${reason}golangci-lint failed (exit ${lint_rc}):"$'\n'"${tail_text}"
  fi
  if [ "$test_rc" -ne 0 ]; then
    [ -z "$reason" ] || reason="${reason}"$'\n\n'
    tail_text=$(tail -n 30 "$test_out")
    reason="${reason}go test failed (exit ${test_rc}):"$'\n'"${tail_text}"
  fi
  jq -nc --arg msg "$reason" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$msg}}'
else
  echo '{}'
fi
