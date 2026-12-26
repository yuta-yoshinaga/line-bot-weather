#!/usr/bin/env bash
# PreToolUse(Bash) gate: refuse a `git commit` that would record nonsense.
#
# Reject commits that bypass staged-content checks, and catch staged content
# problems before they reach a branch.
#
#   1. Conflict markers in staged content can survive ordinary Go tests and
#      fail only later during a build or review.
#   2. A commit that stages nothing. `git commit` on an empty index (or after a
#      `git add` that silently matched no paths) produces a commit whose
#      `git show --stat` is zero lines, which then gets pushed and reported as
#      shipped work.
#
# Only `<<<<<<<` and `>>>>>>>` are matched, never `=======`: a row of equals signs
# is a legitimate Markdown heading underline. Both markers
# matched here must be followed by whitespace (git writes `<<<<<<< HEAD`), so a
# line of angle brackets in prose or a shell heredoc does not trip it either.
#
# Reads the hook payload on stdin, writes a hook decision object on stdout.
#
# Decision shape: this guard denies ONE tool call, so it emits
# hookSpecificOutput.permissionDecision = "deny". It must never emit
# {"continue": false}, which is the kill switch: that ends the whole turn, and
# its stopReason is documented as "Not shown to Claude" -- so the agent is
# stopped without ever learning why, and the Stop hook does not run either.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1

payload=$(cat)
cmd=$(printf '%s' "$payload" | jq -r '.tool_input.command // ""')

case "$cmd" in
  git\ commit*) ;;
  *) echo '{}'; exit 0 ;;
esac

# Index-based checks are bypassed by commit options that add files implicitly,
# and by path-limited commits. Parse only the first shell command's arguments.
unsafe_commit_args=0
if command -v python3 >/dev/null 2>&1 && [[ "$cmd" != *'<<'* ]]; then
  parsed=$(python3 - "$cmd" <<'PY'
import shlex, subprocess, sys

command = sys.argv[1]
try:
    # Newlines are separators only outside quotes, so a multi-line message stays
    # one token. Comment handling is off because it would swallow the newline.
    lex = shlex.shlex(command, posix=True, punctuation_chars=';&|\n')
    lex.whitespace = ' \t\r'
    lex.commenters = ''
    lex.whitespace_split = True
    tokens = list(lex)
    first = []
    for token in tokens:
        if token and set(token) <= set(';&|\n'):
            break
        first.append(token)
    if len(first) < 2 or first[:2] != ['git', 'commit']:
        sys.exit(0)
    args = first[2:]
except Exception:
    sys.exit(0)

value_options = {'-m', '-F', '-C', '-c', '-t', '--message', '--file', '--author',
                 '--date', '--reuse-message', '--reedit-message', '--template',
                 '--fixup', '--squash', '--trailer', '--cleanup'}
unsafe = False
paths = []
after_separator = False
i = 0
while i < len(args):
    arg = args[i]
    if after_separator:
        unsafe = True
        i += 1
        continue
    if arg == '--':
        after_separator = True
        i += 1
        continue
    if arg in value_options:
        i += 2
        continue
    if any(arg.startswith(opt + '=') for opt in value_options if opt.startswith('--')):
        i += 1
        continue
    if arg.startswith('-') and arg != '-':
        if arg.startswith('--'):
            if arg in ('--all', '--include', '--only', '--patch'):
                unsafe = True
        else:
            flags = arg[1:]
            # A short value-taking option consumes the rest of its token or
            # the next argument, so its text cannot be a path or a flag.
            value_positions = [(flags.index(flag), flag) for flag in 'mFCct' if flag in flags]
            value_position, value_short = min(value_positions) if value_positions else (len(flags), None)
            if any(flag in flags[:value_position] for flag in 'aip'):
                unsafe = True
            if value_short:
                i += 1
                if value_position == len(flags) - 1:
                    i += 1
                continue
            if any(flag in flags for flag in 'aip'):
                unsafe = True
        i += 1
        continue
    paths.append(arg)
    i += 1

if paths:
    for path in paths:
        result = subprocess.run(['git', 'ls-files', '--error-unmatch', '--', path],
                                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        if result.returncode == 0:
            unsafe = True
            break
if unsafe:
    print('deny')
PY
)
  [ "$parsed" = deny ] && unsafe_commit_args=1
fi

if [ "$unsafe_commit_args" -eq 1 ]; then
  jq -nc '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:"Blocked: this commit option or path bypasses staged-index checks. Add the target with git add, then run git commit by itself."}}'
  exit 0
fi

# `--amend` legitimately stages nothing when only the message is being rewritten,
# and `--allow-empty` is an explicit request for the thing this guard blocks.
allows_empty=0
case "$cmd" in
  *--amend*|*--allow-empty*) allows_empty=1 ;;
esac

if [ -z "$(git diff --cached --name-only)" ] && [ "$allows_empty" -eq 0 ]; then
  jq -nc '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: ("Blocked: nothing is staged, so this commit would record zero changes. " +
                 "Check `git status` -- a `git add` that matched no paths is silent. " +
                 "Pass --allow-empty if an empty commit really is what you want.")
    }
  }'
  exit 0
fi

# Walk the staged diff, tracking the current +++ header so a hit can be named.
conflicted=$(git -c core.quotePath=false -c diff.noprefix=false -c diff.mnemonicPrefix=false diff --cached --no-ext-diff --no-color --src-prefix=a/ --dst-prefix=b/ -U0 | awk '
  /^\+\+\+ b\// { file = substr($0, 7); next }
  /^\+(<<<<<<<|>>>>>>>)[ \t]/ { if (!(file in seen)) { seen[file] = 1; print file } }
')

if [ -n "$conflicted" ]; then
  jq -nc --arg files "$conflicted" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: ("Blocked: staged content contains merge conflict markers. Go tests do not " +
                 "reliably detect these markers. Resolve them in:\n" + $files)
    }
  }'
  exit 0
fi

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
