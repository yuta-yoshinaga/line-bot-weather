# line-bot-weather

## Description
LINEで都道府県及び現在地の天気予報を返答するチャットボットプログラム。
見様見真似でgolang+クリーンアーキテクチャーで実装しました。

## Usage
### Install
```sh
git clone https://github.com/yuta-yoshinaga/line-bot-weather.git
cd line-bot-weather
```

### Deploy
[render live](https://line-bot-weather-zif0.onrender.com/)
[render dev](https://line-bot-weather-dev.onrender.com/)

## Development
```sh
go build ./...
go test ./...
golangci-lint run ./...
```
環境変数・層構造・テスト方針などの詳細は [`CLAUDE.md`](CLAUDE.md) を参照してください。

## Future Releases
CI で静的コード解析を実行するようになったため、残りは CI 失敗時に Render のデプロイを止める設定。

## Contribution
1. Fork it
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create new Pull Request

## License
[MIT](LICENSE)