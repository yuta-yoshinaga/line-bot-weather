package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/domain"

// OpenWeatherMapRepositoryIF 天気情報取得リポジトリインタフェース
type OpenWeatherMapRepositoryIF interface {
	GetCurrentWeather(lat, lon string) *domain.CurrentWeather
	GetForecast(lat, lon string, count int) *domain.Forecast
}
