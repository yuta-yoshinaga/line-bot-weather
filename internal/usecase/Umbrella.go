package usecase

import (
	"math"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// umbrellaAdvice は現在の天気と予報から傘の案内種別を決める。
func umbrellaAdvice(weather *domain.CurrentWeather, forecast *domain.Forecast) presenter.UmbrellaAdvice {
	if weather != nil {
		for _, condition := range weather.Weather {
			if condition.IsRainOrSnow() {
				return presenter.UmbrellaNeeded
			}
		}
	}
	if forecast == nil || len(forecast.List) == 0 {
		return presenter.UmbrellaUnknown
	}
	maxPop := 0.0
	rainOrSnow := false
	for _, entry := range forecast.List {
		maxPop = max(maxPop, entry.Pop)
		for _, condition := range entry.Weather {
			rainOrSnow = rainOrSnow || condition.IsRainOrSnow()
		}
	}
	pop := int(math.Round(maxPop * 100))
	if rainOrSnow && pop < 30 {
		pop = 30
	}
	if pop >= 50 {
		return presenter.UmbrellaNeeded
	}
	if pop >= 30 {
		return presenter.UmbrellaFolding
	}
	return presenter.UmbrellaNotNeeded
}
