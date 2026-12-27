package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/domain"

// OpenWeatherMapRepositoryIF retrieves current weather and forecast data for coordinates.
type OpenWeatherMapRepositoryIF interface {
	// GetCurrentWeather returns current weather, or nil when retrieval fails.
	GetCurrentWeather(lat, lon string) *domain.CurrentWeather
	// GetForecast returns up to count three-hour forecast entries, or nil when retrieval fails.
	GetForecast(lat, lon string, count int) *domain.Forecast
}
