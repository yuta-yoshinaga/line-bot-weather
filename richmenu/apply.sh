#!/usr/bin/env bash
# LINE のトーク画面の下に出る常設メニュー (リッチメニュー) を設定する。
#   bash richmenu/apply.sh          設定する
#   bash richmenu/apply.sh remove   表示をやめる (この道具で作ったメニューだけ消す)
# チャネルアクセストークンは実行後に聞く。画面、履歴、プロセス一覧には出さない。
set -euo pipefail
cd "$(dirname "$0")"
api=${LINE_API:-https://api.line.me}
data=${LINE_DATA_API:-https://api-data.line.me}
mode=${1:-apply}
case "$mode" in apply|remove) ;; *) echo "使い方: $0 [apply|remove]" >&2; exit 2 ;; esac

printf 'チャネルアクセストークン (入力しても表示されません): '
read -rs token; echo
token=$(printf '%s' "$token" | tr -d '[:space:]')
case "$token" in ''|*[!A-Za-z0-9+/=._-]*) echo 'トークンの形が正しくありません。何も変えていません。' >&2; exit 1 ;; esac

out=$(mktemp); trap 'rm -f "$out"' EXIT
call() { # call <メソッド> <URL> [curl の引数...]; 応答は $out、状態コードは $status
  local method=$1 url=$2; shift 2
  status=$(printf 'header = "Authorization: Bearer %s"\n' "$token" |
    curl -sS -K - -m 30 -o "$out" -w '%{http_code}' -X "$method" "$@" "$url") || status=000
}
must() { # must <何をしたか>
  [ "$status" = 200 ] && return
  echo "$1に失敗しました (状態コード $status): $(jq -r '.message // empty' "$out" 2>/dev/null)" >&2
  return 1
}

call GET "$api/v2/bot/info"; must 'トークンの確認'
printf '設定先: %s (%s)\n' "$(jq -r .displayName "$out")" "$(jq -r .basicId "$out")"
printf 'このアカウントで進めますか? [y/N]: '
read -r answer
[ "$answer" = y ] || { echo '中止しました。何も変えていません。'; exit 1; }

name=$(jq -r .name menu.json)
call GET "$api/v2/bot/user/all/richmenu"
current=''
[ "$status" = 200 ] && current=$(jq -r .richMenuId "$out")
[ "$status" = 200 ] || [ "$status" = 404 ] || must '今のメニューの確認'
call GET "$api/v2/bot/richmenu/list"; must 'メニューの一覧の取得'
old=$(jq -r --arg n "$name" '.richmenus[] | select(.name == $n) | .richMenuId' "$out")

if [ "$mode" = remove ]; then
  if [ -n "$current" ] && ! grep -qxF "$current" <<<"$old"; then
    echo '今出ているのは別のメニューなので、そのまま残します。'
  elif [ -n "$current" ]; then
    call DELETE "$api/v2/bot/user/all/richmenu"; must '表示の解除'
  fi
else
  [ -z "$current" ] || echo "これまでのメニュー: $current"
  json=(-H 'Content-Type: application/json' --data-binary @menu.json)
  call POST "$api/v2/bot/richmenu/validate" "${json[@]}"; must 'メニューの内容の確認'
  call POST "$api/v2/bot/richmenu" "${json[@]}"; must 'メニューの作成'
  id=$(jq -r .richMenuId "$out")
  call POST "$data/v2/bot/richmenu/$id/content" -H 'Content-Type: image/png' --data-binary @menu.png
  if must '画像の登録'; then
    call POST "$api/v2/bot/user/all/richmenu/$id" -H 'Content-Length: 0'
    must 'メニューの表示' || failed=1
  else failed=1; fi
  if [ "${failed:-0}" = 1 ]; then
    call DELETE "$api/v2/bot/richmenu/$id"
    echo '作りかけのメニューを消しました。表示は前のままです。' >&2
    exit 1
  fi
fi
for id in $old; do call DELETE "$api/v2/bot/richmenu/$id"; must "古いメニュー $id の削除" || true; done
[ "$mode" = remove ] && echo '終わりました。' || echo 'メニューを設定しました。トークを開き直すと出ます。'
