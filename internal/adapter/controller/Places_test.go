package controller

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceTables(t *testing.T) {
	rows := append(append([]place{}, prefectures...), cities...)
	require.Len(t, rows, 68)
	words, names := map[string]bool{}, map[string]bool{}
	for _, p := range rows {
		t.Run(p.word, func(t *testing.T) {
			got, ok := findPlace(p.word)
			require.True(t, ok)
			assert.Equal(t, p, got)
			lat, err := strconv.ParseFloat(p.lat, 64)
			require.NoError(t, err)
			lon, err := strconv.ParseFloat(p.lon, 64)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, lat, 24.0)
			assert.LessOrEqual(t, lat, 46.0)
			assert.GreaterOrEqual(t, lon, 122.0)
			assert.LessOrEqual(t, lon, 146.0)
		})
		assert.False(t, words[p.word], "duplicate word %s", p.word)
		words[p.word] = true
		assert.False(t, names[p.name], "duplicate name %s", p.name)
		names[p.name] = true
	}
}

func TestFindPlace(t *testing.T) {
	cases := []struct{ text, word, name, lat, lon string }{
		{"埼玉県東松山市", "埼玉", "埼玉県（さいたま市）", "35.86", "139.65"}, {"東京都港区浜松町", "東京", "東京都", "35.69", "139.69"},
		{"青森県横浜町", "青森", "青森県（青森市）", "40.82", "140.74"}, {"岐阜県神戸町", "岐阜", "岐阜県（岐阜市）", "35.42", "136.76"},
		{"宮城県川崎町", "宮城", "宮城県（仙台市）", "38.27", "140.87"}, {"福岡県川崎町", "福岡", "福岡県（福岡市）", "33.61", "130.42"},
		{"東京都江戸川区松江", "東京", "東京都", "35.69", "139.69"}, {"川崎さん、東京の天気は", "東京", "東京都", "35.69", "139.69"},
		{"神奈川県横浜市", "横浜", "横浜市", "35.45", "139.64"}, {"大阪府堺市", "堺", "堺市", "34.58", "135.47"},
		{"福岡県北九州市", "北九州", "北九州市", "33.83", "130.83"}, {"大阪市福島区", "大阪", "大阪府（大阪市）", "34.69", "135.50"}, {"横浜市金沢区", "横浜", "横浜市", "35.45", "139.64"},
		{"浜松町の天気", "", "", "", ""}, {"東松山", "", "", "", ""}, {"北広島市", "", "", "", ""}, {"河内長野市", "", "", "", ""}, {"今日は大分寒いですね", "", "", "", ""}, {"大分暖かくなった", "", "", "", ""},
		{"大分", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分県", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分市の天気", "大分", "大分県（大分市）", "33.24", "131.61"}, {"明日の大分", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分、傘いる？", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分寒いね、大分の天気は", "大分", "大分県（大分市）", "33.24", "131.61"},
		{"大阪のあとに横浜", "大阪", "大阪府（大阪市）", "34.69", "135.50"}, {"東京都", "東京", "東京都", "35.69", "139.69"}, {"今日の大阪", "大阪", "大阪府（大阪市）", "34.69", "135.50"}, {"こんにちは", "", "", "", ""}, {"", "", "", "", ""}, {"津波", "", "", "", ""}, {"大津波警報", "", "", "", ""},
		{"大分あしたの天気", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分駅の天気", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分空港", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分も雨？", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分って雨？", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分から福岡まで", "大分", "大分県（大分市）", "33.24", "131.61"}, {"大分明日", "大分", "大分県（大分市）", "33.24", "131.61"},
		{"大分明るくなった", "", "", "", ""}, {"大分天気が良くなった", "", "", "", ""}, {"大分涼しい", "", "", "", ""},
	}
	expectedPrefs := map[string]string{
		"神奈川県横浜市": "神奈川", "横浜市金沢区": "神奈川", "大阪府堺市": "大阪", "福岡県北九州市": "福岡",
		"大分": "", "大分県": "", "大分市の天気": "", "明日の大分": "", "大分、傘いる？": "", "大分寒いね、大分の天気は": "",
		"大分あしたの天気": "", "大分駅の天気": "", "大分空港": "", "大分も雨？": "", "大分って雨？": "", "大分から福岡まで": "", "大分明日": "",
	}
	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			got, ok := findPlace(tc.text)
			if tc.word == "" {
				assert.False(t, ok)
				return
			}
			require.True(t, ok)
			assert.Equal(t, place{word: tc.word, pref: expectedPrefs[tc.text], name: tc.name, lat: tc.lat, lon: tc.lon}, got)
		})
	}
	prefWords := map[string]bool{}
	for _, p := range prefectures {
		prefWords[p.word] = true
	}
	for _, city := range cities {
		t.Run(city.word+"の都道府県", func(t *testing.T) { assert.True(t, prefWords[city.pref], city.pref) })
	}
}
