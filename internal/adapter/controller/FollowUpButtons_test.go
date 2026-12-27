package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// followUpButton は返信に付くボタン 1 つの期待値。day は postback の day の値をそのまま書く
type followUpButton struct{ label, display, day, umbrella string }

var (
	buttonToday    = followUpButton{"今日", "今日の天気", "0", "0"}
	buttonTomorrow = followUpButton{"明日", "明日の天気", "1", "0"}
	buttonDay2     = followUpButton{"明後日", "明後日の天気", "2", "0"}
	buttonWeek     = followUpButton{"5日間", "5日間の天気", "week", "0"}
)

// followUpCases は、見ている天気ごとのボタンの正解の表。実装の関数からは作らない
var followUpCases = []struct {
	name, day, umbrella string
	want                []followUpButton
}{
	{"今日", "0", "0", []followUpButton{buttonTomorrow, buttonDay2, {"傘いる？", "傘いる？", "0", "1"}, buttonWeek}},
	{"明日", "1", "0", []followUpButton{buttonToday, buttonDay2, {"傘いる？", "明日、傘いる？", "1", "1"}, buttonWeek}},
	{"明後日", "2", "0", []followUpButton{buttonToday, buttonTomorrow, {"傘いる？", "明後日、傘いる？", "2", "1"}, buttonWeek}},
	{"3日後", "3", "0", []followUpButton{buttonToday, buttonTomorrow, buttonDay2, {"傘いる？", "3日後、傘いる？", "3", "1"}, buttonWeek}},
	{"4日後", "4", "0", []followUpButton{buttonToday, buttonTomorrow, buttonDay2, {"傘いる？", "4日後、傘いる？", "4", "1"}, buttonWeek}},
	{"今日の傘", "0", "1", []followUpButton{buttonTomorrow, buttonDay2, buttonWeek}},
	{"明日の傘", "1", "1", []followUpButton{buttonToday, buttonDay2, buttonWeek}},
	{"明後日の傘", "2", "1", []followUpButton{buttonToday, buttonTomorrow, buttonWeek}},
	{"3日後の傘", "3", "1", []followUpButton{buttonToday, buttonTomorrow, buttonDay2, buttonWeek}},
	{"4日後の傘", "4", "1", []followUpButton{buttonToday, buttonTomorrow, buttonDay2, buttonWeek}},
	{"5日間", "week", "0", []followUpButton{buttonToday, buttonTomorrow, buttonDay2}},
}

const osakaName = "大阪府（大阪市）"

func placeData(day, umbrella string) url.Values {
	return url.Values{"v": {"2"}, "place": {osakaName}, "day": {day}, "umbrella": {umbrella}}
}

func locationData(day, umbrella string) url.Values {
	return url.Values{"v": {"1"}, "lat": {"34.69"}, "lon": {"135.50"}, "day": {day}, "umbrella": {umbrella}}
}

// assertFollowUpButtons は、ボタンの並び・表示・data が期待と完全に同じことを確かめる
func assertFollowUpButtons(t *testing.T, message map[string]any, want []followUpButton, data func(day, umbrella string) url.Values) {
	t.Helper()
	quickReply, ok := message["quickReply"].(map[string]any)
	require.True(t, ok, "ボタンがない")
	items := quickReply["items"].([]any)
	got := make([]followUpButton, 0, len(items))
	for _, raw := range items {
		item := raw.(map[string]any)
		action := item["action"].(map[string]any)
		require.Equal(t, "action", item["type"])
		require.Equal(t, "postback", action["type"])
		values, err := url.ParseQuery(action["data"].(string))
		require.NoError(t, err)
		require.Equal(t, data(values.Get("day"), values.Get("umbrella")), values)
		got = append(got, followUpButton{action["label"].(string), action["displayText"].(string), values.Get("day"), values.Get("umbrella")})
	}
	assert.Equal(t, want, got)
}

// callLine は event を受信させ、偽の LINE が受け取った返信とログを返す。statuses は応答の状態コードの並び
func callLine(t *testing.T, m *mockusecase.WeatherInteractorMock, event string, statuses ...int) (messages []map[string]any, logs string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Messages []map[string]any `json:"messages"`
		}
		_ = json.Unmarshal(body, &payload)
		messages = append(messages, payload.Messages...)
		status := http.StatusOK
		if len(messages) <= len(statuses) {
			status = statuses[len(messages)-1]
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"reason","details":[{"message":"SECRETDETAIL"}]}`))
	}))
	defer server.Close()
	var buffer bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buffer)
	defer log.SetOutput(old)
	c := NewWeatherLineController(m, "secret", "token")
	c.run = func(f func()) { f() }
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	w := httptest.NewRecorder()
	c.GetWeatherLine(w, signedRequest("secret", eventBody(event), true))
	require.Equal(t, http.StatusOK, w.Code)
	return messages, buffer.String()
}

func cardReport() *presenter.WeatherReport {
	return &presenter.WeatherReport{Text: "天気の文", Card: &presenter.WeatherCard{Title: "今の天気", Place: osakaName, Kind: presenter.Sunny, Condition: "晴れ", Temp: "7°"}}
}

func TestFollowUpButtons(t *testing.T) {
	kinds := map[string]string{"0": "now", "1": "tomorrow", "2": "day2", "3": "day3", "4": "day4", "week": "week"}
	for _, source := range []struct {
		name string
		data func(day, umbrella string) url.Values
	}{{"place", placeData}, {"location", locationData}} {
		for _, tc := range followUpCases {
			t.Run(source.name+"/"+tc.name, func(t *testing.T) {
				for _, failed := range []bool{false, true} {
					report, want := cardReport(), tc.want
					if failed {
						report = &presenter.WeatherReport{Text: "取得できませんでした"}
						want = append([]followUpButton{{"もう一度", "もう一度", tc.day, tc.umbrella}}, tc.want...)
					}
					var input usecase.WeatherInput
					m := mockusecase.NewWeatherInteractorMock()
					m.On("GetWeatherReport", mock.Anything).Run(func(args mock.Arguments) { input = *args.Get(0).(*usecase.WeatherInput) }).Return(report).Once()
					messages, logs := callLine(t, m, postbackEvent("reply", "user", source.data(tc.day, tc.umbrella).Encode(), false))
					m.AssertNumberOfCalls(t, "GetWeatherReport", 1)
					require.Len(t, messages, 1)
					if failed {
						assert.Equal(t, "text", messages[0]["type"])
						assert.Equal(t, "取得できませんでした", messages[0]["text"])
					} else {
						assert.Equal(t, "flex", messages[0]["type"])
						assert.Equal(t, "天気の文", messages[0]["altText"])
						validateFlexJSON(t, messages[0]["contents"])
					}
					assertFollowUpButtons(t, messages[0], want, source.data)
					assert.Contains(t, logs, "LINE reply: kind="+source.name+"-"+kinds[tc.day]+" ok=true")
					assert.Equal(t, tc.day == "week", input.Week)
					assert.Equal(t, tc.umbrella == "1", input.Umbrella)
					assert.Equal(t, source.name == "location", input.LocalDate)
					if input.Week {
						assert.Zero(t, input.Day)
					}
				}
			})
		}
	}
}

func TestFollowUpButtonsForMessages(t *testing.T) {
	for _, tc := range []struct {
		event string
		want  []followUpButton
		data  func(day, umbrella string) url.Values
	}{
		{textEvent("reply", "user", "大阪"), followUpCases[0].want, placeData},
		{textEvent("reply", "user", "明日の大阪"), followUpCases[1].want, placeData},
		{textEvent("reply", "user", "明日の大阪、傘いる？"), followUpCases[6].want, placeData},
		{textEvent("reply", "user", "大阪の週間天気"), followUpCases[10].want, placeData},
		{sourcedTextEvent("reply", "group", "group", "大阪の天気"), followUpCases[0].want, placeData},
		{locationEvent("reply", "user", "title", "address", 34.6912, 135.5011), followUpCases[0].want, locationData},
	} {
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.Anything).Return(cardReport()).Once()
		messages, _ := callLine(t, m, tc.event)
		require.Len(t, messages, 1, tc.event)
		assert.Equal(t, "flex", messages[0]["type"])
		assertFollowUpButtons(t, messages[0], tc.want, tc.data)
	}
	m := mockusecase.NewWeatherInteractorMock()
	messages, _ := callLine(t, m, textEvent("reply", "user", "来週の大阪"))
	require.Len(t, messages, 1)
	assert.Equal(t, weatherLineUnsupportedDate, messages[0]["text"])
	assertFollowUpButtons(t, messages[0], []followUpButton{buttonToday, buttonTomorrow, buttonDay2, buttonWeek}, placeData)
	m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
}

func TestRejectedCardIsSentAgainAsText(t *testing.T) {
	for _, tc := range []struct {
		status, sent int
	}{{http.StatusBadRequest, 2}, {http.StatusUnauthorized, 1}, {http.StatusTooManyRequests, 1}, {http.StatusInternalServerError, 1}} {
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.Anything).Return(cardReport()).Once()
		messages, logs := callLine(t, m, textEvent("reply-token-mark", "user", "大阪"), tc.status)
		require.Len(t, messages, tc.sent)
		assert.NotContains(t, logs, "SECRETDETAIL")
		assert.NotContains(t, logs, "reply-token-mark")
		if tc.sent == 1 {
			assert.Contains(t, logs, "ok=false")
			continue
		}
		assert.Equal(t, "text", messages[1]["type"])
		assert.Equal(t, "天気の文", messages[1]["text"])
		assert.Equal(t, messages[0]["quickReply"], messages[1]["quickReply"])
		assert.Contains(t, logs, "LINE card rejected: status 400: reason")
		assert.Contains(t, logs, "ok=true")
	}
}

func TestWeekWords(t *testing.T) {
	for _, text := range []string{"大阪の週間天気", "週間予報 大阪", "大阪の1週間の天気", "大阪の１週間の天気", "大阪 一週間", "大阪5日間", "大阪の５日間の天気", "大阪、五日間", "Osaka weekly forecast", "大阪の天気を1週間分"} {
		input := new(usecase.WeatherInput)
		_, get, kind := weatherLineReply(text, true, input)
		assert.Equal(t, usecase.WeatherInput{Week: true}, *input, text)
		assert.True(t, get, text)
		assert.Equal(t, "week", kind, text)
	}
	for _, text := range []string{"1週間後の大阪", "一週間後の大阪", "１週間後の大阪", "1週間前の大阪", "2週間の大阪", "２週間大阪", "二週間大阪", "大阪に3週間", "大阪に15日間", "大阪に25日間", "大阪に十五日間", "来週の大阪", "今週の大阪", "週末の大阪", "大阪", "明日の大阪", "biweekly 大阪"} {
		input := new(usecase.WeatherInput)
		_, _, kind := weatherLineReply(text, true, input)
		assert.False(t, input.Week, text)
		assert.NotEqual(t, "week", kind, text)
	}
	for text, want := range map[string]bool{"大阪の週間天気": true, "大阪に5日間行く": false, "大阪で1週間休み": false} {
		assert.Equal(t, want, hasGroupWeatherIntent(text), text)
	}
}
