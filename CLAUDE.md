# LINE Weather Worker

A Japanese LINE weather chatbot implemented as a TypeScript Cloudflare Worker. It accepts Japanese prefecture or city names, supported place readings, dates, weather questions, and location messages, then replies with current weather or forecasts from OpenWeatherMap. The Worker serves the development channel (`line-bot-weather-dev`) and production channel (`line-bot-weather`). The former Go implementation is preserved in Git history at commit `6019d4e`.

## Requirements

- Node.js 24 and npm
- OpenWeatherMap API key
- LINE Developers Messaging API channel for webhook use
- `jq` and Python 3 for hook checks; Bash and Git for repository scripts

## Commands

Run commands in `worker/` unless shown otherwise.

```sh
npm ci
npm run check
npm run typecheck
npm test
npm run coverage
npm run dev
```

From the repository root, `.claude/receipt-check.sh full` runs hook tests, check, typecheck, and coverage. `.claude/receipt-check.sh quick` runs check and typecheck.

## Secret values

Copy `worker/.dev.vars.example` to `worker/.dev.vars` for local development, then fill in `APPID`, `CHANNEL_SECRET`, and `CHANNEL_TOKEN`. `.dev.vars` is ignored by Git. `WEATHER_URL` is configured in `worker/wrangler.jsonc` and is not a secret. For deployed environments, set each required value with `npx wrangler secret put NAME` from `worker/`, separately for development and production. Never commit secret values.

## Worker source

- `worker/src/app.ts`: builds the request handler and wires weather lookup, caching, reporting, and LINE events.
- `worker/src/calendarDays.ts`: finds calendar dates, weekdays, holidays, and periods and resolves them into supported relative forecast requests.
- `worker/src/days.ts`: recognizes supported and unsupported Japanese and English forecast-day phrases.
- `worker/src/goMath.ts`: matches Go-compatible rounding behavior used by forecast text.
- `worker/src/goQuery.ts`: parses and encodes query values with Go-compatible URL semantics.
- `worker/src/goStrings.ts`: provides string replacement, whitespace trimming, and Han-character helpers.
- `worker/src/index.ts`: exports the Cloudflare Worker fetch entry point.
- `worker/src/intent.ts`: detects weekly forecasts, umbrella questions, and group weather intent.
- `worker/src/lineEvents.ts`: validates and processes LINE webhook events and sends replies.
- `worker/src/openWeatherMap.ts`: calls OpenWeatherMap and parses current weather and forecast responses.
- `worker/src/placePair.ts`: locates up to two places in a message.
- `worker/src/placeReadings.ts`: matches kana and romanized place readings.
- `worker/src/placeSearch.ts`: searches place names and filters ambiguous matches.
- `worker/src/places.ts`: defines prefectures, cities, and their alternate readings.
- `worker/src/postback.ts`: encodes and parses location, place, and forecast postback data.
- `worker/src/quickReplies.ts`: builds guidance, forecast, umbrella, and retry buttons.
- `worker/src/readingRemainder.ts`: checks whether text around a place reading contains only allowed intent words and particles.
- `worker/src/report.ts`: defines weather output, report, card, and forecast data types.
- `worker/src/understanding.ts`: provides message understanding helpers.
- `worker/src/warmUp.ts`: prepares commonly used matchers while the Worker starts.
- `worker/src/weather.ts`: defines weather data and repository interfaces and precipitation checks.
- `worker/src/weatherCache.ts`: caches weather responses for five minutes by place.
- `worker/src/weatherCard.ts`: builds LINE Flex weather cards.
- `worker/src/weatherInteractor.ts`: fetches current, daily, and weekly weather and computes umbrella advice.
- `worker/src/weatherPresenter.ts`: formats weather text and card data for replies.

## Architecture and behavior

The Worker keeps dependencies flowing from the entry point through event handling and weather use cases to external API and presentation helpers. `app.ts` assembles these pieces. `openWeatherMap.ts` owns OpenWeatherMap credentials and request parameters; callers provide coordinates and forecast count. `weatherInteractor.ts` selects current weather or a forecast from today through four days ahead and computes umbrella advice. `weatherPresenter.ts` formats the supplied advice and reply text.

`resolveCalendarDays` rewrites weekdays, dates, and holidays in LINE text into the relative words consumed by `findDay` and `weekIntent`, counting in JST from the clock passed to `createApp`. Place lookup and group intent use the original text. A place followed by 町 or a form of address such as さん is not a place; add other look-alikes to `otherPlaces` in `placeSearch.ts`.

The LINE reply client uses a 10-second default timeout. Weather replies use a Flex card when card data is available and otherwise use presenter text. Weather, location, and place replies include quick replies for other supported days, umbrella advice, and the five-day forecast; place postbacks carry the exact place name and location postbacks retain their v1 coordinate format. Two-place postbacks (v3) carry both names. Weekly forecasts fetch 40 forecast entries once and show up to five local calendar days, starting tomorrow when no forecast remains for today. A rejected Flex reply (HTTP 400) is retried once as text with the same quick replies. Group and room text replies require both a recognized place and weather intent.

`worker/test/golden/` contains expected values created by the former Go implementation. They describe the current behavior. If a test against them fails, fix the code. When a reply or a reading of a message changes on purpose, update only the affected values in the same commit and say why.

## Testing

- Follow TDD (Red → Green → Refactor) for implementation changes; ship unit tests with implementation changes.
- Tests must not use the network or environment variables. Stub external HTTP calls with the test fetch implementation.
- Use `npm run check`, `npm run typecheck`, `npm test`, and `npm run coverage` from `worker/` as appropriate.
- `npm run coverage` fails below 80% for lines, statements, functions or branches.

## Hooks

Always run `git commit` standalone; never chain it with `git add` using `&&`, because the hooks read the index before the command runs. `git -C <worktree> commit` receives the same checks; write the path literally, because a path in a variable skips them. No hook runs the Worker checks at commit time, so run them first.

| Hook | Behavior |
|---|---|
| `commit-sanity` | Rejects empty commits, commits that bypass the index, and merge conflict markers. |
| `bulk-add-guard` | Rejects `git add -A`, `git add .`, and `git add -u` without a path; name the files instead. |
| `git-restore-guard` | Rejects `checkout` or `restore` commands that discard uncommitted changes. |
| `worktree-branch-guard` | Rejects moving a branch that another worktree has checked out. |
| `proc-kill-guard` | Rejects self-killing process-pattern commands such as `pkill -f`. |
| `unquoted-heredoc-backtick-guard` | Rejects backticks inside unquoted heredoc bodies. |
| Worker TypeScript formatter | After Write/Edit/MultiEdit of a `worker/**/*.ts` file, runs `worker/node_modules/.bin/biome format --write` when Biome is installed. |
| Agent Git safety guard | Blocks destructive Git commands listed in `.agents/rules/00-contract.md`. |

The files listed in `.claude/hooks/shared-hooks.manifest` and `scripts/shared-hooks.*` are copies from `repo-standards`; change those copies in their source repository, not here. `scripts/shared-hooks.sh check` verifies them and needs network access. CI's Hook Tests job runs the local hook tests and that comparison.

## Git

- PR target: `develop`.
- Releases: pushing to `master` triggers a version tag and GitHub Release through `.github/workflows/release-tag.yml`.
- Conventional Commits: `<type>[optional scope]: <description>` with types `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, and `ci`.
- Merge only when the user explicitly instructs it. Renovate can merge minor and patch dependency updates into `develop` after checks pass.

## CI

The required status checks are `Lint`, `Tests`, and `Hook Tests`. Lint installs Worker npm dependencies and runs check and typecheck. Tests installs dependencies, runs coverage, and performs development and production Wrangler dry runs. Hook Tests checks shared copies and runs local hook tests. CodeQL analyzes JavaScript and TypeScript without a build. After a push to `develop` or `master`, the `Deploy` job runs once those three pass.

## Deployment and CPU limit

A push or merge to `develop` deploys development, and a push to `master` deploys production. The `Deploy` job reads `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` from the GitHub environment `cloudflare`, which only those two branches can use. It skips a commit that is no longer the newest on its branch, and it runs `verify.sh` afterwards.

To deploy by hand from `worker/`: `npx wrangler deploy --env=""` for development and `npx wrangler deploy --env production` for production. Verify a deployment with `bash .github/scripts/verify.sh dev` or `prod` from the repository root.

The Workers free plan allows 10 ms of CPU time per request. Keep regular expressions free of nested repetition and avoid walking whole tables for each message. `warmUp.ts` runs the reply code at startup, which is not counted against the request; add new reply paths to it.
