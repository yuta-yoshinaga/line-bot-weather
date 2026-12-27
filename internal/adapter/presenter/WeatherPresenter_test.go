package presenter

import (
	"strconv"
	"testing"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWeatherPresenterWeekReport(t *testing.T) {
	at := time.Date(2025, 1, 6, 12, 0, 0, 0, time.UTC).Unix()
	forecast := &domain.Forecast{List: []domain.ForecastEntry{{Dt: at, Main: domain.ForecastMain{Temp: 9.4}, Pop: .4, Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}}}
	report := NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Name: "大阪府（大阪市）", Week: []*domain.Forecast{forecast, nil}})
	require.NotNil(t, report.Card)
	assert.Equal(t, "大阪府（大阪市）の5日間の天気です。\n1/6（月） 晴れ 最高9° 最低9° 降水40%", report.Text)
	assert.Equal(t, "5日間の天気", report.Card.Title)
	assert.Equal(t, []usecasepresenter.DayForecast{{Date: "1/6（月）", Kind: usecasepresenter.Sunny, High: "9°", Low: "9°", Pop: "40%"}}, report.Card.Days)
	failed := NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Name: "大阪", Week: []*domain.Forecast{nil}})
	assert.Equal(t, weatherUnavailableText, failed.Text)
	assert.Nil(t, failed.Card)
}

func TestWeatherPresenterWeekReportUsesSharedDailyValues(t *testing.T) {
	location := time.FixedZone("JST", 9*60*60)
	makeEntry := func(year int, month time.Month, day, hour int, temp, pop float64, weather []domain.Weather) domain.ForecastEntry {
		return domain.ForecastEntry{Dt: time.Date(year, month, day, hour, 0, 0, 0, location).Unix(), Main: domain.ForecastMain{Temp: temp}, Pop: pop, Weather: weather}
	}
	week := []*domain.Forecast{
		{List: []domain.ForecastEntry{makeEntry(2026, time.December, 31, 6, 2, .1, []domain.Weather{{ID: 800, Description: "晴れ"}}), makeEntry(2026, time.December, 31, 13, 11, .7, []domain.Weather{{ID: 500, Description: "雨"}})}},
		{},
		{List: []domain.ForecastEntry{makeEntry(2027, time.January, 1, 12, 4, .2, nil)}},
	}
	report := NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Name: "大阪", Location: location, Week: week})
	require.NotNil(t, report.Card)
	assert.Equal(t, "大阪の5日間の天気です。\n12/31（木） 雨 最高11° 最低2° 降水70%\n1/1（金） 最高4° 最低4° 降水20%", report.Text)
	assert.Equal(t, []usecasepresenter.DayForecast{
		{Date: "12/31（木）", Kind: usecasepresenter.Rain, High: "11°", Low: "2°", Pop: "70%"},
		{Date: "1/1（金）", Kind: usecasepresenter.Unknown, High: "4°", Low: "4°", Pop: "20%"},
	}, report.Card.Days)
}

// TestWeatherPresenter_GetWeatherText GetWeatherTextのテスト
func TestWeatherPresenter_GetWeatherText(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		weatherPresenter := NewWeatherPresenter()
		currentWeather := &usecasepresenter.WeatherOutput{
			Name: "東京都",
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
		assert.Equal(t, "東京都の現在の天気は晴れ、気温は12°（体感0°）、湿度0%、風速0m/sです。", res)
	})
	t.Run("forecast includes current temperature and rounded probability", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{
			Name:     "東京都",
			Weather:  &domain.CurrentWeather{Name: "東京都", Weather: []domain.Weather{{Description: "薄い雲"}}, Main: domain.Main{Temp: 10}},
			Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9.1}, Pop: 0.355}, {Main: domain.ForecastMain{Temp: 3.2}, Pop: 0.2}}},
		}
		assert.Equal(t, "東京都の現在の天気は薄い雲、気温は10°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は10°、最低気温は3°、降水確率は最大36%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("current temperature above forecast", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "X", Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: 20}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9.1}, Pop: 0}}}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は20°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は20°、最低気温は9°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("current temperature below forecast and probability 100", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "X", Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: -2}}, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 1}, Pop: 1}}}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は-2°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は1°、最低気温は-2°、降水確率は最大100%です。", NewWeatherPresenter().GetWeatherText(out))
	})
	t.Run("temperatures are rounded to whole degrees", func(t *testing.T) {
		for _, tc := range []struct {
			temp float64
			want string
		}{{7.26, "7"}, {7.5, "8"}, {0.89, "1"}, {0.4, "0"}, {-0.4, "0"}, {-0.5, "-1"}, {-2.6, "-3"}, {0, "0"}} {
			out := &usecasepresenter.WeatherOutput{
				Name:     "X",
				Weather:  &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: tc.temp}},
				Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: tc.temp}}}},
			}
			assert.Equal(t, "Xの現在の天気は晴れ、気温は"+tc.want+"°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は"+tc.want+"°、最低気温は"+tc.want+"°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
		}
	})
	t.Run("empty forecast is left out", func(t *testing.T) {
		out := &usecasepresenter.WeatherOutput{Name: "X", Weather: &domain.CurrentWeather{Name: "X", Weather: []domain.Weather{{Description: "晴れ"}}, Main: domain.Main{Temp: 5}}, Forecast: &domain.Forecast{}}
		assert.Equal(t, "Xの現在の天気は晴れ、気温は5°（体感0°）、湿度0%、風速0m/sです。", NewWeatherPresenter().GetWeatherText(out))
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

func TestWeatherPresenter_TomorrowText(t *testing.T) {
	out := &usecasepresenter.WeatherOutput{Name: "大阪府（大阪市）", Day: 1, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 9}, Pop: .4, Dt: time.Date(2025, 1, 2, 12, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix(), Weather: []domain.Weather{{Description: "昼"}}}, {Main: domain.ForecastMain{Temp: 3}, Pop: .1}}}}
	assert.Equal(t, "明日の大阪府（大阪市）の昼の天気は昼、最高気温は9°、最低気温は3°、降水確率は最大40%です。", NewWeatherPresenter().GetWeatherText(out))
	assert.Equal(t, weatherUnavailableText, NewWeatherPresenter().GetWeatherText(&usecasepresenter.WeatherOutput{Day: 1}))
	assert.Equal(t, weatherUnavailableText, NewWeatherPresenter().GetWeatherText(&usecasepresenter.WeatherOutput{Day: 1, Forecast: &domain.Forecast{}}))
}

func TestWeatherPresenter_DayNamesAndDates(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	for _, tc := range []struct {
		day   int
		at    time.Time
		label string
	}{
		{1, time.Date(2025, 12, 29, 12, 0, 0, 0, jst), "明日"},
		{2, time.Date(2025, 12, 30, 12, 0, 0, 0, jst), "明後日（12月30日）"},
		{3, time.Date(2025, 12, 31, 12, 0, 0, 0, jst), "3日後（12月31日）"},
		{4, time.Date(2026, 1, 1, 12, 0, 0, 0, jst), "4日後（1月1日）"},
	} {
		out := &usecasepresenter.WeatherOutput{Name: "大阪府（大阪市）", Day: tc.day, Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Dt: tc.at.Unix(), Main: domain.ForecastMain{Temp: 9}, Pop: .4, Weather: []domain.Weather{{Description: "晴れ"}}}, {Main: domain.ForecastMain{Temp: 3}}}}}
		want := tc.label + "の大阪府（大阪市）の昼の天気は晴れ、最高気温は9°、最低気温は3°、降水確率は最大40%です。"
		assert.Equal(t, want, NewWeatherPresenter().GetWeatherText(out))
	}
}

func TestWeatherPresenter_CurrentFeelsLikeHumidityAndWind(t *testing.T) {
	out := &usecasepresenter.WeatherOutput{Name: "東京都", Weather: &domain.CurrentWeather{Weather: []domain.Weather{{Description: "薄い雲"}}, Main: domain.Main{Temp: 9.4, FeelsLike: -0.4, Humidity: 45}, Wind: domain.Wind{Speed: 2.6}}}
	assert.Equal(t, "東京都の現在の天気は薄い雲、気温は9°（体感0°）、湿度45%、風速3m/sです。", NewWeatherPresenter().GetWeatherText(out))
}

func TestWeatherPresenter_TomorrowDaytimeWeather(t *testing.T) {
	entry := func(hour int, temp float64, descriptions ...string) domain.ForecastEntry {
		at := time.Date(2025, 1, 2, hour, 0, 0, 0, time.FixedZone("JST", 9*60*60))
		weather := []domain.Weather{}
		for _, description := range descriptions {
			weather = append(weather, domain.Weather{Description: description})
		}
		return domain.ForecastEntry{Dt: at.Unix(), Main: domain.ForecastMain{Temp: temp}, Weather: weather}
	}
	for _, tc := range []struct {
		name    string
		entries []domain.ForecastEntry
		want    string
	}{
		{"noon is chosen", []domain.ForecastEntry{entry(9, 4, "朝"), entry(12, 7, "昼"), entry(15, 6, "夕方")}, "昼の天気は昼、最高気温は7°、最低気温は4°"},
		{"nearest entry with a description", []domain.ForecastEntry{entry(6, 4, "早朝"), entry(12, 7), entry(15, 6, "夕方")}, "昼の天気は夕方、最高気温は7°、最低気温は4°"},
		{"no description", []domain.ForecastEntry{entry(12, 7)}, "最高気温は7°、最低気温は7°"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := &usecasepresenter.WeatherOutput{Name: "大阪", Day: 1, Forecast: &domain.Forecast{List: tc.entries}}
			assert.Equal(t, "明日の大阪の"+tc.want+"、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
		})
	}
}

func TestWeatherPresenter_UmbrellaFollowsForecast(t *testing.T) {
	forecast := &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 3}, Pop: .4}}}
	today := &usecasepresenter.WeatherOutput{Name: "大阪", Umbrella: usecasepresenter.UmbrellaFolding, Weather: &domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}, Forecast: forecast}
	assert.Equal(t, "折りたたみ傘があると安心です。\n大阪の現在の天気は晴れ、気温は0°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は3°、最低気温は0°、降水確率は最大40%です。", NewWeatherPresenter().GetWeatherText(today))
	tomorrow := &usecasepresenter.WeatherOutput{Name: "大阪", Day: 1, Umbrella: usecasepresenter.UmbrellaFolding, Forecast: forecast}
	assert.Equal(t, "折りたたみ傘があると安心です。\n明日の大阪の最高気温は3°、最低気温は3°、降水確率は最大40%です。", NewWeatherPresenter().GetWeatherText(tomorrow))
}

func TestWeatherPresenter_GetWeatherReport(t *testing.T) {
	weatherPresenter := NewWeatherPresenter()
	output := &usecasepresenter.WeatherOutput{
		Name: "大阪府（大阪市）", Weather: &domain.CurrentWeather{Weather: []domain.Weather{{ID: 800, Description: "晴れ", Icon: "01d"}}, Main: domain.Main{Temp: 7.4, FeelsLike: 6.4, Humidity: 45}, Wind: domain.Wind{Speed: 3.2}},
		Forecast: &domain.Forecast{List: []domain.ForecastEntry{{Main: domain.ForecastMain{Temp: 8.6}, Pop: .4}}},
	}
	report := weatherPresenter.GetWeatherReport(output)
	assert.Equal(t, weatherPresenter.GetWeatherText(output), report.Text)
	require.NotNil(t, report.Card)
	assert.Equal(t, usecasepresenter.WeatherCard{Title: "今の天気", Place: "大阪府（大阪市）", Umbrella: usecasepresenter.UmbrellaNone, Kind: usecasepresenter.Sunny, Condition: "晴れ", Temp: "7°", Details: []usecasepresenter.CardItem{{Label: "体感", Value: "6°"}, {Label: "湿度", Value: "45%"}, {Label: "風速", Value: "3m/s"}}, Forecast: []usecasepresenter.CardItem{{Label: "最高", Value: "9°"}, {Label: "最低", Value: "7°"}, {Label: "降水確率", Value: "40%"}}, ForecastTitle: "これから24時間"}, *report.Card)
}

func TestWeatherPresenter_WeatherKindBoundaries(t *testing.T) {
	tests := []struct {
		id   int
		icon string
		want usecasepresenter.WeatherKind
	}{{199, "", usecasepresenter.Unknown}, {200, "", usecasepresenter.Thunder}, {299, "", usecasepresenter.Thunder}, {300, "", usecasepresenter.Rain}, {500, "", usecasepresenter.Rain}, {599, "", usecasepresenter.Rain}, {600, "", usecasepresenter.Snow}, {699, "", usecasepresenter.Snow}, {700, "", usecasepresenter.Fog}, {799, "", usecasepresenter.Fog}, {800, "01d", usecasepresenter.Sunny}, {800, "01n", usecasepresenter.ClearNight}, {801, "", usecasepresenter.PartlyCloudy}, {802, "", usecasepresenter.PartlyCloudy}, {803, "", usecasepresenter.Cloudy}, {804, "", usecasepresenter.Cloudy}, {805, "", usecasepresenter.Unknown}}
	for _, tc := range tests {
		t.Run(strconv.Itoa(tc.id)+tc.icon, func(t *testing.T) {
			out := &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Weather: []domain.Weather{{ID: tc.id, Icon: tc.icon}}}}
			assert.Equal(t, tc.want, NewWeatherPresenter().GetWeatherReport(out).Card.Kind)
		})
	}
}

func TestWeatherPresenter_DayReportTitlesAndCardValues(t *testing.T) {
	location := time.FixedZone("test", -5*60*60)
	start := time.Date(2025, 12, 31, 13, 0, 0, 0, location)
	for day := 1; day <= 4; day++ {
		at := start.AddDate(0, 0, day)
		entries := []domain.ForecastEntry{{Dt: at.Add(-time.Hour).Unix(), Main: domain.ForecastMain{Temp: 2.6}, Pop: .4}, {Dt: at.Add(time.Hour).Unix(), Main: domain.ForecastMain{Temp: 8.5}, Pop: .2, Weather: []domain.Weather{{ID: 801, Description: "薄い雲"}}}}
		out := &usecasepresenter.WeatherOutput{Name: "場所", Day: day, Location: location, Forecast: &domain.Forecast{List: entries}}
		report := NewWeatherPresenter().GetWeatherReport(out)
		require.NotNil(t, report.Card)
		assert.Equal(t, []string{"", "明日 1/1（木）", "明後日 1/2（金）", "3日後 1/3（土）", "4日後 1/4（日）"}[day], report.Card.Title)
		assert.Equal(t, "場所", report.Card.Place)
		assert.Equal(t, usecasepresenter.PartlyCloudy, report.Card.Kind)
		assert.Equal(t, "薄い雲", report.Card.Condition)
		assert.Empty(t, report.Card.Temp)
		assert.Empty(t, report.Card.Details)
		assert.Empty(t, report.Card.ForecastTitle)
		assert.Equal(t, []usecasepresenter.CardItem{{Label: "最高", Value: "9°"}, {Label: "最低", Value: "3°"}, {Label: "降水確率", Value: "40%"}}, report.Card.Forecast)
	}
}

func TestWeatherPresenter_ReportUnavailableAndUmbrellaAnswers(t *testing.T) {
	for _, advice := range []usecasepresenter.UmbrellaAdvice{usecasepresenter.UmbrellaNotNeeded, usecasepresenter.UmbrellaFolding, usecasepresenter.UmbrellaNeeded, usecasepresenter.UmbrellaUnknown} {
		out := &usecasepresenter.WeatherOutput{Umbrella: advice, Weather: &domain.CurrentWeather{Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}}
		report := NewWeatherPresenter().GetWeatherReport(out)
		assert.Equal(t, umbrellaText(advice), report.Card.Answer)
		assert.Equal(t, advice, report.Card.Umbrella)
	}
	assert.Nil(t, NewWeatherPresenter().GetWeatherReport(nil).Card)
	assert.Nil(t, NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Day: 1}).Card)
}

func TestWeatherPresenter_UmbrellaIsFirstLine(t *testing.T) {
	out := &usecasepresenter.WeatherOutput{Name: "大阪", Umbrella: usecasepresenter.UmbrellaNeeded, Weather: &domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}}
	assert.Equal(t, "傘を持っていくのがおすすめです。\n大阪の現在の天気は晴れ、気温は0°（体感0°）、湿度0%、風速0m/sです。", NewWeatherPresenter().GetWeatherText(out))
}

func TestWeatherPresenter_UmbrellaAdviceText(t *testing.T) {
	for _, tc := range []struct {
		advice usecasepresenter.UmbrellaAdvice
		want   string
	}{
		{usecasepresenter.UmbrellaNone, ""},
		{usecasepresenter.UmbrellaNotNeeded, "傘はなくても大丈夫そうです。"},
		{usecasepresenter.UmbrellaFolding, "折りたたみ傘があると安心です。"},
		{usecasepresenter.UmbrellaNeeded, "傘を持っていくのがおすすめです。"},
		{usecasepresenter.UmbrellaUnknown, "予報を取得できなかったため、傘が必要かはわかりません。"},
	} {
		out := &usecasepresenter.WeatherOutput{Umbrella: tc.advice, Weather: &domain.CurrentWeather{Name: "大阪", Weather: []domain.Weather{{Description: "晴れ"}}}}
		got := NewWeatherPresenter().GetWeatherText(out)
		if tc.want == "" {
			assert.NotContains(t, got, "傘")
		} else {
			assert.Contains(t, got, tc.want)
		}
	}
}

func TestWeatherPresenter_UsesLocationForDaytimeAndDate(t *testing.T) {
	location := time.FixedZone("UTC-5", -5*60*60)
	entries := []domain.ForecastEntry{
		{Dt: time.Date(2025, 12, 29, 16, 0, 0, 0, time.UTC).Unix(), Main: domain.ForecastMain{Temp: 3}, Weather: []domain.Weather{{Description: "朝"}}},
		{Dt: time.Date(2025, 12, 29, 17, 0, 0, 0, time.UTC).Unix(), Main: domain.ForecastMain{Temp: 9}, Weather: []domain.Weather{{Description: "昼"}}},
	}
	out := &usecasepresenter.WeatherOutput{Name: "場所", Day: 2, Location: location, Forecast: &domain.Forecast{List: entries}}
	assert.Equal(t, "明後日（12月29日）の場所の昼の天気は昼、最高気温は9°、最低気温は3°、降水確率は最大0%です。", NewWeatherPresenter().GetWeatherText(out))
}
