#!/usr/bin/env bash
# 動いているサーバーの応答を確かめる。リリースの後に使う。
# 使い方: bash .github/scripts/verify.sh dev | prod | <URL>
# LINE には何も送らない。天気 API は / の確認で呼ばれる (5 分以内なら使い回し)。
set -uo pipefail
case "${1:-}" in
  dev) base=https://line-bot-weather-dev.yuta-yoshinaga.workers.dev ;;
  prod) base=https://line-bot-weather.yuta-yoshinaga.workers.dev ;;
  http://* | https://*) base=${1%/} ;;
  *) echo "usage: $0 dev|prod|<URL>" >&2; exit 2 ;;
esac
body=$(mktemp)
headers=$(mktemp)
trap 'rm -f "$body" "$headers"' EXIT
stop_if_challenged() {
  grep -qi '^cf-mitigated: challenge' "$headers" || return 0
  # Cloudflare が人かどうかの確認を求めている。サーバーの故障ではないので、続けて送らずに終わる
  echo "??  blocked by a Cloudflare challenge before reaching the server; try again later" >&2
  exit 3
}
failed=0
check() { # check <name> <expected status> <expected text at the start, or empty> <curl arguments...>
  local name=$1 want=$2 text=$3 got
  shift 3
  : >"$headers"
  got=$(curl -s -o "$body" -D "$headers" -w '%{http_code}' --max-time 20 "$@")
  stop_if_challenged
  if [[ $got != "$want" ]]; then
    echo "NG  $name: status $got, want $want"
    failed=1
  elif [[ -n $text && $(<"$body") != "$text"* ]]; then
    echo "NG  $name: unexpected body: $(head -c 200 "$body")"
    failed=1
  else
    echo "ok  $name"
  fi
}
# Worker の起動確認は最大 20 秒待つ
curl -s -o /dev/null -D "$headers" --max-time 20 "$base/healthz"
stop_if_challenged
check '/healthz' 200 ok "$base/healthz"
check '/ (weather)' 200 '東京都の現在の天気は' "$base/"
check 'unknown path' 404 '' "$base/nope"
check 'unsigned callback' 400 '' -X POST -d '{}' "$base/callback"
exit "$failed"
