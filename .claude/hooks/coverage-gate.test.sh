#!/usr/bin/env bash
set -uo pipefail
SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../skills/coverage-gate/scripts/coverage-gate.sh"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
OUT="$TMP/output"

if bash "$SCRIPT" definitely-missing-coverage-base >"$OUT" 2>&1; then
  echo 'FAIL unresolved base ref was accepted'
  exit 1
fi
if ! grep -q 'cannot resolve base ref: definitely-missing-coverage-base' "$OUT"; then
  echo 'FAIL unresolved base ref did not produce the expected error'
  cat "$OUT"
  exit 1
fi
echo 'coverage-gate: unresolved base ref is rejected'

REPO="$TMP/repo"
mkdir -p "$REPO/.claude/skills/coverage-gate/scripts" "$REPO/usecases/sample"
cp "$SCRIPT" "$REPO/.claude/skills/coverage-gate/scripts/coverage-gate.sh"
git -C "$REPO" init -q
git -C "$REPO" config user.email test@example.com
git -C "$REPO" config user.name test
cat >"$REPO/go.mod" <<'EOF'
module coveragefixture
go 1.20
EOF
cat >"$REPO/usecases/sample/sample.go" <<'EOF'
package sample
func Used() int { return 1 }
func Unused() int { return 2 }
EOF
cat >"$REPO/usecases/sample/sample_test.go" <<'EOF'
package sample
import "testing"
func TestUsed(t *testing.T) { if Used() != 1 { t.Fatal("bad") } }
EOF
git -C "$REPO" add .
git -C "$REPO" commit -qm baseline
BASE=$(git -C "$REPO" rev-parse HEAD)

rm "$REPO/usecases/sample/sample.go"
git -C "$REPO" add -u
if ! (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL deleted package should be skipped'; exit 1
fi
echo 'coverage-gate: deleted package is skipped'

cat >"$REPO/usecases/sample/sample.go" <<'EOF'
package sample
func Used() int { return 1 }
func Unused() int { return 2 }
func Added() int { return 3 }
EOF
git -C "$REPO" add usecases/sample/sample.go
if (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL coverage below 80% should fail'; exit 1
fi
echo 'coverage-gate: coverage below 80% fails'
cat >"$REPO/usecases/sample/sample_test.go" <<'EOF'
package sample
import "testing"
func TestUsed(t *testing.T) { if Used() != 1 { t.Fatal("bad") } }
func TestUnused(t *testing.T) { if Unused() != 2 { t.Fatal("bad") } }
func TestAdded(t *testing.T) { if Added() != 3 { t.Fatal("bad") } }
EOF
git -C "$REPO" add usecases/sample/sample_test.go
if ! (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL coverage at or above 80% should pass'; exit 1
fi
echo 'coverage-gate: coverage at or above 80% passes'
