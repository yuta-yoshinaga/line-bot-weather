#!/usr/bin/env bash
set -uo pipefail
SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../skills/coverage-gate/scripts/coverage-gate.sh"
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT

if bash "$SCRIPT" definitely-missing-coverage-base >"$TMP" 2>&1; then
  echo 'FAIL unresolved base ref was accepted'
  exit 1
fi
if ! grep -q 'cannot resolve base ref: definitely-missing-coverage-base' "$TMP"; then
  echo 'FAIL unresolved base ref did not produce the expected error'
  cat "$TMP"
  exit 1
fi
echo 'coverage-gate: unresolved base ref is rejected'
