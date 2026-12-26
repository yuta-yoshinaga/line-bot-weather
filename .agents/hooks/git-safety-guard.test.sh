#!/usr/bin/env bash
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GUARD="${SCRIPT_DIR}/git-safety-guard.sh"

failures=0

run_case() {
  local expected="$1"
  local cmd="$2"
  local label="$3"
  local payload output decision

  payload=$(jq -nc --arg cmd "$cmd" '{toolCall:{name:"run_command",args:{CommandLine:$cmd}}}')
  output=$(printf '%s' "$payload" | bash "$GUARD")
  decision=$(printf '%s' "$output" | jq -r '.decision // ""')

  if [ "$decision" != "$expected" ]; then
    echo "FAIL: ${label} (cmd='${cmd}'): expected='${expected}', got='${decision}', output='${output}'" >&2
    failures=$((failures + 1))
  else
    echo "PASS: ${label}"
  fi
}

run_raw_case() {
  local expected="$1"
  local payload="$2"
  local label="$3"
  local output decision

  output=$(printf '%s' "$payload" | bash "$GUARD")
  decision=$(printf '%s' "$output" | jq -r '.decision // ""')

  if [ "$decision" != "$expected" ]; then
    echo "FAIL: ${label}: expected='${expected}', got='${decision}', output='${output}'" >&2
    failures=$((failures + 1))
  else
    echo "PASS: ${label}"
  fi
}

# Denied commands
run_case "deny" 'git commit -m "test"' "deny git commit"
run_case "deny" 'git reset --hard HEAD' "deny git reset"
run_case "deny" 'git restore README.md' "deny git restore"
run_case "deny" 'git stash' "deny git stash"
run_case "deny" 'git push origin develop' "deny git push"
run_case "deny" 'git checkout -- README.md' "deny git checkout -- file"
run_case "deny" 'git checkout .' "deny git checkout ."
run_case "deny" 'git checkout HEAD README.md' "deny git checkout HEAD file"

# Denied chained / wrapped / optioned commands
run_case "deny" 'cd x && git push' "deny chained cd && git push"
run_case "deny" 'echo ok; git commit -m "msg"' "deny chained ; git commit"
run_case "deny" 'true || git reset' "deny chained || git reset"
run_case "deny" 'git status | git stash' "deny piped git stash"
run_case "deny" 'git -C subdir push origin develop' "deny git -C push"
run_case "deny" 'sudo git commit -m "msg"' "deny sudo git commit"

# Allowed commands
run_case "allow" 'git status' "allow git status"
run_case "allow" 'git diff' "allow git diff"
run_case "allow" 'git checkout -b feature/example' "allow git checkout -b"
run_case "allow" 'go test ./...' "allow non-git go test"
run_case "allow" 'ls -la' "allow non-git ls"
run_case "allow" 'echo "git push"' "allow echo containing git push"

# Input shape edge cases
run_raw_case "deny" '{"toolCall":{"name":"run_command","args":{"commandLine":"git push"}}}' "deny camelCase commandLine"
run_raw_case "deny" '{"toolCall":{"name":"run_command","args":{"command_line":"git push"}}}' "deny snake_case command_line"
run_raw_case "allow" '{"toolCall":{"name":"read_file","args":{"CommandLine":"git push"}}}' "allow non-run_command tool"
run_raw_case "allow" '' "allow empty stdin"
run_raw_case "allow" '{invalid json' "allow invalid json"

if [ "$failures" -ne 0 ]; then
  echo "Total failures: ${failures}" >&2
  exit 1
fi
echo "All git-safety-guard tests passed."
