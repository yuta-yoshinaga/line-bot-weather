package presenter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

var hourlyJST = time.FixedZone("JST", 9*60*60)

type hourlyEntry struct {
	id   int
	temp float64
	pop  float64
}

// hourlyEntries は、start から 3 時間ごとの予報を作る。
func hourlyEntries(start time.Time, entries ...hourlyEntry) []domain.ForecastEntry {
	list := make([]domain.ForecastEntry, 0, len(entries))
	for i, entry := range entries {
		list = append(list, domain.ForecastEntry{
			Dt: start.Add(time.Duration(i) * 3 * time.Hour).Unix(), Main: domain.ForecastMain{Temp: entry.temp}, Pop: entry.pop,
			Weather: []domain.Weather{{ID: entry.id, Description: "予報"}},
		})
	}
	return list
}

func hourlyNow(at time.Time, id int, timezone *int, entries []domain.ForecastEntry) *usecasepresenter.WeatherOutput {
	return &usecasepresenter.WeatherOutput{
		Name:     "大阪",
		Weather:  &domain.CurrentWeather{Dt: int(at.Unix()), Weather: []domain.Weather{{ID: id, Description: "今"}}, Main: domain.Main{Temp: 6}},
		Forecast: &domain.Forecast{City: domain.City{Timezone: timezone}, List: entries},
	}
}

func TestCurrentReportHasNextEighteenHours(t *testing.T) {
	now := time.Date(2026, 12, 28, 16, 20, 0, 0, hourlyJST)
	entries := hourlyEntries(time.Date(2026, 12, 28, 18, 0, 0, 0, hourlyJST),
		hourlyEntry{800, 9.4, 0}, hourlyEntry{803, 7.6, .154}, hourlyEntry{500, 6, .6}, hourlyEntry{600, 1, .8}, hourlyEntry{200, 2, 1}, hourlyEntry{701, 4, .1}, hourlyEntry{800, 8, 0}, hourlyEntry{800, 9, 0})
	report := NewWeatherPresenter().GetWeatherReport(hourlyNow(now, 800, nil, entries))
	require.NotNil(t, report.Card)
	assert.Equal(t, []usecasepresenter.HourForecast{
		{Time: "18時", Kind: usecasepresenter.Sunny, Temp: "9°", Pop: "0%"},
		{Time: "21時", Kind: usecasepresenter.Cloudy, Temp: "8°", Pop: "15%"},
		{Time: "0時", Kind: usecasepresenter.Rain, Temp: "6°", Pop: "60%"},
		{Time: "3時", Kind: usecasepresenter.Snow, Temp: "1°", Pop: "80%"},
		{Time: "6時", Kind: usecasepresenter.Thunder, Temp: "2°", Pop: "100%"},
		{Time: "9時", Kind: usecasepresenter.Fog, Temp: "4°", Pop: "10%"},
	}, report.Card.Hours)
	assert.Equal(t, "明日の0時ごろから雨の見込みです。", report.Card.Note)
	assert.Equal(t, "大阪の現在の天気は今、気温は6°（体感0°）、湿度0%、風速0m/sです。\nこれから24時間の最高気温は9°、最低気温は1°、降水確率は最大100%です。\n明日の0時ごろから雨の見込みです。", report.Text)
}

func TestRainNoteForCurrentReport(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, hourlyJST)
	noon := time.Date(2026, 12, 28, 12, 0, 0, 0, hourlyJST)
	sunny := hourlyEntry{800, 9, 0}
	for _, tc := range []struct {
		name    string
		current int
		entries []hourlyEntry
		want    string
	}{
		{"rain today", 800, []hourlyEntry{sunny, {500, 9, .5}, {502, 9, .9}}, "15時ごろから雨の見込みです。"},
		{"snow today", 803, []hourlyEntry{{601, 0, .5}}, "12時ごろから雪の見込みです。"},
		{"thunderstorm is rain", 800, []hourlyEntry{{211, 9, .5}}, "12時ごろから雨の見込みです。"},
		{"30 percent counts", 800, []hourlyEntry{{500, 9, .3}}, "12時ごろから雨の可能性があります。"},
		{"below 50 percent is only possible", 800, []hourlyEntry{{600, 0, .494}}, "12時ごろから雪の可能性があります。"},
		{"unlikely rain is skipped", 800, []hourlyEntry{{500, 9, .29}, sunny, {500, 9, .4}}, "18時ごろから雨の可能性があります。"},
		{"no rain", 800, []hourlyEntry{sunny, sunny}, ""},
		{"already raining", 500, []hourlyEntry{{500, 9, .9}}, ""},
		{"last of the 24 hours", 800, []hourlyEntry{sunny, sunny, sunny, sunny, sunny, sunny, sunny, {500, 9, .5}}, "明日の9時ごろから雨の見込みです。"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := NewWeatherPresenter().GetWeatherReport(hourlyNow(now, tc.current, nil, hourlyEntries(noon, tc.entries...)))
			require.NotNil(t, report.Card)
			assert.Equal(t, tc.want, report.Card.Note)
			if tc.want == "" {
				assert.NotContains(t, report.Text, "ごろから")
			} else {
				assert.Contains(t, report.Text, "\n"+tc.want)
			}
		})
	}
}

func TestCurrentReportUsesLocalHours(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		first  string
		note   string
	}{
		{"UTC", 0, "18時", "18時ごろから雨の見込みです。"},
		{"Kuala Lumpur", 8 * 60 * 60, "2時", "明日の2時ごろから雨の見込みです。"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Date(2026, 12, 28, 15, 30, 0, 0, time.UTC)
			entries := hourlyEntries(time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC), hourlyEntry{500, 28, .9})
			report := NewWeatherPresenter().GetWeatherReport(hourlyNow(now, 800, &tc.offset, entries))
			require.Len(t, report.Card.Hours, 1)
			assert.Equal(t, tc.first, report.Card.Hours[0].Time)
			assert.Equal(t, tc.note, report.Card.Note)
		})
	}
}

func TestDayReportHoursStartAtSix(t *testing.T) {
	midnight := time.Date(2026, 12, 29, 0, 0, 0, 0, hourlyJST)
	sunny := hourlyEntry{800, 9, 0}
	output := &usecasepresenter.WeatherOutput{Name: "大阪", Day: 1, Forecast: &domain.Forecast{List: hourlyEntries(midnight, sunny, sunny, sunny, sunny, sunny, hourlyEntry{500, 8, .6}, sunny, sunny)}}
	report := NewWeatherPresenter().GetWeatherReport(output)
	require.NotNil(t, report.Card)
	times := []string{}
	for _, hour := range report.Card.Hours {
		times = append(times, hour.Time)
	}
	assert.Equal(t, []string{"6時", "9時", "12時", "15時", "18時", "21時"}, times)
	assert.Equal(t, "15時ごろから雨の見込みです。", report.Card.Note)
	assert.Equal(t, "明日の大阪の昼の天気は予報、最高気温は9°、最低気温は8°、降水確率は最大60%です。\n15時ごろから雨の見込みです。", report.Text)

	// 夜中から降る日は、夜中の時刻を伝える
	output.Forecast.List = hourlyEntries(midnight, hourlyEntry{500, 8, .6}, sunny, sunny)
	report = NewWeatherPresenter().GetWeatherReport(output)
	assert.Equal(t, "0時ごろから雨の見込みです。", report.Card.Note)
	require.Len(t, report.Card.Hours, 1)

	// 5 日目の終わりのように、6 時より前しかない日は表を出さない
	output.Forecast.List = hourlyEntries(midnight, sunny, sunny)
	assert.Empty(t, NewWeatherPresenter().GetWeatherReport(output).Card.Hours)
}

func TestDayReportUsesOutputLocation(t *testing.T) {
	location := time.FixedZone("forecast", 8*60*60)
	entries := hourlyEntries(time.Date(2026, 12, 29, 8, 0, 0, 0, location), hourlyEntry{500, 28, .6})
	report := NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Name: "KL", Day: 1, Location: location, Forecast: &domain.Forecast{List: entries}})
	require.Len(t, report.Card.Hours, 1)
	assert.Equal(t, "8時", report.Card.Hours[0].Time)
	assert.Equal(t, "8時ごろから雨の見込みです。", report.Card.Note)
}

func TestUmbrellaAnswerStaysFirst(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, hourlyJST)
	output := hourlyNow(now, 800, nil, hourlyEntries(time.Date(2026, 12, 28, 12, 0, 0, 0, hourlyJST), hourlyEntry{500, 9, .9}))
	output.Umbrella = usecasepresenter.UmbrellaNeeded
	report := NewWeatherPresenter().GetWeatherReport(output)
	assert.Regexp(t, `^傘を持っていくのがおすすめです。\n大阪の現在の天気は(?s:.*)\n12時ごろから雨の見込みです。$`, report.Text)
}

// 「霧と雨」のように天気が並ぶときは、どれかが雨なら雨とみなす。
func TestRainNoteReadsEveryCondition(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, hourlyJST)
	entries := hourlyEntries(time.Date(2026, 12, 28, 12, 0, 0, 0, hourlyJST), hourlyEntry{701, 9, .9})
	entries[0].Weather = append(entries[0].Weather, domain.Weather{ID: 601})
	output := hourlyNow(now, 701, nil, entries)
	assert.Equal(t, "12時ごろから雪の見込みです。", NewWeatherPresenter().GetWeatherReport(output).Card.Note)
	output.Weather.Weather = append(output.Weather.Weather, domain.Weather{ID: 500})
	assert.Empty(t, NewWeatherPresenter().GetWeatherReport(output).Card.Note)
}

// 時刻や天気のない予報でも、これまでの返信は返す。
func TestHoursNeedTimeAndWeather(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, hourlyJST)
	report := NewWeatherPresenter().GetWeatherReport(hourlyNow(now, 800, nil, []domain.ForecastEntry{{Pop: .9, Weather: []domain.Weather{{ID: 500}}}, {Dt: now.Unix(), Pop: .9}}))
	require.NotNil(t, report.Card)
	assert.Empty(t, report.Card.Hours)
	assert.Empty(t, report.Card.Note)
	assert.NotEmpty(t, report.Card.Forecast)
}

func TestWeekReportHasNoHours(t *testing.T) {
	entries := hourlyEntries(time.Date(2026, 12, 29, 12, 0, 0, 0, hourlyJST), hourlyEntry{500, 9, .9})
	report := NewWeatherPresenter().GetWeatherReport(&usecasepresenter.WeatherOutput{Name: "大阪", Week: []*domain.Forecast{{List: entries}}})
	require.NotNil(t, report.Card)
	assert.Empty(t, report.Card.Hours)
	assert.Empty(t, report.Card.Note)
	assert.NotContains(t, report.Text, "見込み")
}
