# CLAUDE.md

LINE chatbot in Go that receives a location (Japanese prefecture name or current coordinates) and returns the current weather forecast from the OpenWeatherMap API. Deployed on Render with separate development and production environments. Module: `github.com/yuta-yoshinaga/line-bot-weather`.

## Requirements

| Tool | Version |
|------|---------|
| [Go](https://go.dev/) | 1.20 or later (`go.mod` declares `go 1.20`) |
| [golangci-lint](https://golangci-lint.run/) | v2.15.0 |
| `goimports` | any (`golang.org/x/tools/cmd/goimports`) |
| [jq](https://jqlang.github.io/jq/) | any (used by hooks) |
| [Python](https://www.python.org/) | 3.x (used by hooks) |

## Commands

```sh
# Build & run
go build ./...
set -a; . ./.env; set +a          # Export local env vars (.env is not loaded by the app)
go run .                          # Start HTTP server on :$PORT

# Test & coverage
go test ./...
go test -v -run ^TestWeatherInteractor_GetCurrentWeather$ ./usecases   # Single test
go test -coverprofile=coverage.out -covermode=set ./...                # Coverage profile

# Format & lint
goimports -local github.com/yuta-yoshinaga/line-bot-weather -w <file>  # Not gofmt; ./... is unsupported
golangci-lint run ./...

# Hook self-tests
for t in .claude/hooks/*.test.sh .agents/hooks/*.test.sh; do bash "$t" || echo "FAIL $t"; done
```

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `APPID` | OpenWeatherMap API key |
| `WEATHER_URL` | Base URL for the OpenWeatherMap API |
| `CHANNEL_SECRET` | LINE Messaging API channel secret |
| `CHANNEL_TOKEN` | LINE Messaging API channel access token |
| `PORT` | HTTP listen port |

The application does **not** load `.env` files — [`main.go`](main.go) reads only `os.Getenv`. [`.env.example`](.env.example) lists the API variables (`APPID`, `WEATHER_URL`, `CHANNEL_SECRET`, `CHANNEL_TOKEN`; also set `PORT` locally). Export `.env` manually with `set -a; . ./.env; set +a` before running. Tests must not use the network or environment variables.

## Architecture

Clean Architecture with strict inward dependency direction (never reverse it):

`main.go` -> `frameworksanddrivers` -> `interfaceadapters` -> `usecases` -> `entities`

- **`entities`**: Plain Go domain structs with no internal dependencies (`CurrentWeather`, `Weather`, `Main`, `Wind`, `Rain`, `Clouds`, `Coord`, `Sys`).
- **`usecases`**: Business logic (`WeatherInteractor`), input/output structs, repository/presenter interfaces, and `*Mock.go` mocks.
- **`interfaceadapters/controllers`**: HTTP and LINE handlers (`WeatherContller`, `WeatherLineContller`), interfaces, and `WeatherInteractorMock.go`.
- **`interfaceadapters/presenters`**: Formats weather output into reply text (`WeatherPresenter`).
- **`frameworksanddrivers`**: External API client (`OpenWeatherMapRepository`) and DI wiring (`FactoryMethod.go`).

- **DI**: [`frameworksanddrivers/FactoryMethod.go`](frameworksanddrivers/FactoryMethod.go) wires repository, presenter, interactor, and controllers.
- **HTTP entrypoints**: `/` (`GetWeather`) and `/callback` (`GetWeatherLine`) in [`main.go`](main.go).
- **Existing spelling**: `Contller` (`WeatherContller`, `WeatherLineContller`, and related files/methods) is intentional legacy naming — do not rename it opportunistically.

## Testing

- Follow **TDD (Red -> Green -> Refactor)**. Unit tests are mandatory and must ship in the same commit as the implementation.
- **Coverage**: Modified packages (`usecases`, `interfaceadapters`) must reach **80% or higher**, measured with the `coverage-gate` skill (`.claude/skills/coverage-gate/`).
- **No network or env vars in tests**: Fake external HTTP calls with `net/http/httptest`.
- **Mocks**: `testify/mock` implementations in `*Mock.go` (`usecases/OpenWeatherMapRepositoryMock.go`, `usecases/WeatherPresenterMock.go`, `interfaceadapters/controllers/WeatherInteractorMock.go`).
- **Nil checks**: Use `require.NotNil` — `assert.NotEqual(t, nil, ptr)` lets typed nil pointers pass.

## Hooks

| Hook | Behavior |
|------|----------|
| `commit-sanity` | Rejects empty commits, `git commit -a`/`--all` and path-limited commits, merge conflict markers, and staged Go files not formatted with `goimports` |
| `go-commit-gate` | Runs `golangci-lint` and `go test` against a temporary checkout of staged content when Go files are staged |
| `git-restore-guard` | Rejects `checkout` / `restore` commands that discard uncommitted changes |
| `proc-kill-guard` | Rejects self-killing process-pattern commands such as `pkill -f` |
| `unquoted-heredoc-backtick-guard` | Rejects backticks inside unquoted heredoc bodies |

Always run `git commit` standalone — **never** chain it with `git add` using `&&`. Hooks inspect only commands starting with `git commit` and check the index before execution.

## Git

- **PR target**: `develop`.
- **Releases**: Pushing to `master` triggers version bump, git tag, and GitHub Release ([`.github/workflows/release-tag.yml`](.github/workflows/release-tag.yml)).
- **Conventional Commits**: `<type>[optional scope]: <description>` using types `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`.
- **Merge policy**: Merge only when the user explicitly instructs it.

## CI

- Hook self-tests, lint (`golangci-lint`), `go test`, and CodeQL ([`.github/workflows/codeql-analysis.yml`](.github/workflows/codeql-analysis.yml)).

## Detailed Rules

- [`.claude/rules/go.md`](.claude/rules/go.md) -- Rules while editing `**/*.go`
- [`.agents/rules/`](.agents/rules/) -- Agent contract and Go rules (Japanese)
