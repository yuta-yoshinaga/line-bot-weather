---
globs: ["**/*.go"]
---

# Go Editing Rules

See [`CLAUDE.md`](../../CLAUDE.md) for commands, architecture, coverage targets, and git rules.

## Format & Lint

- Format modified files with `goimports -local github.com/yuta-yoshinaga/line-bot-weather -w <file>` (not `gofmt`; `./...` is unsupported).
- Resolve all `golangci-lint run ./...` findings before finishing.

## Test Style & Placement

- Write the failing test first (Red), implement the minimum to pass (Green), then refactor.
- Ship tests in the same change as implementation code.
- Do not access the network or environment variables; use `net/http/httptest` for HTTP calls.
- Assert non-nil pointers with `require.NotNil` (never `assert.NotEqual(t, nil, ptr)`).
- Keep mocks in `*Mock.go` using `testify/mock` (see `usecases/OpenWeatherMapRepositoryMock.go`).

| Layer | Test path |
|-------|-----------|
| Entities | `entities/*_test.go` |
| Use cases | `usecases/*_test.go` |
| Controllers | `interfaceadapters/controllers/*_test.go` |
| Presenters | `interfaceadapters/presenters/*_test.go` |
| External / DI | `frameworksanddrivers/*_test.go` |

## Code Conventions

- Keep dependencies inward (`main.go` -> `frameworksanddrivers` -> `interfaceadapters` -> `usecases` -> `entities`).
- Keep the existing `Contller` spelling in identifiers and filenames; do not rename it as a side effect.
- Add GoDoc comments on new or modified exported symbols.
- Remove confirmed dead code encountered during edits; check manually for interface or mock usage first.
