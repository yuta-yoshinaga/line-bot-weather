package presenter

import (
	"strconv"
	"testing"
	"time"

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

func TestWeatherPresenter_TomorrowAndUmbrella(t *testing.T) {
	for _, tc := range []struct {
		pop    float64
		advice string
	}{
		{0.29, "傘はなくても大丈夫そうです。"}, {0.30, "折りたたみ傘があると安心です。"}, {0.49, "折りたたみ傘があると安心です。"}, {0.50, "傘を持っていくのがおすすめです。"},
	} {
		out := &usecasepresenter.WeatherOutput{Name: "大阪府（大阪市）", Tomorrow: true, Umbrella: true, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9}, Pop: tc.pop, Dt: 1, Weather: []domain.Weather{{Description: "晴れ"}}}, {Main: domain.ForecastMain{Temp: 3}, Pop: .1}}}}
		assert.Equal(t, "明日の大阪府（大阪市）の昼の天気は晴れ、最高気温は9°、最低気温は3°、降水確率は最大"+map[float64]string{.29: "29", .30: "30", .49: "49", .50: "50"}[tc.pop]+"%です。\n"+tc.advice, NewWeatherPresenter().GetWeatherText(out))
	}
	out := &usecasepresenter.WeatherOutput{Name: "大阪府（大阪市）", Tomorrow: true, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9}, Pop: .4}}}}
	assert.Equal(t, "明日の大阪府（大阪市）の最高気温は9°、最低気温は9°、降水確率は最大40%です。", NewWeatherPresenter().GetWeatherText(out))
	assert.Equal(t, weatherUnavailableText, NewWeatherPresenter().GetWeatherText(&usecasepresenter.WeatherOutput{Tomorrow: true}))
	assert.Equal(t, weatherUnavailableText, NewWeatherPresenter().GetWeatherText(&usecasepresenter.WeatherOutput{Tomorrow: true, Forecast: &domain.Forecast{}}))

	current := &usecasepresenter.WeatherOutput{Umbrella: true, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: 701, Description: "霧"}, {ID: 500, Description: "雨"}}}}
	assert.Equal(t, "大阪の現在の天気は霧、気温は0°です。\n傘を持っていくのがおすすめです。", NewWeatherPresenter().GetWeatherText(current))
	current.Weather.Weather = []domain.Weather{{ID: 800, Description: "晴れ"}}
	assert.Equal(t, "大阪の現在の天気は晴れ、気温は0°です。\n予報を取得できなかったため、傘が必要かはわかりません。", NewWeatherPresenter().GetWeatherText(current))

	current.Tomorrow = true
	current.Forecast = &domain.Forecast{List: []domain.ForecastEntry{{Dt: time.Date(2025, 1, 2, 9, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix(), Weather: []domain.Weather{{Description: "朝"}}, Main: domain.ForecastMain{Temp: 4}}, {Dt: time.Date(2025, 1, 2, 12, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix(), Weather: []domain.Weather{{Description: "昼"}}, Main: domain.ForecastMain{Temp: 7}}}}
	assert.Contains(t, NewWeatherPresenter().GetWeatherText(current), "昼の天気は昼、最高気温は7°、最低気温は4°")
}

func TestWeatherPresenter_CurrentUmbrellaForecast(t *testing.T) {
	t.Run("forecast rain and snow IDs recommend an umbrella for today", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Umbrella: true, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0, Weather: []domain.Weather{{ID: 600}}}}}}
		assert.Contains(t, NewWeatherPresenter().GetWeatherText(out), "\n折りたたみ傘があると安心です。")
	})
	t.Run("forecast rain ID recommends an umbrella tomorrow under 30 percent", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Umbrella: true, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: .2, Weather: []domain.Weather{{ID: 500, Description: "雨"}}}}}}
		assert.Contains(t, NewWeatherPresenter().GetWeatherText(out), "\n折りたたみ傘があると安心です。")
	})
	t.Run("50 percent remains recommended tomorrow with forecast rain", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Umbrella: true, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: .5, Weather: []domain.Weather{{ID: 500, Description: "雨"}}}}}}
		assert.Contains(t, NewWeatherPresenter().GetWeatherText(out), "\n傘を持っていくのがおすすめです。")
	})
	for _, tc := range []struct {
		pop  float64
		want string
	}{{.29, "傘はなくても大丈夫そうです。"}, {.30, "折りたたみ傘があると安心です。"}, {.49, "折りたたみ傘があると安心です。"}, {.50, "傘を持っていくのがおすすめです。"}} {
		t.Run(strconv.FormatFloat(tc.pop, 'f', 2, 64), func(t *testing.T) {
			out := &usecasepresenter.WeatherOutput{Umbrella: true, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: tc.pop}}}}
			assert.Contains(t, NewWeatherPresenter().GetWeatherText(out), "\n"+tc.want)
		})
	}
	for _, id := range []int{199, 200, 699, 700} {
		t.Run(strconv.Itoa(id), func(t *testing.T) {
			out := &usecasepresenter.WeatherOutput{Umbrella: true, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: id, Description: "天気"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0}}}}
			got := NewWeatherPresenter().GetWeatherText(out)
			wantAdvice := "傘はなくても大丈夫そうです。"
			if id >= 200 && id <= 699 {
				wantAdvice = "傘を持っていくのがおすすめです。"
			}
			assert.Contains(t, got, "\n"+wantAdvice)
		})
	}
	t.Run("currently raining with zero forecast probability", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Umbrella: true, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: 500, Description: "雨"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0}}}}
		assert.Contains(t, NewWeatherPresenter().GetWeatherText(out), "\n傘を持っていくのがおすすめです。")
	})
	t.Run("tomorrow uses forecast weather only", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Weather: &domain.CurrentWeather{Weather: []domain.Weather{{Description: "雨"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0, Weather: []domain.Weather{{Description: "晴れ"}}}}}}
		assert.Equal(t, "明日の大阪の昼の天気は晴れ、最高気温は0°、最低気温は0°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	noWeather := &usecasepresenter.WeatherOutput{Umbrella: true, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: .8}}}}
	assert.Equal(t, weatherUnavailableText, NewWeatherPresenter().GetWeatherText(noWeather))

	noAdvice := &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: .8}}}}
	assert.NotContains(t, NewWeatherPresenter().GetWeatherText(noAdvice), "傘")
	tomorrow := &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Umbrella: true, Weather: &domain.CurrentWeather{Weather: []domain.Weather{{Description: "雨"}}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0, Weather: []domain.Weather{{Description: "晴れ"}}}}}}
	assert.NotContains(t, NewWeatherPresenter().GetWeatherText(tomorrow), "おすすめ")
}
