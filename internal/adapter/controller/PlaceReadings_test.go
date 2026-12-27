package controller

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func TestPlaceReadingsCoverPlaceTables(t *testing.T) {
	rows := append(append([]place{}, prefectures...), cities...)
	require.Len(t, placeReadings, len(rows))
	for i, row := range rows {
		assert.Equal(t, row.word, placeReadings[i].word)
		for _, reading := range []string{placeReadings[i].kana, placeReadings[i].romaji} {
			got, ok := findPlaceWithReadings(reading)
			require.True(t, ok, reading)
			assert.Equal(t, row.lat, got.lat, reading)
			assert.Equal(t, row.lon, got.lon, reading)
		}
	}
}

func TestFindPlaceByReading(t *testing.T) {
	for _, row := range append(append([]place{}, prefectures...), cities...) {
		reading := readingForWord(row.word)
		for _, text := range []string{reading.kana, katakana(reading.kana), reading.romaji, upperFirst(reading.romaji), fullWidth(reading.romaji)} {
			got, ok := findPlaceWithReadings(text)
			require.True(t, ok, text)
			assert.Equal(t, row.lat, got.lat, text)
			assert.Equal(t, row.lon, got.lon, text)
		}
	}
	for _, tc := range []struct{ text, word string }{
		{"おおさかの天気", "大阪"}, {"明日のおおさか", "大阪"}, {"オオサカ、傘いる？", "大阪"}, {"とうきょうは？", "東京"}, {"Tokyo", "東京"}, {"weather in Osaka", "大阪"}, {"ＯＳＡＫＡ", "大阪"}, {"Yokohama tomorrow", "横浜"}, {"きょうとの天気", "京都"}, {"ならけん", "奈良"}, {"ならの天気", "奈良"}, {"なら", "奈良"},
		{"きょうと明日のおおさか", "大阪"}, {"明日のちば", "千葉"}, {"ちば、傘いる？", "千葉"}, {"ちば、かさいる？", "千葉"}, {"ちば天気", "千葉"}, {"ちば 天気", "千葉"}, {"ちばは？", "千葉"}, {"ちばの明日の天気", "千葉"}, {"明日のこうち", "高知"}, {"おおいた、傘いる？", "大分"}, {"明日おおさか", "大阪"}, {"あしたおおさか", "大阪"}, {"今日とうきょう雨？", "東京"}, {"おおさかてんき", "大阪"}, {"おおさかあした", "大阪"}, {"おおさかが雨", "大阪"}, {"おおさかへ行く", "大阪"}, {"みとの天気", "水戸"}, {"なはの天気", "那覇"}, {"明日のみと", "水戸"}, {"Osaka weather tomorrow", "大阪"}, {"Osaka day after tomorrow", "大阪"}, {"Tokyo umbrella", "東京"}, {"weather in Nara", "奈良"}, {"Nara tomorrow", "奈良"}, {"Tōkyō", "東京"},
	} {
		got, ok := findPlaceWithReadings(tc.text)
		require.True(t, ok, tc.text)
		assert.Equal(t, tc.word, got.word)
	}
	for _, text := range []string{"雨なら傘いる？", "なら、行こう", "それなら明日", "もう飽きたあきた", "何かさがす", "山がみえる", "こうちゃ飲む", "しがない", "さかいめ", "おおいたずら", "premier", "sagami", "naranja", "osakan", "とうきょうそう", "現金のみとのことです", "本人のみと書いてある", "のみともと明日飲む", "のみとも明日飲む", "きみのなは", "はなは咲いた？", "おはなは明日届く", "はとやま元首相", "きょうと明日の天気は？", "雨はきょうと明日だけ", "雨なら傘いる？", "明日なら傘いる？", "みえますか", "あきたよ", "あきたから", "なら市場に行く", "はままつ町", "the saga continues", "ame nara kasa iru?", "mie goreng", "Higashi Matsuyama", "https://tokyo.example.com"} {
		got, ok := findPlaceWithReadings(text)
		assert.False(t, ok, text+" got="+func() string {
			if ok {
				return got.word
			}
			return ""
		}())
	}
	if got, ok := findPlaceWithReadings("ならけんじゃない"); ok {
		t.Fatalf("地名として認識しない語を見つけた: %s", got.word)
	}
	got, ok := findPlaceWithReadings("おおさか、とうきょう")
	require.True(t, ok)
	assert.Equal(t, "大阪", got.word)
	got, ok = findPlaceWithReadings("大阪、ならの天気")
	require.True(t, ok)
	assert.Equal(t, "大阪", got.word)
	got, ok = findPlaceWithReadings("きょうとの天気")
	require.True(t, ok)
	day, supported := findDay("きょうとの天気")
	require.True(t, supported)
	assert.Equal(t, 0, day)
}

func TestRequestedPlaceReadingContext(t *testing.T) {
	for _, tc := range []struct {
		text, word string
		day        int
		umbrella   bool
	}{
		{"明日のちば", "千葉", 1, false}, {"ちば、傘いる？", "千葉", 0, true}, {"ちば、かさいる？", "千葉", 0, true},
		{"ちば天気", "千葉", 0, false}, {"ちば 天気", "千葉", 0, false}, {"ちばは？", "千葉", 0, false}, {"ちばの明日の天気", "千葉", 1, false},
		{"明日のこうち", "高知", 1, false}, {"おおいた、傘いる？", "大分", 0, true}, {"明日おおさか", "大阪", 1, false}, {"あしたおおさか", "大阪", 1, false},
		{"今日とうきょう雨？", "東京", 0, false}, {"おおさかあした", "大阪", 1, false}, {"おおさかが雨", "大阪", 0, false}, {"おおさかへ行く", "大阪", 0, false},
		{"みとの天気", "水戸", 0, false}, {"なはの天気", "那覇", 0, false}, {"明日のみと", "水戸", 1, false},
		{"Osaka weather tomorrow", "大阪", 1, false}, {"Osaka day after tomorrow", "大阪", 2, false}, {"Tokyo umbrella", "東京", 0, true}, {"weather in Nara", "奈良", 0, false}, {"Nara tomorrow", "奈良", 1, false}, {"Tōkyō", "東京", 0, false},
		{"asatte Osaka", "大阪", 2, false}, {"ＯＳＡＫＡ　ｔｏｍｏｒｒｏｗ", "大阪", 1, false}, {"Osaka kasaneru", "大阪", 0, false},
		{"おおさかから", "大阪", 0, false}, {"おおさかまで", "大阪", 0, false}, {"おおさかだ", "大阪", 0, false},
	} {
		got, ok := findPlaceWithReadings(tc.text)
		require.True(t, ok, tc.text)
		assert.Equal(t, tc.word, got.word, tc.text)
		input := new(usecase.WeatherInput)
		_, weather, _ := weatherLineReply(tc.text, true, input)
		assert.True(t, weather, tc.text)
		assert.Equal(t, tc.day, input.Day, tc.text)
		assert.Equal(t, tc.umbrella, input.Umbrella, tc.text)
	}
}

func TestPlaceReadingAliases(t *testing.T) {
	for _, alias := range []struct{ text, word string }{{"toukyou", "東京"}, {"oosaka", "大阪"}, {"ohsaka", "大阪"}, {"kyouto", "京都"}, {"hyougo", "兵庫"}, {"kouchi", "高知"}, {"ooita", "大分"}, {"koube", "神戸"}, {"hokkaidou", "北海道"}, {"gumma", "群馬"}, {"gunma", "群馬"}, {"naha", "那覇"}} {
		got, ok := findPlaceWithReadings(alias.text)
		require.True(t, ok, alias.text)
		assert.Equal(t, alias.word, got.word)
	}
}

func readingForWord(word string) placeReading {
	for _, reading := range placeReadings {
		if reading.word == word {
			return reading
		}
	}
	panic("missing place reading: " + word)
}
func katakana(s string) string {
	return strings.NewReplacer("あ", "ア", "い", "イ", "う", "ウ", "え", "エ", "お", "オ", "か", "カ", "き", "キ", "く", "ク", "け", "ケ", "こ", "コ", "さ", "サ", "し", "シ", "す", "ス", "せ", "セ", "そ", "ソ", "た", "タ", "ち", "チ", "つ", "ツ", "て", "テ", "と", "ト", "な", "ナ", "に", "ニ", "ぬ", "ヌ", "ね", "ネ", "の", "ノ", "は", "ハ", "ひ", "ヒ", "ふ", "フ", "へ", "ヘ", "ほ", "ホ", "ま", "マ", "み", "ミ", "む", "ム", "め", "メ", "も", "モ", "や", "ヤ", "ゆ", "ユ", "よ", "ヨ", "ら", "ラ", "り", "リ", "る", "ル", "れ", "レ", "ろ", "ロ", "わ", "ワ", "を", "ヲ", "ん", "ン", "が", "ガ", "ぎ", "ギ", "ぐ", "グ", "げ", "ゲ", "ご", "ゴ", "ざ", "ザ", "じ", "ジ", "ず", "ズ", "ぜ", "ゼ", "ぞ", "ゾ", "だ", "ダ", "ぢ", "ヂ", "づ", "ヅ", "で", "デ", "ど", "ド", "ば", "バ", "び", "ビ", "ぶ", "ブ", "べ", "ベ", "ぼ", "ボ", "ぱ", "パ", "ぴ", "ピ", "ぷ", "プ", "ぺ", "ペ", "ぽ", "ポ", "ゃ", "ャ", "ゅ", "ュ", "ょ", "ョ").Replace(s)
}
func upperFirst(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
func fullWidth(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r - 'a' + 'ａ')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestFindPlaceWithReadingsFollowsKanjiRules(t *testing.T) {
	for _, tc := range []struct{ text, name string }{
		{"さいたま", "さいたま市"}, {"さいたまスーパーアリーナ", "さいたま市"},
		{"おおさかしの天気", "大阪府（大阪市）"}, {"おおさかふの天気", "大阪府（大阪市）"}, {"とうきょうとは？", "東京都"},
		{"ならけんの天気", "奈良県（奈良市）"}, {"ちばしの天気", "千葉県（千葉市）"}, {"なら市、傘いる？", "奈良県（奈良市）"},
		{"かながわけん、よこはま", "横浜市"}, {"Yokohama, Kanagawa", "横浜市"}, {"あおもりけん、よこはま", "青森県（青森市）"},
		{"雨なら、ならけんの天気", "奈良県（奈良市）"}, {"oosakan oosaka", "大阪府（大阪市）"},
	} {
		got, ok := findPlaceWithReadings(tc.text)
		require.True(t, ok, tc.text)
		assert.Equal(t, tc.name, got.name, tc.text)
	}
	for _, text := range []string{"おおさかしい", "ふくいけんこう", "みとめる", "なはず", "さがし物の天気", "ならし、しよう"} {
		_, ok := findPlaceWithReadings(text)
		assert.False(t, ok, text)
	}
}
