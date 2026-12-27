package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

// WeatherInteractorIF 天気情報取得インプットインタフェース
type WeatherInteractorIF interface {
	GetWeather(input *WeatherInput) string
	GetWeatherReport(input *WeatherInput) *presenter.WeatherReport
}
