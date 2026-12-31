# CLAUDE.md

LINE chatbot in Go that receives a location (Japanese prefecture or major city name, or current coordinates) and returns current weather or a forecast up to four days ahead with umbrella guidance from the OpenWeatherMap API. Runs on Cloudflare Workers, with the Go version on Render as the fallback; each has separate development and production environments. Module: `github.com/yuta-yoshinaga/line-bot-weather`.

## Cloudflare Worker

`worker/` is a TypeScript port of the Go bot. Since 2026-12-31 the LINE webhooks of both channels point to it: `line-bot-weather-dev` (development) and `line-bot-weather` (production), on the Workers free plan. The Go services on Render still run as the fallback; to go back, set the webhook to the Render `/callback` URL.

- From `worker/`: `npm ci`, `npm run check`, `npm run typecheck`, `npm test`, `npm run coverage`.
- Deploy by hand: `npx wrangler deploy --env=""` for development, `npx wrangler deploy --env production` for production. A push or merge does not deploy the Worker.
- Register secret values with `wrangler secret put` (`APPID`, `CHANNEL_SECRET`, `CHANNEL_TOKEN`), once for each environment.
- The Go version generated the expected values in `test/golden`; do not edit them by hand. Change replies or text understanding in both Go and the Worker.
- The free plan allows 10 ms of CPU time for each request, so keep regular expressions free of nested repetition and avoid walking whole tables.

## Requirements

| Tool | Version |
|------|---------|
| [Go](https://go.dev/) | the version in `go.mod`, or later |
| [golangci-lint](https://golangci-lint.run/) | v2.16.0 |
| `goimports` | any (`golang.org/x/tools/cmd/goimports`) |
| [jq](https://jqlang.github.io/jq/) | any (used by hooks) |
| [Python](https://www.python.org/) | 3.x (used by hooks) |

## Commands

```sh
# Build & run
go build ./...
go build -tags netgo -ldflags '-s -w' -o app ./cmd/server
set -a; . ./.env; set +a          # Export local env vars (.env is not loaded by the app)
go run ./cmd/server              # Start HTTP server on :$PORT

# Test & coverage
go test ./...
go test -v -run ^TestWeatherInteractor_GetWeather$ ./internal/usecase   # Single test
go test -coverprofile=coverage.out -covermode=set ./...                # Coverage profile

# Format & lint
goimports -local github.com/yuta-yoshinaga/line-bot-weather -w <file>  # Not gofmt; ./... is unsupported
golangci-lint run ./...

# Hook self-tests
for t in .claude/hooks/*.test.sh .agents/hooks/*.test.sh; do bash "$t" || echo "FAIL $t"; done
scripts/shared-hooks.sh check    # Compare the shared hooks with go_trumpcards (needs the network)

# Every local check at once, as `dele-receipt` runs it for delegated work
.claude/receipt-check.sh
```

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `APPID` | OpenWeatherMap API key |
| `WEATHER_URL` | Base URL for the OpenWeatherMap API |
| `CHANNEL_SECRET` | LINE Messaging API channel secret |
| `CHANNEL_TOKEN` | LINE Messaging API channel access token |
| `PORT` | HTTP listen port |

The application does **not** load `.env` files — [`cmd/server/main.go`](cmd/server/main.go) reads only `os.Getenv`. [`.env.example`](.env.example) lists the API variables (also set `PORT` locally). `APPID`, `WEATHER_URL`, and `PORT` are required; empty `CHANNEL_SECRET` or `CHANNEL_TOKEN` logs one warning and leaves weather endpoints available while LINE callbacks are disabled. SIGINT and SIGTERM trigger graceful shutdown, with a 25-second total deadline for HTTP requests and pending LINE work. Export `.env` manually with `set -a; . ./.env; set +a` before running. Tests must not use the network or environment variables. Run the local startup smoke check with `bash .github/scripts/smoke.sh`; it uses only a local fake weather API. After a deploy, run `bash .github/scripts/verify.sh dev` (or `prod`) to check the live endpoints; it sends nothing to LINE.

## Architecture

Clean Architecture with strict inward dependency direction (never reverse it):

`cmd/server` -> `internal/infrastructure` -> `internal/adapter` -> `internal/usecase` -> `internal/domain`

- **`internal/domain`**: Plain Go domain structs with no internal dependencies (`CurrentWeather`, `Forecast`, `ForecastEntry`, `ForecastMain`, `Weather`, `Main`, `Wind`, `Rain`, `Clouds`, `Coord`, `Sys`).
- **`internal/usecase`**: Business logic (`WeatherInteractor`), input structs, repository interface, and repository mock.
- **`internal/usecase/presenter`**: `WeatherOutput`, `WeatherPresenterIF`, `WeatherReport` and `WeatherCard` for text and card data, and its mock.
- **`internal/adapter/controller`**: HTTP and LINE handlers (`WeatherController`, `WeatherLineController`), Flex weather-card construction, and interfaces.
- **`internal/adapter/controller/usecase`**: `WeatherInteractor_mock.go` for controller tests.
- **`internal/adapter/presenter`**: Formats weather output into reply text (`WeatherPresenter`).
- **`internal/infrastructure`**: External API client (`OpenWeatherMapRepository`), five-minute response cache (`CachedRepository`, which fetches the full five-day forecast once per place), and DI wiring (`FactoryMethod.go`).

- **DI**: [`internal/infrastructure/web/FactoryMethod.go`](internal/infrastructure/web/FactoryMethod.go) wires repository, presenter, interactor, and controllers.
- **HTTP entrypoints**: [`internal/infrastructure/web/Routes.go`](internal/infrastructure/web/Routes.go) registers only `GET /` (`GetWeather`), `POST /callback` (`GetWeatherLine`), and `GET /healthz` (Render health check; does not call the weather API). Other paths return 404.
- Render build command must target `./cmd/server`.
- Render deploys `develop` (development) and `master` (production) only after all GitHub checks on the commit pass (Auto-Deploy: After CI Checks Pass).
- Both Render services deploy only when a file in their Build Filters changes: `go.mod`, `go.sum`, `cmd/server/**` and `internal/**`. When the build needs another path, add it to both services and to [`render.yaml`](render.yaml); otherwise a change to that file alone is never deployed, and Render reports no error. `render services update` can drop settings that the command does not name, so pass every `--build-filter-path` and `--health-check-path /healthz` each time, and compare the settings before and after.
- If the checks of a server change fail or are cancelled and the next commit changes no file in the Build Filters, the server change may stay undeployed. Start the deploy by hand: `render deploys create <service ID> --confirm`.
- OpenWeatherMap credentials and request parameters are owned by `OpenWeatherMapRepository`; callers provide coordinates and forecast count.
- `WeatherInteractor.GetWeather` selects current weather or a forecast for a day from today through four days ahead and computes umbrella advice; the presenter formats the supplied advice and reply text. Current and single-day cards also show three-hour entries in the forecast location's time zone and note when rain or snow (30% or more) is expected to start.
- `resolveCalendarDays` rewrites weekdays, dates, and holidays in LINE text into the relative words that `findDay` and `weekIntent` read, counting in JST from the controller's clock. Place lookup and group intent use the original text. A place followed by 町 or by a form of address such as さん is not a place; add other look-alikes to `otherPlaces`.
- The LINE reply client has a 10-second default timeout. Weather replies use a Flex card when card data is available and otherwise use the presenter text. Weather, location, and place replies include quick replies for other supported days, umbrella advice, and the five-day forecast; place postbacks carry the exact place name and location postbacks retain their v1 coordinate format. Two-place postbacks (v3) carry both names. Weekly forecasts fetch 40 forecast entries once and show up to five local calendar days with forecasts, starting tomorrow when no forecast remains for today. A rejected Flex reply (HTTP 400) is retried once as text with the same quick replies. Group and room text replies require both a recognized place and weather intent. Tests may override the controller's private timeout to exercise timeout handling.

## Testing

- Follow **TDD (Red -> Green -> Refactor)**. Unit tests are mandatory and must ship in the same commit as the implementation.
- **Coverage**: Modified packages under `internal/usecase/` and `internal/adapter/` (excluding the mock-only `internal/usecase/presenter/` and `internal/adapter/controller/usecase/` packages) must reach **80% or higher**, measured with the `coverage-gate` skill (`.claude/skills/coverage-gate/`).
- **No network or env vars in tests**: Fake external HTTP calls with `net/http/httptest`.
- **Mocks**: `testify/mock` implementations in `*_mock.go` (`internal/usecase/OpenWeatherMapRepository_mock.go`, `internal/usecase/presenter/WeatherPresenter_mock.go`, `internal/adapter/controller/usecase/WeatherInteractor_mock.go`).
- **Nil checks**: Use `require.NotNil` — `assert.NotEqual(t, nil, ptr)` lets typed nil pointers pass.

## Hooks

| Hook | Behavior |
|------|----------|
| `commit-sanity` | Rejects empty commits, commits that bypass the index (`git commit -a`, `-p`, `--interactive`, or a path), and merge conflict markers |
| `go-format-guard` | Rejects staged Go files not formatted with `goimports` |
| `bulk-add-guard` | Rejects `git add -A`, `git add .` and `git add -u` without a path; name the files instead |
| `go-commit-gate` | Runs `golangci-lint` and `go test` against a temporary checkout of staged content when Go files are staged |
| `git-restore-guard` | Rejects `checkout` / `restore` commands that discard uncommitted changes |
| `worktree-branch-guard` | Rejects moving a branch that another worktree has checked out |
| `proc-kill-guard` | Rejects self-killing process-pattern commands such as `pkill -f` |
| `unquoted-heredoc-backtick-guard` | Rejects backticks inside unquoted heredoc bodies |

Always run `git commit` standalone — **never** chain it with `git add` using `&&`. The format, lint, and test checks run only for commands starting with `git commit`, and every check reads the index before execution. `git -C <worktree> commit` receives the same checks; write the path literally instead of using a variable.

The files listed in `.claude/hooks/shared-hooks.manifest` are copies from [go_trumpcards](https://github.com/yuta-yoshinaga/go_trumpcards). Fix them there, not here. `scripts/shared-hooks.conf` names the commit. To move to another commit on its `develop` branch, run `scripts/shared-hooks.sh sync <40-digit SHA>` and read the diff. The CI job Hook Tests fails when a copy differs. Put checks that only this repository needs in a separate hook.

## Git

- **PR target**: `develop`.
- **Releases**: Pushing to `master` triggers version bump, git tag, and GitHub Release ([`.github/workflows/release-tag.yml`](.github/workflows/release-tag.yml)).
- **Conventional Commits**: `<type>[optional scope]: <description>` using types `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`.
- **Merge policy**: Merge only when the user explicitly instructs it. The one exception is Renovate, which merges its own minor and patch updates into `develop` after every check passes.
- **Dependency updates**: Renovate ([`renovate.json`](renovate.json)) opens weekly PRs for Go modules, the Go version, GitHub Actions, `golangci-lint`, `goimports` and `doc2go`, seven days after a release. Major updates, a new Go line, and the release-only actions wait for the user. Dependabot opens security fixes only.

## CI

- Hook self-tests, lint (`golangci-lint`), `go test`, the startup smoke test ([`.github/scripts/smoke.sh`](.github/scripts/smoke.sh)), and CodeQL ([`.github/workflows/codeql-analysis.yml`](.github/workflows/codeql-analysis.yml)).
- [`.github/workflows/godoc.yml`](.github/workflows/godoc.yml) builds the Go documentation on every PR and publishes it at https://yuta-yoshinaga.github.io/line-bot-weather/ after a push to `develop`.

## Detailed Rules

- [`.claude/rules/go.md`](.claude/rules/go.md) -- Rules while editing `**/*.go`
- [`.agents/rules/`](.agents/rules/) -- Agent contract and Go rules (Japanese)
