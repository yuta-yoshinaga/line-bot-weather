package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func TestPlaceDayUmbrellaAndGroupIntent(t *testing.T) {
	for _, tc := range []struct {
		text, place                string
		day                        int
		umbrella, supported, group bool
	}{
		{"明日はおおさか、傘いる？", "大阪", 1, true, true, true},
		{"今日はとうきょう雨？", "東京", 0, false, true, false},
		{"明日はちばの天気", "千葉", 1, false, true, true},
		{"What's the weather in Nara?", "奈良", 0, false, true, true},
		{"Will it rain in Nara tomorrow?", "奈良", 1, false, true, false},
		{"Is it raining in Naha?", "那覇", 0, false, true, false},
		{"Nara weather please", "奈良", 0, false, true, true},
		{"mie", "三重", 0, false, true, false}, {"naha", "那覇", 0, false, true, false},
		{"Nara on Monday", "奈良", 0, false, false, false},
		{"Naha next week", "那覇", 0, false, false, false},
		{"Ōsaka", "大阪", 0, false, true, false}, {"Ōsaka tomorrow", "大阪", 1, false, true, false}, {"Ōita", "大分", 0, false, true, false},
		{"とうきょう tomorrow", "東京", 1, false, true, false}, {"きょうと tomorrow", "京都", 1, false, true, false},
		{"きょうと四条の天気", "京都", 0, false, true, true}, {"来週おおさか", "大阪", 0, false, false, false}, {"週末とうきょう雨？", "東京", 0, false, false, false},
		{"Tokyo yesterday", "東京", 0, false, false, false}, {"Tokyo next month", "東京", 0, false, false, false},
		{"大阪 weekend 明日の天気", "大阪", 1, false, true, true}, {"Today大阪の天気は明日どう？", "大阪", 1, false, true, true}, {"大阪の天気 https://example.com/sunday/ 明日", "大阪", 1, false, true, true},
		{"雨のみとの予報です", "", 0, false, false, false}, {"雨は明日のみとの予報です", "", 0, false, false, false}, {"雪は今日のみとの予報", "", 0, false, false, false},
		{"明日まつえださん来る？", "", 0, false, false, false}, {"明日とやまださんと会う", "", 0, false, false, false}, {"今日ふくいださん休み", "", 0, false, false, false},
		{"ame nara kasa iru?", "", 0, false, false, false}, {"mie goreng", "", 0, false, false, false}, {"the saga continues", "", 0, false, false, false},
		{"15日先方と大阪で打ち合わせ", "大阪", 0, false, true, false}, {"10日先方が大阪に来る", "大阪", 0, false, true, false}, {"1日先に大阪入りします", "大阪", 0, false, true, false},
		{"大阪のホテル https://example.com/today/123", "大阪", 0, false, true, false}, {"大阪のライブ https://example.com/rain", "大阪", 0, false, true, false}, {"大阪でべんきょうの合宿", "大阪", 0, false, true, false}, {"大阪、あすなろの宿", "大阪", 0, false, true, false},
		{"雨、あきた", "秋田", 0, false, true, false}, {"雨、なら明日", "奈良", 1, false, true, false}, {"明日おおさか行く", "大阪", 1, false, true, false}, {"Osaka tomorrow", "大阪", 1, false, true, false},
		{"おおさかの天気", "大阪", 0, false, true, true}, {"明日のおおさかの天気", "大阪", 1, false, true, true}, {"おおさか、傘いる？", "大阪", 0, true, true, true}, {"weather in Osaka", "大阪", 0, false, true, true}, {"Osaka kasa iru?", "大阪", 0, true, true, true}, {"3日先の大阪", "大阪", 3, false, true, true}, {"3日後大阪", "大阪", 3, false, true, true}, {"来週大阪行く", "大阪", 0, false, false, false},
		{"3日先大阪の天気", "大阪", 3, false, true, true}, {"大阪3日先傘いる？", "大阪", 3, true, true, true}, {"大阪、3日先まで天気どう？", "大阪", 3, false, true, true}, {"大阪（3日先）の天気", "大阪", 3, false, true, true}, {"大阪の3日先！", "大阪", 3, false, true, true}, {"大阪、3日先行く", "大阪", 3, false, true, true}, {"3日先\n大阪", "大阪", 3, false, true, true}, {"10日先大阪の天気", "大阪", 0, false, false, true},
		{"大阪の天気 https://example.com　明日", "大阪", 1, false, true, true}, {"明日の大阪の天気（https://example.com/）傘いる？", "大阪", 1, true, true, true}, {"https://example.com/a　明日の大阪の天気は？", "大阪", 1, false, true, true}, {"大阪のホテルhttps://example.com/today", "大阪", 0, false, true, false},
		{"大阪、あすなら晴れる？", "大阪", 1, false, true, true}, {"大阪ってきょうは暑い？", "大阪", 0, false, true, true}, {"おおさかだよね、天気は？", "大阪", 0, false, true, true},
		{"来週の大阪の天気", "大阪", 0, false, false, true}, {"昨日大阪行った", "大阪", 0, false, false, false}, {"大阪、日曜どう？", "大阪", 0, false, false, false}, {"明日の大阪", "大阪", 1, false, true, true}, {"きょうの大阪", "大阪", 0, false, true, true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			place, found := findPlaceWithReadings(tc.text)
			assert.Equal(t, tc.place != "", found)
			input := new(usecase.WeatherInput)
			_, gotWeather, _ := weatherLineReply(tc.text, found, input)
			assert.Equal(t, tc.supported, gotWeather)
			assert.Equal(t, tc.group, hasGroupWeatherIntent(tc.text))
			if tc.place == "" {
				return
			}
			assert.Equal(t, tc.place, place.word)
			if tc.supported {
				assert.Equal(t, tc.day, input.Day)
				assert.Equal(t, tc.umbrella, input.Umbrella)
			}
		})
	}
}

func TestWeeklyIntentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"大阪の週間天気", true}, {"大阪の1週間の天気", true}, {"大阪の１週間", true}, {"大阪の一週間", true}, {"大阪の5日間", true}, {"大阪の５日間", true}, {"大阪の五日間", true},
		{"大阪の2週間", false}, {"大阪の3週間", false}, {"大阪の二週間", false}, {"大阪の15日間", false}, {"大阪の25日間", false}, {"大阪の十五日間", false},
		{"大阪の1週間後", false}, {"大阪の１週間前", false}, {"大阪の週間後", false}, {"大阪の週間前", false},
	} {
		input := new(usecase.WeatherInput)
		_, _, kind := weatherLineReply(tc.text, true, input)
		assert.Equal(t, tc.want, input.Week, tc.text)
		if tc.want {
			assert.Zero(t, input.Day, tc.text)
			assert.Equal(t, "week", kind, tc.text)
		} else {
			assert.NotEqual(t, "week", kind, tc.text)
		}
	}
}
