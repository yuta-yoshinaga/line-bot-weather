package presenter

import (
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
)

// WeatherOutput 天気情報取得アウトプットデータ
type WeatherOutput struct {
	Weather       *domain.CurrentWeather
	Forecast      *domain.Forecast
	Name          string
	Day           int
	Umbrella      UmbrellaAdvice
	Location      *time.Location
	Week          []*domain.Forecast
	WeekFromToday bool
}
