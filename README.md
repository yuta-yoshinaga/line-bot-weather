# line-bot-weather

[![CI](https://github.com/yuta-yoshinaga/line-bot-weather/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/yuta-yoshinaga/line-bot-weather/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

都道府県名か主要都市名を含む文、または位置情報を送ると、その場所の天気予報を返す LINE チャットボットです。「明日の大阪」「大阪、傘いる？」のような聞き方にも対応します。地名はひらがな・カタカナ・ローマ字でも送れます。
見様見真似で Go とクリーンアーキテクチャを使って実装しました。天気は [OpenWeatherMap](https://openweathermap.org/) から取得しています。

## 使い方

LINE のトークでメッセージを送ります。

| 送るもの | 返ってくるもの |
|---|---|
| 1対1のトークで都道府県名か主要都市名を含む文（例: `大阪`、`横浜`） | 含まれる地名の天気カード。県名の場合は県庁所在地の天気 |
| 都道府県名と都市名の両方を含む文 | 都道府県内の都市があれば、文の中で最も前にある都市の天気。なければ都道府県の県庁所在地の天気 |
| `明日の大阪`、`あしたの横浜` | 明日の最高・最低気温、降水確率、昼の天気をカードで表示 |
| `明後日の大阪`、`3日後の横浜`、`4日後の札幌` | 指定日の予報カード |
| `水曜の大阪`、`12/30の大阪`、`元日の大阪` | 4 日後までに入る日なら、その日の予報カード |
| `週末の大阪`、`年末の大阪`、`正月の大阪` | その期間が 4 日後までにかかるなら、5日間の天気カード |
| `大阪の週間天気`、`横浜 5日間` | 5日間の天気カード (夜 9 時以降は明日から 5 日分) |
| `来週の大阪` などの範囲外の日付 | 今日・明日・明後日・5日間のボタン付き案内 |
| `大阪、傘いる？` | 傘の案内を先頭にした天気カード |
| `大阪と東京`、`明日の札幌と那覇` | 2 か所の天気カード (3 か所以上なら最初の 2 か所) |
| `今夜の大阪`、`大阪 何時から雨` | 天気カード。3 時間ごとの天気が並び、雨や雪の予報があれば「18時ごろから雨の見込みです。」（50% 未満なら「雨の可能性があります。」）と伝える |
| 位置情報 | その地点の天気カードと、明日・明後日・傘・5日間のボタン |
| `傘いる？` のように地名がない文、それ以外の文 | 使い方の案内 |

天気の返信には、今日・明日・明後日・傘いる？・5日間のボタンが付きます (今見ているものは除きます)。取得できなかったときは、もう一度のボタンも付きます。

友だち追加時や1対1のトークでスタンプを送ったときも使い方を案内し、位置情報送信と例文のクイックリプライを表示します。グループ・複数人トークでは、漢字の地名には天気の語または日の語があるメッセージに返信します。かな・ローマ字だけの地名は、「天気」「てんき」「傘」または単語としての weather、forecast、tenki、umbrella、kasa があるときに返信します。グループ・複数人トークのスタンプには返信しません。

都道府県のほかに、次の都市や街に対応しています。

| 地方 | 都市・街 |
|---|---|
| 北海道・東北 | 札幌、函館、旭川、釧路、帯広、小樽、苫小牧、北見、稚内、八戸、弘前、盛岡、仙台、郡山、いわき、会津若松 |
| 関東 | 水戸、つくば、宇都宮、前橋、高崎、さいたま、川越、川口、越谷、所沢、船橋、成田、渋谷、新宿、池袋、品川、八王子、立川、町田、伊豆大島、横浜、川崎、相模原、横須賀、鎌倉、箱根 |
| 中部 | 長岡、金沢、甲府、松本、軽井沢、高山、浜松、沼津、熱海、名古屋、豊橋、岡崎、豊田 |
| 近畿 | 四日市、大津、堺、東大阪、豊中、吹田、高槻、枚方、八尾、寝屋川、神戸、姫路、尼崎、明石、西宮、淡路島 |
| 中国・四国 | 松江、倉敷、福山、東広島、下関、高松、松山 |
| 九州・沖縄 | 北九州、久留米、佐世保、別府、那覇、宮古島、石垣島 |

「石川さん」のような人の名前や、「小石川」「石川町」のように県名を含む別の土地は、地名として扱いません。

同じ場所の天気は最大 5 分間使い回すため、少し前の内容が返ることがあります。

通知に出る文の例です。トークには、同じ内容のカードが届きます。

```text
大阪府（大阪市）の現在の天気は曇りがち、気温は3°（体感2°）、湿度45%、風速3m/sです。
これから24時間の最高気温は9°、最低気温は1°、降水確率は最大40%です。
```

```text
「明日の大阪、傘いる？」への返信:
折りたたみ傘があると安心です。
明日の大阪府（大阪市）の昼の天気は晴れ、最高気温は9°、最低気温は3°、降水確率は最大40%です。
```

```text
「明後日の大阪」への返信:
明後日（12月29日）の大阪府（大阪市）の昼の天気は晴れ、最高気温は9°、最低気温は3°、降水確率は最大40%です。
```

天気を取得できなかったときは、「天気を取得できませんでした。時間をおいてお試しください。」と返します。

> [!NOTE]
> Render の無料プランで動かしているため、しばらく使われていないとアプリが停止します。その直後の最初のメッセージには、返信が届くまで 1 分ほどかかります。数分待っても返信がなければ、もう一度送ってください。

## 常設メニュー

トーク画面の下に出るメニュー（場所を送る、地名を入力、使い方）は、LINE のチャネルごとに一度だけ設定します。アプリの反映とは別の作業です。

```sh
bash richmenu/apply.sh          # 設定する
bash richmenu/apply.sh remove   # 表示をやめる
```

実行すると、チャネルアクセストークンを聞かれます（入力しても表示されません）。設定先のアカウント名を確かめてから `y` で進めます。`curl` と `jq` が必要です。

ボタンは [`richmenu/menu.json`](richmenu/menu.json)、画像は `richmenu/menu.png`（元は `richmenu/menu.html`）で変えられます。

## ローカルで動かす

### 必要なもの

- [Go](https://go.dev/) 1.27 以降
- OpenWeatherMap の API キー
- [LINE Developers](https://developers.line.biz/) の Messaging API チャネル（LINE から使う場合）

### 手順

```sh
git clone https://github.com/yuta-yoshinaga/line-bot-weather.git
cd line-bot-weather
cp .env.example .env   # 値を下の表のとおりに書き換える
set -a; . ./.env; set +a
PORT=8080 go run ./cmd/server
```

アプリは `.env` を自動では読み込みません。上のように環境変数として読み込んでから起動してください。
`APPID`、`WEATHER_URL`、`PORT` は必須です。LINE の `CHANNEL_SECRET` と `CHANNEL_TOKEN` が空でも天気 API は使えますが、LINE callback は利用できません。SIGINT または SIGTERM を受けると、HTTP リクエストと応答後の LINE 処理を最大 25 秒待って終了します。

| 環境変数 | 内容 |
|---|---|
| `APPID` | OpenWeatherMap の API キー |
| `WEATHER_URL` | `https://api.openweathermap.org/data/2.5/weather` |
| `CHANNEL_SECRET` | LINE のチャネルシークレット |
| `CHANNEL_TOKEN` | LINE のチャネルアクセストークン |
| `PORT` | 待ち受けるポート番号 |

CI と同じローカル起動確認は `bash .github/scripts/smoke.sh` で実行できます。外部 API や LINE には接続しません。

起動したら、別のターミナルで確かめます。

```sh
curl http://localhost:8080/healthz   # ok
curl http://localhost:8080/          # 東京の天気
```

### エンドポイント

| パス | 内容 |
|---|---|
| `/` | 東京都の天気をテキストで返す |
| `/callback` | LINE の Webhook。署名が正しくないリクエストは 400 で拒否する |
| `/healthz` | ヘルスチェック。天気 API は呼ばない |

上記以外のパスへのリクエストは 404 を返します。

LINE から使うには、LINE Developers で Webhook URL に `https://<公開したホスト>/callback` を設定し、「Webhookの利用」と「Webhookの再送」をオンにします。再送をオンにすると、アプリが停止していて受け取れなかったメッセージを、起動した後に LINE が送り直します。

## 開発

```sh
go build ./...
go test ./...
golangci-lint run ./...
```

依存は次の向きだけです。

```text
cmd/server → internal/infrastructure → internal/adapter → internal/usecase → internal/domain
```

| ディレクトリ | 役割 |
|---|---|
| `cmd/server` | 起動とルーティング |
| `internal/infrastructure` | OpenWeatherMap との通信、依存の組み立て |
| `internal/adapter` | HTTP と LINE の入力処理、返信文の整形 |
| `internal/usecase` | 天気を取得する処理 |
| `internal/domain` | 天気のデータ構造 |

Go のコードの説明は [godoc](https://yuta-yoshinaga.github.io/line-bot-weather/) にあります。`develop` にマージするたびに更新されます。公開する名前には、godoc 用のコメントを英語で付けてください。

ツールのバージョン、テスト方針、コミットの決まりは [`CLAUDE.md`](CLAUDE.md) にあります。

## デプロイ

[Render](https://render.com/) で動かしています。push したコミットの GitHub のチェックがすべて成功すると、自動でデプロイされます。

設定の記録は [`render.yaml`](render.yaml) にあります。Render には取り込んでいないため、変更しても設定は変わりません。

デプロイの後は、動いているサーバーの応答を確かめます。LINE には何も送りません。

```sh
bash .github/scripts/verify.sh dev    # 開発環境
bash .github/scripts/verify.sh prod   # 本番環境
```

| 環境 | ブランチ | URL |
|---|---|---|
| 本番 | `master` | <https://line-bot-weather-zif0.onrender.com/> |
| 開発 | `develop` | <https://line-bot-weather-dev.onrender.com/> |

`master` に push すると、バージョンのタグと [GitHub Release](https://github.com/yuta-yoshinaga/line-bot-weather/releases) も自動で作られます。

## コントリビュート

1. リポジトリを fork する
2. `develop` からブランチを作る
3. 変更とテストをコミットする（[Conventional Commits](https://www.conventionalcommits.org/ja/) 形式）
4. ブランチを push する
5. `develop` に向けて Pull Request を作る

## ライセンス

[MIT](LICENSE)
