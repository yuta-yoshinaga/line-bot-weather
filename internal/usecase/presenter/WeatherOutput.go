package presenter

import (
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
)

// WeatherOutput contains the weather data and display options passed to a presenter.
type WeatherOutput struct {
	Weather       *domain.CurrentWeather // Current conditions; nil when unavailable or not requested.
	Forecast      *domain.Forecast       // Forecast entries for the requested day, when available.
	Name          string                 // Place name displayed in the reply.
	Day           int                    // Requested days ahead; zero or less denotes current weather.
	Umbrella      UmbrellaAdvice         // Umbrella guidance derived from current conditions and forecast.
	Location      *time.Location         // Time zone used to group forecast entries by date; nil means JST.
	Week          []*domain.Forecast     // Forecast entries grouped by date for the weekly reply.
	WeekFromToday bool                   // Whether the first weekly forecast includes today.
}
