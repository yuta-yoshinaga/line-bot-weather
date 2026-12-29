#!/usr/bin/env bash
# `git -C <worktree> commit` must get the same staged checks as `git commit`.
# Before 2026-12-27 it skipped the empty-index, conflict-marker, format, lint
# and test checks, because they matched only a leading `git commit`.
set -uo pipefail
HOOKS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
export HOME="${HOME:-/root}"

mkdir "$TMP/bin"
cat > "$TMP/bin/golangci-lint" <<'SH'
#!/usr/bin/env bash
echo "lint $(cat marker.txt 2>/dev/null)" >> "$CALL_LOG"
SH
cat > "$TMP/bin/go" <<'SH'
#!/usr/bin/env bash
echo "test $(cat marker.txt 2>/dev/null)" >> "$CALL_LOG"
echo "test diagnosis"
exit "${GO_RC:-0}"
SH
cat > "$TMP/bin/goimports" <<'SH'
#!/usr/bin/env bash
# Reports a difference for any file that contains UNFORMATTED.
if grep -q UNFORMATTED "${@: -1}"; then echo "diff"; fi
SH
chmod +x "$TMP/bin/"*
export PATH="$TMP/bin:$PATH" CALL_LOG="$TMP/calls"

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
  : > "$CALL_LOG"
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
calls() { # calls <description> <expected log, sorted>
  local got; got=$(sort "$CALL_LOG" | paste -sd, -)
  if [ "$got" = "$2" ]; then echo "  ok    $1"; else echo "  FAIL  $1: expected '$2', got '$got'"; fail=1; fi
}

echo 'worktree-commit:'
run commit-sanity block 'nothing is staged' 'empty index in the worktree' "git -C $TMP/tree commit -m x"
run commit-sanity pass '' 'amend may stage nothing' "git -C $TMP/tree commit --amend --no-edit"
run commit-sanity pass '' 'an unrelated repository is left alone' "git -C $TMP/other commit -m x"
run commit-sanity pass '' 'a directory that does not exist is left to git' "git -C $TMP/nowhere commit -m x"
run commit-sanity pass '' 'another git -C command' "git -C $TMP/tree status"
run commit-sanity pass '' 'commit only as an argument' "git -C $TMP/tree log --grep commit"
run commit-sanity pass '' 'commit-graph is another command' "git -C $TMP/tree commit-graph verify"

printf 'package a\n' > "$TMP/tree/a.go"
git -C "$TMP/tree" add a.go marker.txt
run commit-sanity pass '' 'good staged file' "git -C $TMP/tree commit -m x"
run commit-sanity pass '' 'from a subdirectory of the worktree' "git -C $TMP/tree/sub commit -m x"
run commit-sanity pass '' 'relative path' 'git -C ../tree commit -m x'
run commit-sanity block 'nothing is staged' 'plain commit still reads the session repository' 'git commit -m x'
run commit-sanity block 'nothing is staged' 'quoted path with a space' "git -C \"$TMP/with space\" commit -m x"
run commit-sanity block 'nothing is staged' 'single-quoted path' "git -C '$TMP/with space' commit -m x"
run go-format-guard block 'literal path' 'a variable cannot be checked' 'git -C $WT commit -m x'
run go-format-guard block 'literal path' 'a quoted variable cannot be checked' 'git -C "$WT/tree" commit -m x'
run go-format-guard block 'literal path' 'a tilde cannot be checked' 'git -C ~/tree commit -m x'
if [ -e "$TMP/pwned" ]; then echo '  FAIL  setup'; fail=1; fi
run go-format-guard block 'literal path' 'a command substitution is refused' "git -C \$(touch $TMP/pwned) commit -m x"
if [ -e "$TMP/pwned" ]; then echo '  FAIL  the hook ran a command from the path'; fail=1; else echo '  ok    and it is never run'; fi

run go-format-guard pass '' 'good staged Go file' "git -C $TMP/tree commit -m x"
run go-format-guard pass '' 'an unrelated repository is left alone' "git -C $TMP/other commit -m x"
run go-commit-gate pass '' 'good staged Go file' "git -C $TMP/tree commit -m x"
calls 'lint and tests ran on the staged worktree content' 'lint tree,test tree'
GO_RC=1 run go-commit-gate block 'test diagnosis' 'failing test' "git -C $TMP/tree/sub commit -m x"
run go-commit-gate pass '' 'an unrelated repository is left alone' "git -C $TMP/other commit -m x"
calls 'and nothing ran for it' ''
run go-commit-gate pass '' 'no Go file staged in the session repository' 'git commit -m x'
calls 'and nothing ran for that' ''
run go-commit-gate pass '' 'commit-graph' "git -C $TMP/tree commit-graph verify"
calls 'and nothing ran for commit-graph' ''

printf 'package a // UNFORMATTED\n' > "$TMP/tree/a.go"
git -C "$TMP/tree" add a.go
run go-format-guard block 'a.go' 'unformatted staged file' "git -C $TMP/tree commit -m x"
printf 'package a\n<<<<<<< HEAD\n' > "$TMP/tree/a.go"
git -C "$TMP/tree" add a.go
run commit-sanity block 'conflict markers' 'staged conflict marker' "git -C $TMP/tree commit -m x"

exit "$fail"
