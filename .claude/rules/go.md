---
paths: ["**/*.go"]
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
- Keep mocks in `*_mock.go` using `testify/mock` (see `internal/usecase/OpenWeatherMapRepository_mock.go`).

| Layer | Test path |
|-------|-----------|
| Entities | `internal/domain/*_test.go` |
| Use cases | `internal/usecase/*_test.go` |
| Controllers | `internal/adapter/controller/*_test.go` |
| Presenters | `internal/adapter/presenter/*_test.go` |
| External / DI | `internal/infrastructure/**/*_test.go` |

## Code Conventions

- Keep dependencies inward (`cmd/server` -> `internal/infrastructure` -> `internal/adapter` -> `internal/usecase` -> `internal/domain`).
- Add GoDoc comments in English on new or modified exported symbols: a full sentence that starts with the name and says what a caller needs. The linter only checks that they exist and start with the name.
- Remove confirmed dead code encountered during edits; check manually for interface or mock usage first.
