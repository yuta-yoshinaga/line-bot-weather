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
		assert.Equal(t, "東京都の現在の天気は晴れ、気温は12°です。", res)
	})
	t.Run("forecast includes current temperature and rounded probability", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{
			Weather:  &domain.CurrentWeather{Name: "東京都", Weather: []domain.Weather{{Description: "薄い雲"}}, Main: domain.Main{Temp: 10}},
			Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9.1}, Pop: 0.355}, {Main: domain.ForecastMain{Temp: 3.2}, Pop: 0.2}}},
		}
		assert.Equal(t, "東京都の現在の天気は薄い雲、気温は10°です。\nこれから24時間の最高気温は10°、最低気温は3°、降水確率は最大36%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("current temperature above forecast", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: 20}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9.1}, Pop: 0}}}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は20°です。\nこれから24時間の最高気温は20°、最低気温は9°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("current temperature below forecast and probability 100", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: -2}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 1}, Pop: 1}}}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は-2°です。\nこれから24時間の最高気温は1°、最低気温は-2°、降水確率は最大100%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("temperatures are rounded to whole degrees", func(t *testing.T) {
		for _, tc := range []struct {
			temp float64
			want string
		}{{7.26, "7"}, {7.5, "8"}, {0.89, "1"}, {0.4, "0"}, {-0.4, "0"}, {-0.5, "-1"}, {-2.6, "-3"}, {0, "0"}} {
			out := &usecasepresenter.WeatherOutput{
				Weather:  &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: tc.temp}},
				Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: tc.temp}}}},
			}
			assert.Equal(t, "Xの現在の天気は晴れ、気温は"+tc.want+"°です。\nこれから24時間の最高気温は"+tc.want+"°、最低気温は"+tc.want+"°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
		}
	})
	t.Run("empty forecast is left out", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: 5}}, Forecast: &domain.Forecast{}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は5°です。", NewWeatherPresenter().GetWeatherText(out))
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
