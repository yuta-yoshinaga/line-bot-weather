package controller

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// 曜日・日付・行事の名前が、何日後の予報になるか。
func TestCalendarDays(t *testing.T) {
	at := func(year int, month time.Month, day, hour int) time.Time {
		return time.Date(year, month, day, hour, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	}
	monday := at(2026, 12, 28, 10) // 12/28 は月曜日
	for _, tc := range []struct {
		now  time.Time
		text string
		kind string // weatherLineReply が返す種類
	}{
		// 曜日
		{monday, "月曜の大阪", "now"}, {monday, "火曜の大阪", "tomorrow"}, {monday, "水曜日の大阪", "day2"}, {monday, "大阪 木曜", "day3"}, {monday, "金曜の大阪の天気", "day4"},
		{monday, "土曜の大阪", "unsupported-date"}, {monday, "日曜の大阪", "unsupported-date"}, {monday, "今週の金曜の大阪", "day4"}, {monday, "来週月曜の大阪", "unsupported-date"}, {monday, "来週の火曜の大阪", "unsupported-date"},
		{monday, "Osaka on Wednesday", "day2"}, {monday, "Osaka this Friday", "day4"}, {monday, "Osaka next Wednesday", "unsupported-date"}, {monday, "Osaka Saturday", "unsupported-date"},
		{at(2027, 1, 1, 10), "来週月曜の大阪", "day3"}, {at(2027, 1, 1, 10), "再来週の月曜の大阪", "unsupported-date"}, {at(2027, 1, 1, 10), "今週の水曜の大阪", "unsupported-date"}, {at(2027, 1, 1, 10), "先週の月曜の大阪", "unsupported-date"},
		// 週末は、土曜か日曜が 4 日後までに入るとき 5 日間のカードにする
		{monday, "週末の大阪", "unsupported-date"}, {at(2026, 12, 29, 10), "週末の大阪", "week"}, {at(2026, 12, 29, 10), "今週末の大阪", "week"}, {at(2026, 12, 29, 10), "土日の大阪", "week"}, {at(2026, 12, 29, 10), "Osaka weekend", "week"},
		{at(2027, 1, 3, 10), "週末の大阪", "week"}, {at(2026, 12, 29, 10), "来週末の大阪", "unsupported-date"}, {at(2026, 12, 29, 10), "来週の週末の大阪", "unsupported-date"}, {at(2026, 12, 29, 10), "週末の大阪、傘いる？", "week"},
		// 日付
		{monday, "12/28の大阪", "now"}, {monday, "12/30の大阪", "day2"}, {monday, "１２／３０の大阪", "day2"}, {monday, "12月30日の大阪", "day2"}, {monday, "１２月３０日の大阪", "day2"}, {monday, "十二月三十日の大阪", "day2"}, {monday, "12月30日（水）の大阪", "day2"},
		{monday, "30日の大阪", "day2"}, {monday, "三十日の大阪", "day2"}, {monday, "大阪30日傘いる？", "day2"}, {monday, "1/1の大阪", "day4"}, {monday, "1月1日の大阪", "day4"}, {monday, "2027/1/1の大阪", "day4"}, {monday, "2027年1月1日の大阪", "day4"},
		{monday, "1/2の大阪", "unsupported-date"}, {monday, "12/27の大阪", "unsupported-date"}, {monday, "27日の大阪", "unsupported-date"}, {monday, "2025/12/30の大阪", "unsupported-date"}, {monday, "13/40の大阪", "unsupported-date"}, {monday, "2月30日の大阪", "unsupported-date"},
		{at(2027, 1, 30, 10), "31日の大阪", "tomorrow"}, {at(2027, 1, 30, 10), "2日の大阪", "day3"}, {at(2027, 1, 30, 10), "2/2の大阪", "day3"}, {at(2027, 2, 27, 10), "3日の大阪", "day4"}, {at(2027, 2, 27, 10), "30日の大阪", "unsupported-date"},
		// 日本の日付で数える。UTC の 12/28 15:30 は、日本では 12/29 0:30
		{time.Date(2026, 12, 28, 15, 30, 0, 0, time.UTC), "12/30の大阪", "tomorrow"},
		// 行事
		{monday, "大晦日の大阪", "day3"}, {monday, "おおみそかの大阪", "day3"}, {monday, "元日の大阪", "day4"}, {monday, "元旦の大阪", "day4"}, {monday, "クリスマスの大阪", "unsupported-date"}, {at(2026, 12, 23, 10), "クリスマスの大阪", "day2"}, {at(2026, 12, 23, 10), "クリスマスイブの大阪", "tomorrow"}, {at(2026, 12, 20, 10), "元日の大阪", "unsupported-date"},
		// 期間を指す言葉は 5 日間のカードにする
		{monday, "年末の大阪", "week"}, {monday, "年末年始の大阪", "week"}, {monday, "正月の大阪", "week"}, {monday, "お正月の大阪", "week"}, {at(2027, 1, 2, 10), "正月の大阪", "week"}, {at(2026, 12, 10, 10), "年末の大阪", "unsupported-date"}, {at(2027, 1, 10, 10), "正月の大阪", "unsupported-date"},
		// 今日や明日と一緒に書かれているときは、今までどおり
		{monday, "今日は土曜だね、大阪", "now"}, {monday, "今日は30日だけど大阪", "now"}, {monday, "明日12/30の大阪", "tomorrow"}, {monday, "3日後の金曜の大阪", "day3"}, {monday, "大阪、昨日より今日は寒い？", "now"}, {monday, "昨日の大阪", "unsupported-date"}, {monday, "Osaka tomorrow, not Wednesday", "tomorrow"},
		// 日付ではないもの
		{monday, "大阪", "now"}, {monday, "三重県四日市市", "now"}, {monday, "六日町の天気", "now"}, {monday, "大阪、一日中雨？", "now"}, {monday, "15日先方と大阪で打ち合わせ", "now"}, {monday, "三日間の大阪", "now"}, {monday, "大阪の千日前", "now"}, {monday, "大阪の週間天気", "week"}, {monday, "大阪 5日間", "week"}, {monday, "1週間後の大阪", "unsupported-date"}, {monday, "来週の大阪", "unsupported-date"}, {monday, "来月30日の大阪", "unsupported-date"},
		{monday, "毎週水曜の大阪", "unsupported-date"}, {monday, "大阪 24/7", "unsupported-date"},
		// 週の終わりと、似た書き方
		{at(2027, 1, 1, 10), "今週の日曜の大阪", "day2"}, {at(2027, 1, 1, 10), "今週日曜の大阪", "day2"}, {at(2027, 1, 1, 10), "来週日曜の大阪", "unsupported-date"}, {at(2027, 1, 3, 10), "日曜の大阪", "now"}, {at(2027, 1, 3, 10), "来週の月曜の大阪", "tomorrow"}, {at(2027, 1, 1, 10), "Osaka this Sunday", "day2"},
		{monday, "大阪　１２／３０", "day2"}, {monday, "大阪 12/30(水) 傘いる？", "day2"}, {monday, "大阪 12月30日水曜日", "day2"}, {monday, "29日香川", "tomorrow"}, {monday, "29日香取市", "tomorrow"}, {monday, "週末の木曜の大阪", "day3"}, {monday, "年末12/30の大阪", "day2"},
		{monday, "大阪 last Wednesday", "unsupported-date"}, {monday, "大阪 100日", "unsupported-date"}, {monday, "ＯＳＡＫＡ　ｗｅｄｎｅｓｄａｙ", "day2"}, {monday, "三が日の大阪", "week"}, {monday, "大阪 三十一日", "day3"}, {monday, "大阪、一日雨？", "unsupported-date"},
	} {
		t.Run(tc.now.Format("0102 ")+tc.text, func(t *testing.T) {
			input := new(usecase.WeatherInput)
			_, _, kind := weatherLineReply(resolveCalendarDays(tc.text, tc.now), true, input)
			assert.Equal(t, tc.kind, kind)
		})
	}
}

// 日付として読まない文は、書き換えない。
func TestCalendarDaysKeepsOtherText(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	for _, text := range []string{"", "大阪", "明日の大阪、傘いる？", "三重県四日市市", "大阪の週間天気", "昨日の大阪", "来週の大阪"} {
		assert.Equal(t, text, resolveCalendarDays(text, now))
	}
}
