package presenter

import (
	"testing"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

	"github.com/stretchr/testify/assert"
)

// TestWeatherPresenter_GetWeatherText GetWeatherTextのテスト
func TestWeatherPresenter_GetWeatherText(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		weatherPresenter := NewWeatherPresenter()
		currentWeather := &usecasepresenter.WeatherOutput{
			Weather: &domain.CurrentWeather{
				Name: "東京都",
				Weather: []domain.Weather{
					{Description: "晴れ"},
				},
				Main: domain.Main{
					Temp:    12.3,
					TempMax: 22.2,
					TempMin: 11.1,
				},
			},
		}
		res := weatherPresenter.GetWeatherText(currentWeather)
		assert.Equal(t, "東京都の本日の天気は晴れ。現在の気温は12.3°、最高気温は22.2°、最低気温は11.1°です。", res)
	})
	t.Run("failed", func(t *testing.T) {
		weatherPresenter := NewWeatherPresenter()
		res := weatherPresenter.GetWeatherText(nil)
		assert.Equal(t, "天気を取得できませんでした。時間をおいてお試しください。", res)
	})
	t.Run("failed", func(t *testing.T) {
		weatherPresenter := NewWeatherPresenter()
		currentWeather := &usecasepresenter.WeatherOutput{
			Weather: nil,
		}
		res := weatherPresenter.GetWeatherText(currentWeather)
		assert.Equal(t, "天気を取得できませんでした。時間をおいてお試しください。", res)
	})
	t.Run("failed", func(t *testing.T) {
		weatherPresenter := NewWeatherPresenter()
		currentWeather := &usecasepresenter.WeatherOutput{
			Weather: &domain.CurrentWeather{
				Weather: []domain.Weather{},
			},
		}
		res := weatherPresenter.GetWeatherText(currentWeather)
		assert.Equal(t, "天気を取得できませんでした。時間をおいてお試しください。", res)
	})
}
