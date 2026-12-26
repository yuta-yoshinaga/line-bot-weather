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
mkdir -p "$REPO/.claude/skills/coverage-gate/scripts" "$REPO/internal/usecase/sample"
cp "$SCRIPT" "$REPO/.claude/skills/coverage-gate/scripts/coverage-gate.sh"
git -C "$REPO" init -q
git -C "$REPO" config user.email test@example.com
git -C "$REPO" config user.name test
cat >"$REPO/go.mod" <<'EOF'
module coveragefixture
go 1.20
EOF
cat >"$REPO/internal/usecase/sample/sample.go" <<'EOF'
package sample
func Used() int { return 1 }
func Unused() int { return 2 }
EOF
cat >"$REPO/internal/usecase/sample/sample_test.go" <<'EOF'
package sample
import "testing"
func TestUsed(t *testing.T) { if Used() != 1 { t.Fatal("bad") } }
EOF
git -C "$REPO" add .
git -C "$REPO" commit -qm baseline
BASE=$(git -C "$REPO" rev-parse HEAD)

rm "$REPO/internal/usecase/sample/sample.go"
git -C "$REPO" add -u
if ! (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL deleted package should be skipped'; exit 1
fi
echo 'coverage-gate: deleted package is skipped'

cat >"$REPO/internal/usecase/sample/sample.go" <<'EOF'
package sample
func Used() int { return 1 }
func Unused() int { return 2 }
func Added() int { return 3 }
EOF
git -C "$REPO" add internal/usecase/sample/sample.go
if (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL coverage below 80% should fail'; exit 1
fi
echo 'coverage-gate: coverage below 80% fails'
cat >"$REPO/internal/usecase/sample/sample_test.go" <<'EOF'
package sample
import "testing"
func TestUsed(t *testing.T) { if Used() != 1 { t.Fatal("bad") } }
func TestUnused(t *testing.T) { if Unused() != 2 { t.Fatal("bad") } }
func TestAdded(t *testing.T) { if Added() != 3 { t.Fatal("bad") } }
EOF
git -C "$REPO" add internal/usecase/sample/sample_test.go
if ! (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE"); then
  echo 'FAIL coverage at or above 80% should pass'; exit 1
fi
echo 'coverage-gate: coverage at or above 80% passes'

# Start the added cases from a clean snapshot so they exercise only their own paths.
git -C "$REPO" add .
git -C "$REPO" commit -qm 'coverage-gate fixture baseline'
BASE=$(git -C "$REPO" rev-parse HEAD)

mkdir -p "$REPO/internal/usecase/presenter" "$REPO/internal/adapter/controller/usecase"
cat >"$REPO/internal/usecase/presenter/mock.go" <<'EOF'
package presenter
func Mock() {}
EOF
cat >"$REPO/internal/adapter/controller/usecase/mock.go" <<'EOF'
package usecase
func Mock() {}
EOF
if ! (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE") >"$OUT" 2>&1; then
  echo 'FAIL excluded mock-only paths should not be measured'; cat "$OUT"; exit 1
fi
if ! grep -q '(no in-scope Go packages changed)' "$OUT"; then
  echo 'FAIL excluded paths did not produce the no in-scope message'; cat "$OUT"; exit 1
fi
echo 'coverage-gate: excluded mock-only paths are outside measurement'

mkdir -p "$REPO/internal/usecase/without_tests"
cat >"$REPO/internal/usecase/without_tests/without_tests.go" <<'EOF'
package without_tests
func Used() int { return 1 }
EOF
if (cd "$REPO" && bash .claude/skills/coverage-gate/scripts/coverage-gate.sh "$BASE") >"$OUT" 2>&1; then
  echo 'FAIL in-scope package without tests should fail'; exit 1
fi
echo 'coverage-gate: in-scope package without tests fails'
