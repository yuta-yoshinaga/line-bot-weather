#!/usr/bin/env bash
# `git -C <worktree> commit` must get the same staged checks as `git commit`.
# Before 2026-12-27 it skipped the empty-index and conflict-marker checks,
# because they matched only a leading `git commit`.
set -uo pipefail
HOOKS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
export HOME="${HOME:-/root}"

new_repo() {
  git init -q "$1"
  git -C "$1" config user.email test@example.com
  git -C "$1" config user.name test
  echo "$2" > "$1/marker.txt"
  git -C "$1" add marker.txt
  git -C "$1" commit -qm init
}
new_repo "$TMP/main" main
new_repo "$TMP/other" other
git -C "$TMP/main" worktree add -q "$TMP/tree" -b tree
git -C "$TMP/main" worktree add -q "$TMP/with space" -b space
echo tree > "$TMP/tree/marker.txt"
mkdir "$TMP/tree/sub"
cd "$TMP/main" || exit 1   # the session stays here; nothing is ever staged in it

fail=0
decide() { # decide <hook> <command>; sets OUT and prints block|pass
  OUT=$(printf '%s' "$2" | jq -Rs '{tool_input:{command:.}}' | bash "$HOOKS/$1.sh")
  if ! printf '%s' "$OUT" | jq -e . >/dev/null 2>&1; then DECISION="invalid JSON"; return; fi
  DECISION=pass
  printf '%s' "$OUT" | jq -e '.hookSpecificOutput.permissionDecision == "deny"' >/dev/null 2>&1 && DECISION=block
}
run() { # run <hook> <block|pass> <text the reason must contain> <description> <command>
  decide "$1" "$5"
  if [ "$DECISION" = "$2" ] && { [ -z "$3" ] || printf '%s' "$OUT" | grep -qF -- "$3"; }; then
    echo "  ok    $1: $4 ($2)"
  else
    echo "  FAIL  $1: $4: expected $2 '$3', got $DECISION -- $OUT"; fail=1
  fi
}

echo 'worktree-commit:'
run commit-sanity block 'nothing is staged' 'empty index in the worktree' "git -C $TMP/tree commit -m x"
run commit-sanity pass '' 'amend may stage nothing' "git -C $TMP/tree commit --amend --no-edit"
run commit-sanity pass '' 'an unrelated repository is left alone' "git -C $TMP/other commit -m x"
run commit-sanity pass '' 'a directory that does not exist is left to git' "git -C $TMP/nowhere commit -m x"
run commit-sanity pass '' 'another git -C command' "git -C $TMP/tree status"
run commit-sanity pass '' 'commit only as an argument' "git -C $TMP/tree log --grep commit"
run commit-sanity pass '' 'commit-graph is another command' "git -C $TMP/tree commit-graph verify"

git -C "$TMP/tree" add marker.txt
run commit-sanity pass '' 'good staged file' "git -C $TMP/tree commit -m x"
run commit-sanity pass '' 'from a subdirectory of the worktree' "git -C $TMP/tree/sub commit -m x"
run commit-sanity pass '' 'relative path' 'git -C ../tree commit -m x'
run commit-sanity block 'nothing is staged' 'plain commit still reads the session repository' 'git commit -m x'
run commit-sanity block 'nothing is staged' 'quoted path with a space' "git -C \"$TMP/with space\" commit -m x"
run commit-sanity block 'nothing is staged' 'single-quoted path' "git -C '$TMP/with space' commit -m x"
decide commit-sanity "git -C \$(touch $TMP/pwned) commit -m x"
if [ -e "$TMP/pwned" ]; then echo '  FAIL  the hook ran a command from the path'; fail=1; else echo '  ok    a command in the path is never run'; fi

printf 'a\n<<<<<<< HEAD\n' > "$TMP/tree/a.txt"
git -C "$TMP/tree" add a.txt
run commit-sanity block 'conflict markers' 'staged conflict marker' "git -C $TMP/tree commit -m x"

exit "$fail"
