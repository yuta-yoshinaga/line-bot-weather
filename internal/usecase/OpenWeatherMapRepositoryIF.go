package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/domain"

// OpenWeatherMapRepositoryIF 天気情報取得リポジトリインタフェース
type OpenWeatherMapRepositoryIF interface {
	GetCurrentWeather(query string) *domain.CurrentWeather
	GetForecast(query string) *domain.Forecast
}
