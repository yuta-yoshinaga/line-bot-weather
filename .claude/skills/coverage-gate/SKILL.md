---
name: coverage-gate
description: Measure statement coverage for changed Go packages in usecases/ and interfaceadapters/ against the 80% threshold. Use when finishing a change, before opening a PR, or when asked whether coverage is sufficient ("カバレッジ足りてる?").
allowed-tools: Read, Grep, Glob, Bash
argument-hint: "[base-ref]"
---

# Coverage Gate

Run the coverage check for changed Go packages before finishing a change:

```bash
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh          # compare with develop
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh master     # compare with another base ref
```

The default base ref is `develop`. A missing or unresolvable base ref is an error. The script
measures Go statement coverage for changed packages under `usecases/` and `interfaceadapters/`;
`entities/`, `frameworksanddrivers/`, and `main.go` are outside this gate. Packages must reach
80%. Test files alone do not create a source package measurement.

Coverage is measured with `go test -cover` for each affected package. A failed test command or
missing coverage result is reported as `NO RESULT` and returns a nonzero status.
