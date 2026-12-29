#!/usr/bin/env bash
# PreToolUse(Bash): reject a commit whose staged Go files are not formatted.
# It checks `git commit` and `git -C <worktree> commit`, like go-commit-gate.sh.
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

# Check the indexed Go blobs, not working-tree files: Bash edits and delegated
# edits may bypass PostToolUse formatting, while unstaged edits must not affect
# what this commit records.
unformatted=''
unverifiable=''
go_files=$(git diff --cached --name-only -- '*.go')
if [ -n "$go_files" ] && ! command -v goimports >/dev/null 2>&1; then
  jq -nc '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:"Blocked: staged Go files cannot be checked because goimports is not installed. Install it with `go install golang.org/x/tools/cmd/goimports@latest`."}}'
  exit 0
fi
tmp=$(mktemp --suffix=.go)
while IFS= read -r -d '' file; do
  [ -n "$file" ] || continue
  if ! git show ":$file" >"$tmp"; then
    continue
  fi
  if diff=$(goimports -local github.com/yuta-yoshinaga/line-bot-weather -srcdir "$(dirname "$file")" -d "$tmp" 2>&1); then
    :
  else
    unverifiable+="${file}"$'\n'
    continue
  fi
  if [ -n "$diff" ]; then
    unformatted+="${file}"$'\n'
  fi
done < <(git diff --cached --name-only -z -- '*.go')
rm -f "$tmp"

if [ -n "$unformatted" ] || [ -n "$unverifiable" ]; then
  files=${unformatted}${unverifiable}
  jq -nc --arg files "${files%$'\n'}" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: ("Blocked: staged Go files are not formatted or could not be verified by goimports with the repository local prefix:\n" + $files)
    }
  }'
  exit 0
fi

echo '{}'
