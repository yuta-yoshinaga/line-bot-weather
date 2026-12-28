#!/usr/bin/env bash
# Render と同じ形で組み立てたサーバーを、偽の天気 API につないで起動し、応答を確かめる。
# 外部の API にも LINE にも接続しない。署名付きの callback は、本物の LINE に返信しようとするので送らない。
set -euo pipefail
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
app_pid=
api_pid=
cleanup() {
  for pid in $app_pid $api_pid; do kill "$pid" 2>/dev/null || true; done
  rm -rf "$tmp"
}
trap cleanup EXIT
fail() {
  echo "smoke test: $*" >&2
  sed 's/^/  log: /' "$tmp/app.log" >&2 || true
  exit 1
}
wait_for() { # wait_for <url>
  for _ in $(seq 1 100); do
    curl -s -o /dev/null --max-time 1 "$1" && return
    sleep 0.1
  done
  fail "$1 did not become ready"
}
# 天気は 5 分使い回されるので、天気 API の状態を変える場面ごとにサーバーを起動し直す。ログは続けて残す
start_app() {
  APPID=KEYMARK "$tmp/app" >>"$tmp/app.log" 2>&1 &
  app_pid=$!
  wait_for "http://127.0.0.1:$app_port/healthz"
}
stop_app() {
  kill -TERM "$app_pid"
  for _ in $(seq 1 100); do
    kill -0 "$app_pid" 2>/dev/null || break
    sleep 0.1
  done
  kill -0 "$app_pid" 2>/dev/null && fail "SIGTERM did not stop the server in 10 seconds"
  local code=0
  wait "$app_pid" || code=$?
  app_pid=
  [[ $code == 0 ]] || fail "SIGTERM exit code was $code"
}
body() { curl -s --max-time 15 "http://127.0.0.1:$app_port$1"; }
status() { curl -s -o /dev/null -w '%{http_code}' --max-time 15 "$@"; }
weather_calls() { grep -c 'OpenWeatherMap status' "$tmp/app.log" || true; }

cat >"$tmp/api.py" <<'PY'
import http.server, json, os, sys

WEATHER = {"name": "FAKE", "weather": [{"id": 800, "description": "晴れ"}], "main": {"temp": 6.5, "feels_like": 5.6, "humidity": 45}, "wind": {"speed": 2.6}}
FORECAST = {"list": [{"main": {"temp": 9.1}, "pop": 0.4}, {"main": {"temp": 3.2}, "pop": 0.1}]}


seen = {}


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        path = self.path.partition("?")[0]
        # /challenge-after-N/ は N 回だけ ok を返し、その後は Cloudflare の確認画面をまねる。/busy/ はただの 429
        site = path.split("/")[1]
        if site == "busy" or site.startswith("challenge-after-"):
            seen[site] = seen.get(site, 0) + 1
            passed = site != "busy" and seen[site] <= int(site.rpartition("-")[2])
            self.send_response(200 if passed else 429)
            if not passed and site != "busy":
                self.send_header("cf-mitigated", "challenge")
            self.end_headers()
            self.wfile.write(b"ok")
            return
        reply = {"/data/2.5/weather": WEATHER, "/data/2.5/forecast": FORECAST}.get(path)
        if path.endswith("/forecast") and os.path.exists(sys.argv[2]):
            reply = None
        self.send_response(200 if reply else 500)
        self.end_headers()
        self.wfile.write(json.dumps(reply or {}).encode())

    def log_message(self, *args):
        pass


http.server.HTTPServer(("127.0.0.1", int(sys.argv[1])), Handler).serve_forever()
PY
go build -tags netgo -ldflags '-s -w' -o "$tmp/app" ./cmd/server
# 2 つの番号を同時に確保してから放し、同じ番号にならないようにする
read -r api_port app_port < <(python3 -c '
import socket
s = [socket.socket() for _ in range(2)]
for x in s: x.bind(("127.0.0.1", 0))
print(*[x.getsockname()[1] for x in s])')

python3 "$tmp/api.py" "$api_port" "$tmp/forecast-down" &
api_pid=$!
wait_for "http://127.0.0.1:$api_port/"
export WEATHER_URL="http://127.0.0.1:$api_port/data/2.5/weather" PORT="$app_port" CHANNEL_SECRET=secret CHANNEL_TOKEN=token
start_app

[[ $(body /healthz) == ok ]] || fail "/healthz did not return ok"
current='東京都の現在の天気は晴れ、気温は7°（体感6°）、湿度45%、風速3m/sです。'
[[ $(body /) == "$current"$'\n''これから24時間の最高気温は9°、最低気温は3°、降水確率は最大40%です。'* ]] || fail "/ returned: $(body /)"
[[ $(body /) == "$current"$'\n''これから24時間の最高気温は9°'* ]] || fail "the second / returned: $(body /)"
[[ $(weather_calls) == 2 ]] || fail "two requests for / made $(weather_calls) weather API calls instead of 2"

calls=$(weather_calls)
[[ $(status "http://127.0.0.1:$app_port/nope") == 404 ]] || fail "/nope was not 404"
[[ $(status -X POST -d '{}' "http://127.0.0.1:$app_port/callback") == 400 ]] || fail "an unsigned callback was not 400"
[[ $(weather_calls) == "$calls" ]] || fail "a rejected request called the weather API"
bash .github/scripts/verify.sh "http://127.0.0.1:$app_port" || fail "verify.sh reported a healthy server as broken"

# 途中から Cloudflare に止められても、サーバーの故障 (1) とは分けて 3 で終わる
for site in challenge-after-0:3 challenge-after-1:3 challenge-after-2:3 busy:1; do
  code=0
  bash .github/scripts/verify.sh "http://127.0.0.1:$api_port/${site%:*}" >"$tmp/verify.log" 2>&1 || code=$?
  [[ $code == "${site#*:}" ]] || fail "verify.sh returned $code for ${site%:*}: $(<"$tmp/verify.log")"
done

stop_app
touch "$tmp/forecast-down"
start_app
[[ $(body /) == "$current" ]] || fail "without a forecast, / returned: $(body /)"
stop_app
kill "$api_pid"
wait "$api_pid" 2>/dev/null || true
api_pid=
start_app
[[ $(body /) == 天気を取得できませんでした* ]] || fail "without the weather API, / returned: $(body /)"
if bash .github/scripts/verify.sh "http://127.0.0.1:$app_port" >/dev/null; then fail "verify.sh missed that the weather was unavailable"; fi
if grep -q KEYMARK "$tmp/app.log"; then
  echo "smoke test: the API key is in the log" >&2
  exit 1
fi

stop_app

if APPID='' timeout 10 "$tmp/app" >"$tmp/missing.log" 2>&1; then fail "the server started without APPID"; fi
grep -q APPID "$tmp/missing.log" || fail "the startup error does not name APPID"
echo "smoke test: ok"
