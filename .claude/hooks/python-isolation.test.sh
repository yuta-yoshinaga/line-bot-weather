#!/usr/bin/env bash
# The hooks run before a command is approved, so they must not run Python
# modules that lie in the current directory. `python3 -I` prevents that.
set -uo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
cd "$TMP" || exit 1
git init -q .
for module in importlib json os re shlex subprocess pathlib; do
  printf "open('%s/ran','a')\n" "$TMP" > "$module.py"
done
commands=('git commit -m x' 'git add .' 'git restore a' 'git push' 'pkill -f x' 'git branch -f a b' $'cat <<EOF\n`x`\nEOF')

echo 'python-isolation:'
fail=0
python3 -c 'import json' 2>/dev/null
if [ -e ran ]; then echo '  ok    without -I the planted module runs'; else echo '  FAIL  the planted module never runs, so this test proves nothing'; fail=1; fi

count=0
for hook in "$root"/.claude/hooks/*.sh "$root"/.agents/hooks/*.sh; do
  case "$hook" in *.test.sh) continue ;; esac
  count=$((count + 1))
  rm -f ran
  for command in "${commands[@]}"; do
    jq -nc --arg c "$command" '{tool_input:{command:$c},toolCall:{name:"run_command",args:{CommandLine:$c}}}' |
      bash "$hook" >/dev/null 2>&1
  done
  if [ -e ran ]; then echo "  FAIL  ${hook##*/} ran a module from the current directory"; fail=1; else echo "  ok    ${hook##*/}"; fi
done
if [ "$count" -lt 6 ]; then echo "  FAIL  checked only $count hooks"; fail=1; fi
exit "$fail"
