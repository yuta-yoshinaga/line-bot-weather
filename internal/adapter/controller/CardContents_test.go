package controller

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adapterpresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/presenter"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// flexAllowed は Flex Message の仕様で決まっている値。ほかの値は LINE がメッセージごと拒否する
var flexAllowed = map[string][]any{
	"size":      {"xs", "sm", "md", "xxl", "kilo", "mega"},
	"layout":    {"vertical", "horizontal"},
	"align":     {"start", "center", "end"},
	"weight":    {"regular", "bold"},
	"spacing":   {"xs", "sm", "md"},
	"margin":    {"xs", "sm", "md"},
	"direction": {"ltr"},
	"type":      {"bubble", "box", "text", "separator"},
}

// cardTexts は、カードの文字を上から順に並べて返す。決められた値だけを使っていることも確かめる
func cardTexts(t *testing.T, node any) []string {
	t.Helper()
	var texts []string
	switch v := node.(type) {
	case []any:
		for _, child := range v {
			texts = append(texts, cardTexts(t, child)...)
		}
	case map[string]any:
		for key, allowed := range flexAllowed {
			if value, ok := v[key]; ok {
				require.Contains(t, allowed, value, key)
			}
		}
		if v["type"] == "text" {
			text, _ := v["text"].(string)
			require.NotEmpty(t, text)
			return []string{text}
		}
		for _, key := range []string{"header", "body", "contents"} {
			texts = append(texts, cardTexts(t, v[key])...)
		}
	}
	return texts
}

func TestCardContents(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	entry := func(day, hour int, temp, pop float64, id int, description string) domain.ForecastEntry {
		e := domain.ForecastEntry{Dt: time.Date(2026, 12, day, hour, 0, 0, 0, jst).Unix(), Main: domain.ForecastMain{Temp: temp}, Pop: pop}
		if description != "" {
			e.Weather = []domain.Weather{{ID: id, Description: description, Icon: "01d"}}
		}
		return e
	}
	list := func(entries ...domain.ForecastEntry) *domain.Forecast { return &domain.Forecast{List: entries} }
	now := func(id int, icon string) *domain.CurrentWeather {
		return &domain.CurrentWeather{Weather: []domain.Weather{{ID: id, Description: "空の様子", Icon: icon}}, Main: domain.Main{Temp: 7.4, FeelsLike: 5.6, Humidity: 45}, Wind: domain.Wind{Speed: 3.2}}
	}
	nowTexts := func(sky string) []string {
		return []string{"今の天気", osakaName, sky, "7°", "体感", "6°", "湿度", "45%", "風速", "3m/s"}
	}
	for _, tc := range []struct {
		name, size, color string
		output            presenter.WeatherOutput
		want              []string
	}{
		{"今", "mega", "#FFE8B3", presenter.WeatherOutput{Name: osakaName, Weather: now(800, "01d"), Forecast: list(entry(28, 15, 9.2, .1, 800, "晴れ"), entry(28, 21, -2.4, .4, 500, "雨"))},
			append(nowTexts("☀️ 空の様子"), "これから24時間", "最高", "9°", "最低", "-2°", "降水確率", "40%",
				"21時ごろから雨の可能性があります。", "15時", "☀️", "9°", "10%", "21時", "🌧️", "-2°", "40%")},
		{"今・予報なし・夜", "kilo", "#D6DBF5", presenter.WeatherOutput{Name: osakaName, Weather: now(800, "01n")}, nowTexts("🌙 空の様子")},
		{"今・雷", "kilo", "#C9DDF5", presenter.WeatherOutput{Name: osakaName, Weather: now(211, "11d")}, nowTexts("⛈️ 空の様子")},
		{"今・雨", "kilo", "#C9DDF5", presenter.WeatherOutput{Name: osakaName, Weather: now(500, "10d")}, nowTexts("🌧️ 空の様子")},
		{"今・雪", "kilo", "#E4F1FB", presenter.WeatherOutput{Name: osakaName, Weather: now(600, "13d")}, nowTexts("❄️ 空の様子")},
		{"今・霧", "kilo", "#E3E7EC", presenter.WeatherOutput{Name: osakaName, Weather: now(741, "50d")}, nowTexts("🌫️ 空の様子")},
		{"今・薄い雲", "kilo", "#DCEBFA", presenter.WeatherOutput{Name: osakaName, Weather: now(801, "02d")}, nowTexts("⛅ 空の様子")},
		{"今・曇り", "kilo", "#E3E7EC", presenter.WeatherOutput{Name: osakaName, Weather: now(804, "04d")}, nowTexts("☁️ 空の様子")},
		{"明日", "mega", "#C9DDF5", presenter.WeatherOutput{Name: osakaName, Day: 1, Forecast: list(entry(28, 6, 3.4, .2, 800, "晴れ"), entry(28, 12, 9.6, .8, 500, "雨"))},
			[]string{"明日 12/28（月）", osakaName, "🌧️ 雨", "最高", "10°", "最低", "3°", "降水確率", "80%", "12時ごろから雨の見込みです。", "6時", "☀️", "3°", "20%", "12時", "🌧️", "10°", "80%"}},
		{"明後日・天気の語なし", "kilo", "#E3E7EC", presenter.WeatherOutput{Name: osakaName, Day: 2, Forecast: list(entry(29, 6, 3, 0, 0, ""), entry(29, 12, 9, 0, 0, ""))},
			[]string{"明後日 12/29（火）", osakaName, "最高", "9°", "最低", "3°", "降水確率", "0%"}},
		{"傘・要る", "kilo", "#C9DDF5", presenter.WeatherOutput{Name: osakaName, Umbrella: presenter.UmbrellaNeeded, Weather: now(500, "10d")},
			append([]string{"今の天気", osakaName, "☔ 傘を持っていくのがおすすめです。"}, nowTexts("🌧️ 空の様子")[2:]...)},
		{"傘・折りたたみ", "kilo", "#FFE8B3", presenter.WeatherOutput{Name: osakaName, Umbrella: presenter.UmbrellaFolding, Weather: now(800, "01d")},
			append([]string{"今の天気", osakaName, "🌂 折りたたみ傘があると安心です。"}, nowTexts("☀️ 空の様子")[2:]...)},
		{"傘・不要", "kilo", "#FFE8B3", presenter.WeatherOutput{Name: osakaName, Umbrella: presenter.UmbrellaNotNeeded, Weather: now(800, "01d")},
			append([]string{"今の天気", osakaName, "👍 傘はなくても大丈夫そうです。"}, nowTexts("☀️ 空の様子")[2:]...)},
		{"傘・不明", "kilo", "#FFE8B3", presenter.WeatherOutput{Name: osakaName, Umbrella: presenter.UmbrellaUnknown, Weather: now(800, "01d")},
			append([]string{"今の天気", osakaName, "❓ 予報を取得できなかったため、傘が必要かはわかりません。"}, nowTexts("☀️ 空の様子")[2:]...)},
		{"5日間・今日から", "mega", "#E3E7EC", presenter.WeatherOutput{Name: osakaName, WeekFromToday: true, Week: []*domain.Forecast{
			list(entry(27, 18, 6, .1, 804, "曇り"), entry(27, 21, 5, .3, 804, "曇り")), list(entry(28, 12, 9, .4, 800, "晴れ"), entry(28, 3, 3, 0, 800, "晴れ")), list(entry(31, 12, 1, 1, 600, "雪"), entry(31, 0, -4, 0, 600, "雪")), list(entry(30, 12, 8, 0, 0, ""))}},
			[]string{"5日間の天気", osakaName, "日付", "最高 / 最低", "降水", "今日これから", "☁️", "6° / 5°", "30%", "12/28（月）", "☀️", "9° / 3°", "40%", "12/31（木）", "❄️", "1° / -4°", "100%", "12/30（水）", "－", "8° / 8°", "0%"}},
		{"5日間・明日から", "mega", "#E3E7EC", presenter.WeatherOutput{Name: osakaName, Week: []*domain.Forecast{list(entry(28, 12, 9, .4, 800, "晴れ"), entry(28, 3, 3, 0, 800, "晴れ"))}},
			[]string{"5日間の天気", osakaName, "日付", "最高 / 最低", "降水", "12/28（月）", "☀️", "9° / 3°", "40%"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := adapterpresenter.NewWeatherPresenter().GetWeatherReport(&tc.output)
			encoded, err := json.Marshal(weatherFlexMessage(report))
			require.NoError(t, err)
			var message map[string]any
			require.NoError(t, json.Unmarshal(encoded, &message))
			assert.Equal(t, report.Text, message["altText"])
			bubble := message["contents"].(map[string]any)
			assert.Equal(t, tc.want, cardTexts(t, bubble))
			assert.Equal(t, tc.size, bubble["size"])
			assert.Equal(t, tc.color, bubble["header"].(map[string]any)["backgroundColor"])
		})
	}
	week := adapterpresenter.NewWeatherPresenter().GetWeatherReport(&presenter.WeatherOutput{Name: osakaName, WeekFromToday: true, Week: []*domain.Forecast{list(entry(27, 18, 6, .1, 804, "曇り")), list(entry(28, 12, 9, .4, 800, "晴れ"))}})
	assert.Equal(t, osakaName+"の5日間の天気です。\n今日これから 曇り 最高6° 最低6° 降水10%\n12/28（月） 晴れ 最高9° 最低9° 降水40%", week.Text)
}

func TestWeekWordsGiveWayToTheQuestion(t *testing.T) {
	for text, want := range map[string]struct {
		kind     string
		umbrella bool
	}{
		"明日の大阪、傘いる？5日間出張です":             {"tomorrow", true},
		"明日の大阪の天気、今週間に合う？":              {"tomorrow", false},
		"tomorrow osaka weekly meeting": {"tomorrow", false},
		"osaka weekly meeting":          {"now", false},
		"大阪で5日間、傘いる？":                   {"now", true},
		"大阪 5日間後":                       {"now", false},
		"大阪 5日間前":                       {"now", false},
		"来週の大阪の週間天気":                    {"unsupported-date", false},
		"来週1週間の大阪の天気":                   {"unsupported-date", false},
		"来月の大阪 1週間":                     {"unsupported-date", false},
		"大阪の2 週間天気":                     {"unsupported-date", false},
		"大阪に数週間いる":                      {"unsupported-date", false},
		"何週間 大阪":                        {"unsupported-date", false},
		"大阪の第1週間":                       {"unsupported-date", false},
		"明日からの大阪の週間天気":                  {"week", false},
		"大阪の週間天気、傘いる？":                  {"week", false},
		"大阪の5日間の天気":                     {"week", false},
		"大阪 5 日間":                       {"week", false},
		"今日から5日間の大阪":                    {"week", false},
	} {
		weather := new(usecase.WeatherInput)
		_, _, kind := weatherLineReply(text, true, weather)
		assert.Equal(t, want.kind, kind, text)
		assert.Equal(t, want.umbrella, weather.Umbrella, text)
		assert.Equal(t, want.kind == "week", weather.Week, text)
	}
}
