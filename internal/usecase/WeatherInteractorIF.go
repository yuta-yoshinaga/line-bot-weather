package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

// WeatherInteractorIF returns weather reply text or the corresponding structured report.
type WeatherInteractorIF interface {
	// GetWeather returns the reply text for the supplied request.
	GetWeather(input *WeatherInput) string
	// GetWeatherReport returns reply text and optional card data for the supplied request.
	GetWeatherReport(input *WeatherInput) *presenter.WeatherReport
}
