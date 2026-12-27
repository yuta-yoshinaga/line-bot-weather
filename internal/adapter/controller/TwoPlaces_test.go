package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

const (
	osakaPlace = "大阪府（大阪市）"
	tokyoPlace = "東京都"
)

func TestFindPlacePair(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []string // 空なら、2 か所の文ではない
	}{
		{"大阪と東京", []string{osakaPlace, tokyoPlace}}, {"明日の大阪と東京の天気", []string{osakaPlace, tokyoPlace}}, {"東京と大阪、傘いる？", []string{tokyoPlace, osakaPlace}},
		{"大阪、東京", []string{osakaPlace, tokyoPlace}}, {"大阪・東京", []string{osakaPlace, tokyoPlace}}, {"大阪や東京は雨？", []string{osakaPlace, tokyoPlace}}, {"大阪 東京", []string{osakaPlace, tokyoPlace}}, {"大阪　東京", []string{osakaPlace, tokyoPlace}}, {"大阪 と 東京", []string{osakaPlace, tokyoPlace}}, {"大阪,東京", []string{osakaPlace, tokyoPlace}},
		{"大阪府と東京都", []string{osakaPlace, tokyoPlace}}, {"大阪市と横浜市", []string{osakaPlace, "横浜市"}}, {"札幌と東京", []string{"札幌市", tokyoPlace}}, {"姫路と大阪", []string{"姫路市", osakaPlace}}, {"大阪府堺市と神奈川県横浜市", []string{"堺市", "横浜市"}}, {"渋谷と新宿", []string{"渋谷区", "新宿区"}},
		{"大阪の天気と東京の天気", []string{osakaPlace, tokyoPlace}}, {"大阪と東京と名古屋", []string{osakaPlace, tokyoPlace}}, {"小石川と大阪と東京", []string{osakaPlace, tokyoPlace}}, {"東大阪と大分", []string{"東大阪市", "大分県（大分市）"}},
		{"大阪府　堺市と東京", []string{"堺市", tokyoPlace}}, {"東京都、渋谷と横浜", []string{"渋谷区", "横浜市"}}, {"東京都と京都", []string{tokyoPlace, "京都府（京都市）"}}, {"大阪\n東京", []string{osakaPlace, tokyoPlace}}, {"大阪の天気 東京の天気", []string{osakaPlace, tokyoPlace}},
		// 1 か所の文
		{"東京都、渋谷", nil}, {"東京都と渋谷", nil}, {"神奈川、横浜", nil},
		{"大阪", nil}, {"東京都", nil}, {"大阪府堺市", nil}, {"大阪、堺", nil}, {"大阪府 堺市", nil}, {"東京 渋谷", nil}, {"大阪と大阪", nil}, {"大阪市福島区", nil}, {"東京都江戸川区松江", nil}, {"横浜市金沢区", nil},
		{"大阪のあとに横浜", nil}, {"大阪から福岡まで", nil}, {"大阪に行く前に東京", nil}, {"石川さんと大阪", nil}, {"大阪と石川さん", nil}, {"大阪と石川町", nil}, {"大分寒いね、大阪と違って", nil}, {"川崎さん、東京の天気は", nil}, {"明日", nil}, {"", nil},
	} {
		t.Run(tc.text, func(t *testing.T) {
			var got []string
			for _, p := range findPlacePair(tc.text) {
				got = append(got, p.name)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPlacePairPostback(t *testing.T) {
	for _, tc := range []struct {
		input usecase.WeatherInput
	}{
		{usecase.WeatherInput{}}, {usecase.WeatherInput{Day: 2}}, {usecase.WeatherInput{Day: 4, Umbrella: true}}, {usecase.WeatherInput{Week: true}},
	} {
		data := makePlacePairPostback([]string{"鹿児島県（鹿児島市）", "和歌山県（和歌山市）"}, tc.input)
		assert.LessOrEqual(t, len(data), 300, "LINE の postback の上限")
		inputs, ok := parsePlacePairPostback(data)
		require.True(t, ok, data)
		require.Len(t, inputs, 2)
		assert.Equal(t, usecase.WeatherInput{Name: "鹿児島県（鹿児島市）", Lat: "31.56", Lon: "130.56", Day: tc.input.Day, Umbrella: tc.input.Umbrella, Week: tc.input.Week}, inputs[0])
		assert.Equal(t, usecase.WeatherInput{Name: "和歌山県（和歌山市）", Lat: "34.23", Lon: "135.17", Day: tc.input.Day, Umbrella: tc.input.Umbrella, Week: tc.input.Week}, inputs[1])
	}
	for _, data := range []string{
		"", "menu=keyboard", makePlacePostback(osakaPlace, 0, false), makeLocationPostback("1", "2", 0, false),
		"v=3&place=東京都&day=0&umbrella=0", "v=3&place=東京都&place=大阪&day=0&umbrella=0", "v=3&place=東京都&place=横浜市&place=堺市&day=0&umbrella=0",
		"v=3&place=東京都&place=横浜市&day=5&umbrella=0", "v=3&place=東京都&place=横浜市&day=week&umbrella=1", "v=3&place=東京都&place=横浜市&day=0&umbrella=2", "v=3&place=東京都&place=横浜市&day=0", "v=3&place=東京都&place=横浜市&day=0&umbrella=0&x=1",
	} {
		_, ok := parsePlacePairPostback(data)
		assert.False(t, ok, data)
	}
}

type pairReply struct {
	Messages []struct {
		Type       string `json:"type"`
		Text       string `json:"text"`
		AltText    string `json:"altText"`
		QuickReply *struct {
			Items []struct {
				Action struct {
					Label       string `json:"label"`
					Data        string `json:"data"`
					DisplayText string `json:"displayText"`
				} `json:"action"`
			} `json:"items"`
		} `json:"quickReply"`
	} `json:"messages"`
}

// sendPair は event を処理し、LINE への返信を返す。rejectCards のときは、カードを 400 で断る。
func sendPair(t *testing.T, event string, rejectCards bool, reports map[string]*presenter.WeatherReport) (replies []pairReply, inputs []usecase.WeatherInput) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reply pairReply
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &reply)
		replies = append(replies, reply)
		if rejectCards && len(reply.Messages) > 0 && reply.Messages[0].Type == "flex" {
			w.WriteHeader(http.StatusBadRequest)
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	m := mockusecase.NewWeatherInteractorMock()
	for name, report := range reports {
		m.On("GetWeatherReport", mock.MatchedBy(func(input *usecase.WeatherInput) bool { return input.Name == name })).Run(func(args mock.Arguments) {
			inputs = append(inputs, *args.Get(0).(*usecase.WeatherInput))
		}).Return(report)
	}
	c := NewWeatherLineController(m, "secret", "token")
	c.run = func(f func()) { f() }
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	w := httptest.NewRecorder()
	c.GetWeatherLine(w, signedRequest("secret", eventBody(event), true))
	require.Equal(t, http.StatusOK, w.Code)
	return replies, inputs
}

func pairReports() map[string]*presenter.WeatherReport {
	return map[string]*presenter.WeatherReport{
		osakaPlace: {Text: "大阪の返信", Card: &presenter.WeatherCard{Title: "明日", Place: osakaPlace}},
		tokyoPlace: {Text: "東京の返信", Card: &presenter.WeatherCard{Title: "明日", Place: tokyoPlace}},
	}
}

func TestTwoPlacesReply(t *testing.T) {
	event := textEvent("reply", "user", "明日の大阪と東京、傘いる？")
	replies, inputs := sendPair(t, event, false, pairReports())
	require.Len(t, inputs, 2)
	for i, name := range []string{osakaPlace, tokyoPlace} {
		assert.Equal(t, name, inputs[i].Name)
		assert.Equal(t, 1, inputs[i].Day)
		assert.True(t, inputs[i].Umbrella)
	}
	require.Len(t, replies, 1, "返信は 1 回で送る")
	messages := replies[0].Messages
	require.Len(t, messages, 2)
	assert.Equal(t, []string{"flex", "flex"}, []string{messages[0].Type, messages[1].Type})
	assert.Equal(t, "大阪の返信", messages[0].AltText)
	assert.Equal(t, "東京の返信", messages[1].AltText)
	assert.Nil(t, messages[0].QuickReply, "ボタンは最後のメッセージにだけ付ける")
	require.NotNil(t, messages[1].QuickReply)
	labels := []string{}
	for _, item := range messages[1].QuickReply.Items {
		labels = append(labels, item.Action.Label)
		got, ok := parsePlacePairPostback(item.Action.Data)
		require.True(t, ok, item.Action.Data)
		assert.Equal(t, osakaPlace, got[0].Name)
		assert.Equal(t, tokyoPlace, got[1].Name)
	}
	assert.Equal(t, []string{"今日", "明後日", "5日間"}, labels)
}

func TestTwoPlacesPostback(t *testing.T) {
	data, err := json.Marshal(makePlacePairPostback([]string{osakaPlace, tokyoPlace}, usecase.WeatherInput{Week: true}))
	require.NoError(t, err)
	event := `{"type":"postback","replyToken":"reply","source":{"type":"user","userId":"U1"},"timestamp":1,"mode":"active","webhookEventId":"id","deliveryContext":{"isRedelivery":false},"postback":{"data":` + string(data) + `}}`
	replies, inputs := sendPair(t, event, false, pairReports())
	require.Len(t, inputs, 2)
	assert.True(t, inputs[0].Week && inputs[1].Week)
	require.Len(t, replies, 1)
	assert.Len(t, replies[0].Messages, 2)
}

func TestTwoPlacesFallBackToText(t *testing.T) {
	event := textEvent("reply", "user", "大阪と東京")
	t.Run("LINE rejects the cards", func(t *testing.T) {
		replies, _ := sendPair(t, event, true, pairReports())
		require.Len(t, replies, 2)
		messages := replies[1].Messages
		require.Len(t, messages, 2)
		assert.Equal(t, "大阪の返信", messages[0].Text)
		assert.Equal(t, "東京の返信", messages[1].Text)
		assert.Nil(t, messages[0].QuickReply)
		assert.NotNil(t, messages[1].QuickReply)
	})
	t.Run("one place has no weather", func(t *testing.T) {
		reports := pairReports()
		reports[osakaPlace] = &presenter.WeatherReport{Text: "取得できませんでした"}
		replies, _ := sendPair(t, event, false, reports)
		require.Len(t, replies, 1)
		messages := replies[0].Messages
		require.Len(t, messages, 2)
		assert.Equal(t, "text", messages[0].Type)
		assert.Equal(t, "取得できませんでした", messages[0].Text)
		assert.Equal(t, "flex", messages[1].Type)
		require.NotNil(t, messages[1].QuickReply)
		assert.Equal(t, "もう一度", messages[1].QuickReply.Items[0].Action.Label)
		got, ok := parsePlacePairPostback(messages[1].QuickReply.Items[0].Action.Data)
		require.True(t, ok)
		assert.Len(t, got, 2)
	})
}

func TestTwoPlacesOutOfRangeDate(t *testing.T) {
	replies, inputs := sendPair(t, textEvent("reply", "user", "来週の大阪と東京"), false, pairReports())
	assert.Empty(t, inputs)
	require.Len(t, replies, 1)
	require.Len(t, replies[0].Messages, 1)
	assert.Equal(t, weatherLineUnsupportedDate, replies[0].Messages[0].Text)
	require.NotNil(t, replies[0].Messages[0].QuickReply)
	_, ok := parsePlacePairPostback(replies[0].Messages[0].QuickReply.Items[0].Action.Data)
	assert.True(t, ok)
}

func TestTwoPlacesInGroupNeedWeatherIntent(t *testing.T) {
	replies, _ := sendPair(t, sourcedTextEvent("reply", "group", "group-id", "大阪と東京で会議"), false, pairReports())
	assert.Empty(t, replies)
	replies, _ = sendPair(t, sourcedTextEvent("reply", "group", "group-id", "明日の大阪と東京の天気"), false, pairReports())
	require.Len(t, replies, 1)
	assert.Len(t, replies[0].Messages, 2)
}
