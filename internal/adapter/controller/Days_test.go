package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func TestFindDay(t *testing.T) {
	for _, tc := range []struct {
		text      string
		day       int
		supported bool
	}{
		{"明々後日", 3, true}, {"明明後日", 3, true}, {"しあさって", 3, true},
		{"day after tomorrow", 2, true}, {"Osaka day after tomorrow", 2, true}, {"tomorrow", 1, true}, {"ashita", 1, true}, {"today", 0, true}, {"kyou", 0, true}, {"Tōkyō tomorrow", 1, true}, {"Osaka next week", 0, false},
		{"明後日", 2, true}, {"あさって", 2, true},
		{"明日", 1, true}, {"あした", 1, true}, {"あすの", 1, true},
		{"4日後", 4, true}, {"３日後", 3, true}, {"三日後", 3, true},
		{"1日後", 1, true}, {"二日後", 2, true},
		{"明日から3日後の大阪", 3, true}, {"3 日後の大阪", 3, true}, {"３　日後の大阪", 3, true}, {"3日先の大阪", 3, true}, {"3日後大阪", 3, true}, {"3日後横浜の天気", 3, true}, {"百日後の大阪", 0, false}, {"千日後の大阪", 0, false}, {"百一日後の大阪", 0, false},
		{"1週間後の大阪", 0, false}, {"一週間後の大阪", 0, false}, {"大阪の週間天気", 0, false}, {"土日の大阪", 0, false},
		{"昨日の大阪", 0, false}, {"おとといの大阪", 0, false}, {"一昨日の大阪", 0, false}, {"来年の大阪", 0, false},
		{"12月31日の大阪", 0, false}, {"１２月３１日の大阪", 0, false}, {"12/31の大阪", 0, false}, {"30日の大阪", 0, false}, {"３０日の大阪", 0, false}, {"三十日の大阪", 0, false}, {"三日間の大阪", 0, true}, {"今日は30日だけど大阪", 0, true},
		{"明日香川の天気", 1, true}, {"明日香川県の天気", 1, true}, {"大阪明日傘いる？", 1, true}, {"大阪明後日傘いる？", 2, true}, {"大阪今日傘いる？", 0, true}, {"大阪今日日傘いる？", 0, true}, {"大阪30日傘いる？", 0, false}, {"三重県四日市市", 0, true}, {"四日市の30日の天気", 0, false}, {"六日町の天気", 0, true}, {"明日香の天気", 0, true}, {"日傘と明日香の大阪", 0, true}, {"あす", 1, true}, {"土曜のきょうと", 0, false}, {"土曜のとうきょう", 0, false}, {"きょうと明日の大阪", 1, true}, {"きょうの大阪", 0, true}, {"大阪、あすは雨？", 1, true}, {"あす大阪", 1, true}, {"大阪、あす傘いる？", 1, true}, {"奈良のあすか", 0, true}, {"奈良、あすかの天気", 0, true}, {"千葉、明日香取市", 1, true}, {"高知、明日香美市", 1, true}, {"大阪の千日前の天気", 0, true}, {"大阪の千日前、30日の天気", 0, false}, {"佐賀県三日月町", 0, true}, {"大阪、一日中雨？", 0, true}, {"今日12/27の大阪", 0, true}, {"今日は12月27日、大阪の天気は？", 0, true}, {"大阪、昨日より今日は寒い？", 0, true}, {"今日じゃなくて来週の大阪", 0, false}, {"大阪、土日傘いる？", 0, false}, {"大阪、日曜日傘いる？", 0, false}, {"二日市の天気", 0, true}, {"四日市の天気", 0, true}, {"廿日市の天気", 0, true}, {"五日市の天気", 0, true}, {"八日市の天気", 0, true}, {"十日町の天気", 0, true}, {"三重県四日市市の天気", 0, true},
		{"10日後", 0, false}, {"十日後", 0, false}, {"5日後", 0, false},
		{"0日後", 0, true}, {"今日は土曜だね、大阪", 0, true},
		{"再来週", 0, false}, {"来週", 0, false}, {"週末", 0, false}, {"来月", 0, false},
		{"月曜の大阪", 0, false}, {"火曜の大阪", 0, false}, {"水曜の大阪", 0, false},
		{"木曜の大阪", 0, false}, {"金曜の大阪", 0, false}, {"土曜の大阪", 0, false}, {"日曜の大阪", 0, false},
		{"今日", 0, true}, {"今の大阪", 0, true}, {"今週の土曜の大阪", 0, false}, {"土曜の愛媛県今治市", 0, false}, {"今週末の大阪", 0, false}, {"きょう", 0, true}, {"奈良県明日香村", 0, true},
		{"明日香村の明後日", 2, true}, {"", 0, true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			day, supported := findDay(tc.text)
			assert.Equal(t, tc.day, day)
			assert.Equal(t, tc.supported, supported)
		})
	}
}

func TestWeatherLineReplyReadsUmbrellaAfterDay(t *testing.T) {
	for _, tc := range []struct {
		text     string
		day      int
		umbrella bool
	}{
		{"大阪明日傘いる？", 1, true}, {"大阪明後日傘いる？", 2, true}, {"大阪今日傘いる？", 0, true}, {"大阪、本日傘いる？", 0, true}, {"大阪、あす傘いる？", 1, true}, {"ちば、かさいる？", 0, true}, {"Tokyo umbrella", 0, true}, {"Tokyo kasa", 0, true},
		{"大阪明日日傘いる？", 1, false}, {"大阪、日傘いる？", 0, false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			input := new(usecase.WeatherInput)
			_, getWeather, _ := weatherLineReply(tc.text, true, input)
			assert.True(t, getWeather)
			assert.Equal(t, tc.day, input.Day)
			assert.Equal(t, tc.umbrella, input.Umbrella)
		})
	}
}
