package controller

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

func weatherReport(text string) *presenter.WeatherReport { return &presenter.WeatherReport{Text: text} }

type replyRecord struct {
	path, authorization, replyToken, text string
	typeName                              string
	quickReply                            json.RawMessage
}

func TestWeatherLineReply(t *testing.T) {
	assert.Equal(t, "地名（例: 大阪、横浜）か位置情報を送ると、その場所の天気をお知らせします。\n「明日の大阪」「大阪、傘いる？」のようにも聞けます。", weatherLineUsageGuidance)
	for _, tc := range []struct {
		name, message string
		found         bool
		wantReply     string
		wantWeather   bool
		wantKind      string
		wantDay       int
		wantUmbrella  bool
	}{
		{name: "place not found", message: "明日の東京", wantReply: weatherLineUsageGuidance, wantKind: "guidance"},
		{name: "tomorrow", message: "明日の大阪、傘", found: true, wantWeather: true, wantKind: "tomorrow", wantDay: 1, wantUmbrella: true},
		{name: "day after tomorrow in kanji", message: "明後日の大阪", found: true, wantWeather: true, wantKind: "day2", wantDay: 2},
		{name: "day after tomorrow in hiragana", message: "あさっての大阪", found: true, wantWeather: true, wantKind: "day2", wantDay: 2},
		{name: "asuka place is not tomorrow", message: "奈良県明日香村の天気", found: true, wantWeather: true, wantKind: "now"},
		{name: "tomorrow before asuka place", message: "明日の奈良県明日香村", found: true, wantWeather: true, wantKind: "tomorrow", wantDay: 1},
		{name: "sun umbrella is not umbrella intent", message: "大阪、日傘いる？", found: true, wantWeather: true, wantKind: "now"},
		{name: "tomorrow in asu form", message: "あすの大阪", found: true, wantWeather: true, wantKind: "tomorrow", wantDay: 1},
		{name: "day after tomorrow variant", message: "明々後日の大阪", found: true, wantWeather: true, wantKind: "day3", wantDay: 3},
		{name: "alternate day after tomorrow variant", message: "明明後日の大阪", found: true, wantWeather: true, wantKind: "day3", wantDay: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := new(usecase.WeatherInput)
			reply, shouldGetWeather, kind := weatherLineReply(tc.message, tc.found, input)
			assert.Equal(t, tc.wantReply, reply)
			assert.Equal(t, tc.wantWeather, shouldGetWeather)
			assert.Equal(t, tc.wantKind, kind)
			assert.Equal(t, tc.wantDay, input.Day)
			assert.Equal(t, tc.wantUmbrella, input.Umbrella)
		})
	}
}

func signedRequest(secret string, body []byte, valid bool) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/callback", bytes.NewReader(body))
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !valid {
		signature = "invalid"
	}
	req.Header.Set("X-Line-Signature", signature)
	return req
}

func eventBody(event string) []byte { return []byte(`{"events":[` + event + `]}`) }

func textEvent(token, user, value string) string {
	return fmt.Sprintf(`{"type":"message","replyToken":%q,"source":{"type":"user","userId":%q},"timestamp":0,"message":{"type":"text","id":"1","text":%q}}`, token, user, value)
}

func sourcedTextEvent(token, sourceType, sourceID, value string) string {
	return fmt.Sprintf(`{"type":"message","replyToken":%q,"source":{"type":%q,"%s":%q},"timestamp":0,"message":{"type":"text","id":"1","text":%q}}`, token, sourceType, map[string]string{"group": "groupId", "room": "roomId"}[sourceType], sourceID, value)
}

func stickerEvent(token, user string) string {
	return fmt.Sprintf(`{"type":"message","replyToken":%q,"source":{"type":"user","userId":%q},"timestamp":0,"message":{"type":"sticker","id":"3","packageId":"1","stickerId":"1"}}`, token, user)
}

func sourcedLocationEvent(token, sourceType, sourceID string, lat, lon float64) string {
	return fmt.Sprintf(`{"type":"message","replyToken":%q,"source":{"type":%q,"%s":%q},"timestamp":0,"message":{"type":"location","id":"2","title":"title","address":"address","latitude":%v,"longitude":%v}}`, token, sourceType, map[string]string{"group": "groupId", "room": "roomId"}[sourceType], sourceID, lat, lon)
}

func sourcedPostbackEvent(token, sourceType, sourceID, data string) string {
	return fmt.Sprintf(`{"type":"postback","replyToken":%q,"source":{"type":%q,"%s":%q},"timestamp":0,"postback":{"data":%q}}`, token, sourceType, map[string]string{"group": "groupId", "room": "roomId"}[sourceType], sourceID, data)
}

func followEvent(token, user string) string {
	return fmt.Sprintf(`{"type":"follow","replyToken":%q,"source":{"type":"user","userId":%q},"timestamp":0}`, token, user)
}

func locationEvent(token, user, title, address string, lat, lon float64) string {
	return fmt.Sprintf(`{"type":"message","replyToken":%q,"source":{"type":"user","userId":%q},"timestamp":0,"message":{"type":"location","id":"2","title":%q,"address":%q,"latitude":%v,"longitude":%v}}`, token, user, title, address, lat, lon)
}

func postbackEvent(token, user, data string, redelivery bool) string {
	return fmt.Sprintf(`{"type":"postback","replyToken":%q,"source":{"type":"user","userId":%q},"timestamp":0,"deliveryContext":{"isRedelivery":%t},"postback":{"data":%q}}`, token, user, redelivery, data)
}

// assertRetryFollowUp は、天気を取得できなかった返信に「もう一度」と続きのボタンが付くことを確かめる
func assertRetryFollowUp(t *testing.T, quickReply json.RawMessage, day, umbrella string, data func(day, umbrella string) url.Values) {
	t.Helper()
	var buttons any
	require.NoError(t, json.Unmarshal(quickReply, &buttons))
	want := []followUpButton{{"もう一度", "もう一度", day, umbrella}}
	for _, tc := range followUpCases {
		if tc.day == day && tc.umbrella == umbrella {
			want = append(want, tc.want...)
		}
	}
	require.Greater(t, len(want), 1)
	assertFollowUpButtons(t, map[string]any{"quickReply": buttons}, want, data)
}

func assertGuidanceQuickReply(t *testing.T, raw json.RawMessage) {
	t.Helper()
	var got struct {
		Items []struct {
			Type   string `json:"type"`
			Action struct {
				Type  string `json:"type"`
				Label string `json:"label"`
				Text  string `json:"text"`
			} `json:"action"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Len(t, got.Items, 4)
	for i, want := range []struct{ typ, label, text string }{
		{"location", "位置情報を送る", ""},
		{"message", "大阪の天気", "大阪の天気"},
		{"message", "明日の大阪", "明日の大阪"},
		{"message", "大阪、傘いる？", "大阪、傘いる？"},
	} {
		assert.Equal(t, "action", got.Items[i].Type)
		assert.Equal(t, want.typ, got.Items[i].Action.Type)
		assert.Equal(t, want.label, got.Items[i].Action.Label)
		assert.Equal(t, want.text, got.Items[i].Action.Text)
	}
}

func TestWeatherLineController_GetWeatherLine(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	var mu sync.Mutex
	var records []replyRecord
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ReplyToken string `json:"replyToken"`
			Messages   []struct {
				Type       string          `json:"type"`
				Text       string          `json:"text"`
				QuickReply json.RawMessage `json:"quickReply"`
			} `json:"messages"`
		}
		requestBody, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(requestBody, &payload)
		mu.Lock()
		records = append(records, replyRecord{r.URL.Path, r.Header.Get("Authorization"), payload.ReplyToken, payload.Messages[0].Text, payload.Messages[0].Type, payload.Messages[0].QuickReply})
		currentStatus := status
		mu.Unlock()
		w.WriteHeader(currentStatus)
		if currentStatus != http.StatusOK {
			// 要求の内容がエラー応答に含まれていても、ログに残さないことを確かめる
			_, _ = fmt.Fprintf(w, `{"message":"Invalid reply token","request":%s}`, requestBody)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()

	reset := func() { mu.Lock(); records = nil; status = http.StatusOK; mu.Unlock() }
	getRecords := func() []replyRecord { mu.Lock(); defer mu.Unlock(); return append([]replyRecord(nil), records...) }
	newController := func(m *mockusecase.WeatherInteractorMock) *WeatherLineController {
		c := NewWeatherLineController(m, secret, token)
		c.run = func(f func()) { f() }
		c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
		return c
	}
	invoke := func(c *WeatherLineController, body []byte, valid bool) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c.GetWeatherLine(w, signedRequest(secret, body, valid))
		return w
	}

	t.Run("guidance follow and sticker share quick replies", func(t *testing.T) {
		for _, tc := range []struct {
			name, event, want string
		}{{"guidance", textEvent("guidance-token", "user", "こんにちは"), weatherLineUsageGuidance}, {"follow", followEvent("follow-token", "user"), "友だち追加ありがとうございます。\n" + weatherLineUsageGuidance}, {"sticker", stickerEvent("sticker-token", "user"), weatherLineUsageGuidance}} {
			t.Run(tc.name, func(t *testing.T) {
				reset()
				var logs bytes.Buffer
				old := log.Writer()
				log.SetOutput(&logs)
				defer log.SetOutput(old)
				m := mockusecase.NewWeatherInteractorMock()
				assert.Equal(t, 200, invoke(newController(m), eventBody(tc.event), true).Code)
				assert.Contains(t, logs.String(), "LINE reply: kind="+tc.name+" ok=true redelivery=false")
				for _, private := range []string{"-token", "user", "こんにちは"} {
					assert.NotContains(t, logs.String(), private)
				}
				records := getRecords()
				require.Len(t, records, 1)
				assert.Equal(t, tc.want, records[0].text)
				assertGuidanceQuickReply(t, records[0].quickReply)
				m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
			})
		}
	})
	t.Run("zero token ignores follow and sticker", func(t *testing.T) {
		for _, event := range []string{followEvent(strings.Repeat("0", 32), "user"), stickerEvent(strings.Repeat("0", 32), "user")} {
			reset()
			m := mockusecase.NewWeatherInteractorMock()
			assert.Equal(t, 200, invoke(newController(m), eventBody(event), true).Code)
			assert.Empty(t, getRecords())
			m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
		}
	})
	t.Run("group and room text requires place and weather intent", func(t *testing.T) {
		for _, sourceType := range []string{"group", "room"} {
			for _, tc := range []struct {
				text           string
				reply, weather bool
			}{
				{"大阪", false, false}, {"大阪行きたい", false, false}, {"こんにちは", false, false}, {"傘忘れた", false, false}, {"奈良県明日香村", false, false}, {"今大阪にいる", false, false}, {"30日大阪行く", false, false}, {"来週大阪行く", false, false}, {"小雨のみとの予報です", false, false}, {"おはなは明日届く", false, false}, {"大阪 training", false, false}, {"大阪trainで行く", false, false}, {"大阪できょうだいと会う", false, false}, {"大阪のあすなろ", false, false},
				{"大阪の天気", true, true}, {"おおさかのてんき", true, true}, {"明日の大阪", true, true}, {"大阪、傘いる？", true, true}, {"来週の大阪の天気", true, false},
				{"あすの大阪", true, true}, {"きょうの大阪", true, true}, {"3日先の大阪", true, true}, {"weather in Osaka", true, true}, {"大阪、あすは？", true, true}, {"Osaka tomorrow", false, false}, {"本日の大阪", true, true},
			} {
				reset()
				m := mockusecase.NewWeatherInteractorMock()
				if tc.weather {
					m.On("GetWeatherReport", mock.Anything).Return(weatherReport("forecast")).Once()
				}
				assert.Equal(t, 200, invoke(newController(m), eventBody(sourcedTextEvent("group-token", sourceType, "private-group-id", tc.text)), true).Code)
				records := getRecords()
				if tc.reply {
					require.Len(t, records, 1)
				} else {
					assert.Empty(t, records)
				}
				if tc.text == "来週の大阪の天気" {
					assert.Equal(t, weatherLineUnsupportedDate, records[0].text)
				}
				m.AssertExpectations(t)
			}
		}
	})
	t.Run("group location and location button still reply", func(t *testing.T) {
		reset()
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.Anything).Return(weatherReport("forecast")).Twice()
		body := eventBody(sourcedLocationEvent("group-location-token", "group", "private-group-id", 34.7, 135.5) + "," + sourcedPostbackEvent("group-button-token", "group", "private-group-id", makeLocationPostback("34.7", "135.5", 1, false)))
		assert.Equal(t, 200, invoke(newController(m), body, true).Code)
		records := getRecords()
		require.Len(t, records, 2)
		assert.Equal(t, "group-location-token", records[0].replyToken)
		assert.Equal(t, "group-button-token", records[1].replyToken)
		m.AssertExpectations(t)
	})

	t.Run("reply logs identify the request kind", func(t *testing.T) {
		for _, tc := range []struct{ name, event, kind string }{
			{"guidance", textEvent("reply-token", "user", "こんにちは"), "guidance"},
			{"unsupported date", textEvent("reply-token", "user", "来週の大阪"), "unsupported-date"},
			{"now", textEvent("reply-token", "user", "大阪"), "now"},
			{"tomorrow", textEvent("reply-token", "user", "明日の大阪"), "tomorrow"},
			{"day 2", textEvent("reply-token", "user", "明後日の大阪"), "day2"},
			{"day 3", textEvent("reply-token", "user", "しあさっての大阪"), "day3"},
			{"day 4", textEvent("reply-token", "user", "4日後の大阪"), "day4"},
			{"location", locationEvent("reply-token", "user", "title", "address", 1, 2), "location"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				reset()
				m := mockusecase.NewWeatherInteractorMock()
				if tc.kind == "now" || tc.kind == "tomorrow" || tc.kind == "day2" || tc.kind == "day3" || tc.kind == "day4" || tc.kind == "location" {
					m.On("GetWeatherReport", mock.Anything).Return(weatherReport("safe reply")).Once()
				}
				var logs bytes.Buffer
				old := log.Writer()
				oldFlags := log.Flags()
				log.SetFlags(0)
				log.SetOutput(&logs)
				defer func() { log.SetOutput(old); log.SetFlags(oldFlags) }()
				assert.Equal(t, http.StatusOK, invoke(newController(m), eventBody(tc.event), true).Code)
				assert.Equal(t, "LINE reply: kind="+tc.kind+" ok=true redelivery=false\n", logs.String())
			})
		}
	})
	t.Run("reply log records failures and redelivery", func(t *testing.T) {
		reset()
		mu.Lock()
		status = http.StatusInternalServerError
		mu.Unlock()
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.Anything).Return(weatherReport("safe reply")).Once()
		var logs bytes.Buffer
		old := log.Writer()
		oldFlags := log.Flags()
		log.SetFlags(0)
		log.SetOutput(&logs)
		defer func() { log.SetOutput(old); log.SetFlags(oldFlags) }()
		event := strings.TrimSuffix(textEvent("reply-token", "user", "大阪"), "}") + `,"deliveryContext":{"isRedelivery":true}}`
		assert.Equal(t, http.StatusOK, invoke(newController(m), eventBody(event), true).Code)
		assert.Contains(t, logs.String(), "LINE reply: kind=now ok=false redelivery=true")
	})
	t.Run("connection check does not emit reply log", func(t *testing.T) {
		m := mockusecase.NewWeatherInteractorMock()
		var logs bytes.Buffer
		old := log.Writer()
		oldFlags := log.Flags()
		log.SetFlags(0)
		log.SetOutput(&logs)
		defer func() { log.SetOutput(old); log.SetFlags(oldFlags) }()
		assert.Equal(t, http.StatusOK, invoke(newController(m), eventBody(textEvent(strings.Repeat("0", 32), "user", "大阪")), true).Code)
		assert.NotContains(t, logs.String(), "LINE reply:")
	})

	t.Run("invalid signature and malformed JSON", func(t *testing.T) {
		for _, tc := range []struct {
			body  []byte
			valid bool
			code  int
		}{{eventBody(textEvent("r", "u", "x")), false, 400}, {[]byte("not json"), true, 500}} {
			reset()
			m := mockusecase.NewWeatherInteractorMock()
			c := newController(m)
			assert.Equal(t, tc.code, invoke(c, tc.body, tc.valid).Code)
			m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
			assert.Empty(t, getRecords())
		}
	})
	t.Run("text and location reply", func(t *testing.T) {
		for _, tc := range []struct {
			body                              []byte
			name, lat, lon, reply, replyToken string
		}{
			{eventBody(textEvent("text-reply", "user", "大阪の天気")), "大阪府（大阪市）", "34.69", "135.50", "forecast text", "text-reply"},
			{eventBody(locationEvent("location-reply", "user", "title", "address", 34.7, 135.5)), "", "34.7", "135.5", "location forecast", "location-reply"},
		} {
			reset()
			m := mockusecase.NewWeatherInteractorMock()
			var got usecase.WeatherInput
			m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) { got = *args.Get(0).(*usecase.WeatherInput) }).Return(weatherReport(tc.reply)).Once()
			assert.Equal(t, 200, invoke(newController(m), tc.body, true).Code)
			assert.Equal(t, tc.name, got.Name)
			assert.Equal(t, tc.lat, got.Lat)
			assert.Equal(t, tc.lon, got.Lon)
			r := getRecords()
			require.Len(t, r, 1)
			assert.Equal(t, "/v2/bot/message/reply", r[0].path)
			assert.Equal(t, "Bearer "+token, r[0].authorization)
			assert.Equal(t, tc.replyToken, r[0].replyToken)
			assert.Equal(t, tc.reply, r[0].text)
			assert.Equal(t, "text", r[0].typeName)
			data := placeData
			if tc.name == "" {
				data = func(day, umbrella string) url.Values {
					return url.Values{"v": {"1"}, "lat": {"34.70"}, "lon": {"135.50"}, "day": {day}, "umbrella": {umbrella}}
				}
			}
			assertRetryFollowUp(t, r[0].quickReply, "0", "0", data)
			m.AssertExpectations(t)
		}
	})
	t.Run("postback quick reply returns the full forecast input", func(t *testing.T) {
		for _, tc := range []struct {
			label, display string
			day            int
			umbrella       bool
			kind           string
		}{
			{"明日", "明日の天気", 1, false, "location-tomorrow"},
			{"明後日", "明後日の天気", 2, false, "location-day2"},
			{"傘いる？", "傘いる？", 0, true, "location-now"},
		} {
			t.Run(tc.kind, func(t *testing.T) {
				reset()
				data := makeLocationPostback("34.69", "135.50", tc.day, tc.umbrella)
				m := mockusecase.NewWeatherInteractorMock()
				var got usecase.WeatherInput
				m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) { got = *args.Get(0).(*usecase.WeatherInput) }).Return(weatherReport("forecast response")).Once()
				c := newController(m)
				var logs bytes.Buffer
				old := log.Writer()
				oldFlags := log.Flags()
				log.SetFlags(0)
				log.SetOutput(&logs)
				defer func() { log.SetOutput(old); log.SetFlags(oldFlags) }()
				assert.Equal(t, http.StatusOK, invoke(c, eventBody(postbackEvent("postback-token", "postback-user", data, true)), true).Code)
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				assert.NoError(t, c.Wait(ctx))
				assert.Equal(t, usecase.WeatherInput{Name: "", Lat: "34.69", Lon: "135.50", Day: tc.day, Umbrella: tc.umbrella, LocalDate: true}, got)
				records := getRecords()
				require.Len(t, records, 1)
				assert.Equal(t, "postback-token", records[0].replyToken)
				assert.Equal(t, "forecast response", records[0].text)
				assertRetryFollowUp(t, records[0].quickReply, strconv.Itoa(tc.day), map[bool]string{false: "0", true: "1"}[tc.umbrella], locationData)
				assert.Equal(t, "LINE reply: kind="+tc.kind+" ok=true redelivery=true\n", logs.String())
				for _, private := range []string{"postback-token", "postback-user", data, "34.69", "135.50", "forecast response"} {
					assert.NotContains(t, logs.String(), private)
				}
				m.AssertExpectations(t)
			})
		}
	})
	t.Run("invalid postback has no side effects", func(t *testing.T) {
		reset()
		m := mockusecase.NewWeatherInteractorMock()
		c := newController(m)
		assert.Equal(t, http.StatusOK, invoke(c, eventBody(postbackEvent("reply-secret", "user-secret", "invalid-private-data", false)), true).Code)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		assert.NoError(t, c.Wait(ctx))
		m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
		assert.Empty(t, getRecords())
	})
	t.Run("unsupported text replies with usage guidance", func(t *testing.T) {
		const guidance = weatherLineUsageGuidance
		for _, input := range []string{"こんにちは"} {
			t.Run(input, func(t *testing.T) {
				reset()
				m := mockusecase.NewWeatherInteractorMock()
				assert.Equal(t, 200, invoke(newController(m), eventBody(textEvent("guidance-token", "user", input)), true).Code)
				m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
				r := getRecords()
				require.Len(t, r, 1)
				assert.Equal(t, "guidance-token", r[0].replyToken)
				assert.Equal(t, guidance, r[0].text)
				assertGuidanceQuickReply(t, r[0].quickReply)
			})
		}
	})
	t.Run("guidance does not prevent a later valid text reply", func(t *testing.T) {
		reset()
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Return(weatherReport("大阪の天気")).Once()
		body := eventBody(textEvent("guidance-token", "user", "こんにちは") + "," + textEvent("osaka-token", "user", "大阪"))
		assert.Equal(t, 200, invoke(newController(m), body, true).Code)
		r := getRecords()
		require.Len(t, r, 2)
		assert.Equal(t, "guidance-token", r[0].replyToken)
		assert.Equal(t, weatherLineUsageGuidance, r[0].text)
		assertGuidanceQuickReply(t, r[0].quickReply)
		assert.Equal(t, "osaka-token", r[1].replyToken)
		assert.Equal(t, "大阪の天気", r[1].text)
		m.AssertExpectations(t)
	})
	t.Run("place name in the middle of the text is found", func(t *testing.T) {
		reset()
		m := mockusecase.NewWeatherInteractorMock()
		var got usecase.WeatherInput
		m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) { got = *args.Get(0).(*usecase.WeatherInput) }).Return(weatherReport("東京の天気")).Once()
		assert.Equal(t, 200, invoke(newController(m), eventBody(textEvent("tokyo-token", "user", "今日の東京")), true).Code)
		assert.Equal(t, "東京都", got.Name)
		r := getRecords()
		require.Len(t, r, 1)
		assert.Equal(t, "tokyo-token", r[0].replyToken)
		assert.Equal(t, "東京の天気", r[0].text)
		m.AssertExpectations(t)
	})
	t.Run("tomorrow and umbrella intent", func(t *testing.T) {
		for _, tc := range []struct {
			text string
			want usecase.WeatherInput
			call bool
		}{
			{"明日の大阪", usecase.WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50", Day: 1}, true},
			{"大阪、傘いる？", usecase.WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50", Umbrella: true}, true},
			{"明日の大阪、傘いる？", usecase.WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50", Day: 1, Umbrella: true}, true},
			{"あしたの横浜", usecase.WeatherInput{Name: "横浜市", Lat: "35.45", Lon: "139.64", Day: 1}, true},
			{"明後日の大阪", usecase.WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50", Day: 2}, true}, {"あさっての大阪", usecase.WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50", Day: 2}, true}, {"4日後の札幌、傘いる？", usecase.WeatherInput{Name: "札幌市", Lat: "43.06", Lon: "141.35", Day: 4, Umbrella: true}, true}, {"来週の大阪", usecase.WeatherInput{}, false}, {"傘いる？", usecase.WeatherInput{}, false}, {"明日", usecase.WeatherInput{}, false},
		} {
			t.Run(tc.text, func(t *testing.T) {
				reset()
				m := mockusecase.NewWeatherInteractorMock()
				if tc.call {
					m.On("GetWeatherReport", mock.Anything).Return(weatherReport("reply")).Once()
				}
				assert.Equal(t, 200, invoke(newController(m), eventBody(textEvent("intent-token", "user", tc.text)), true).Code)
				if tc.call {
					m.AssertCalled(t, "GetWeatherReport", &tc.want)
					assert.Equal(t, "reply", getRecords()[0].text)
				} else {
					m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
					records := getRecords()
					require.Len(t, records, 1)
					if strings.Contains(tc.text, "来週") {
						assert.Equal(t, weatherLineUnsupportedDate, records[0].text)
					} else {
						assert.Equal(t, weatherLineUsageGuidance, records[0].text)
					}
				}
				m.AssertExpectations(t)
			})
		}
	})
	t.Run("ignored events", func(t *testing.T) {
		for _, event := range []string{textEvent(strings.Repeat("0", 32), "u", "x"), locationEvent(strings.Repeat("0", 32), "u", "t", "a", 1, 2), `{"type":"unfollow","source":{"type":"user","userId":"u"},"timestamp":0}`, `{"type":"message","replyToken":"image-token","source":{"type":"user","userId":"u"},"timestamp":0,"message":{"type":"image","id":"4","contentProvider":{"type":"line"}}}`, `{"type":"message","replyToken":"sticker-token","source":{"type":"group","groupId":"g","userId":"u"},"timestamp":0,"message":{"type":"sticker","id":"3","packageId":"1","stickerId":"1"}}`} {
			reset()
			m := mockusecase.NewWeatherInteractorMock()
			assert.Equal(t, 200, invoke(newController(m), eventBody(event), true).Code)
			m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
			assert.Empty(t, getRecords())
		}
	})
	t.Run("multiple texts", func(t *testing.T) {
		reset()
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.Anything).Return(weatherReport("reply")).Twice()
		body := eventBody(textEvent("first-token", "u", "大阪") + "," + textEvent("second-token", "u", "東京"))
		assert.Equal(t, 200, invoke(newController(m), body, true).Code)
		r := getRecords()
		require.Len(t, r, 2)
		assert.Equal(t, "first-token", r[0].replyToken)
		assert.Equal(t, "second-token", r[1].replyToken)
	})
	t.Run("mixed text and location inputs are independent", func(t *testing.T) {
		for _, tc := range []struct {
			name          string
			first, second string
			want          []usecase.WeatherInput
		}{
			{"text then location", textEvent("text-token", "u", "大阪"), locationEvent("location-token", "u", "title", "address", 34.7, 135.5), []usecase.WeatherInput{{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50"}, {Lat: "34.7", Lon: "135.5"}}},
			{"location then text", locationEvent("location-token", "u", "title", "address", 34.7, 135.5), textEvent("text-token", "u", "大阪"), []usecase.WeatherInput{{Lat: "34.7", Lon: "135.5"}, {Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50"}}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				reset()
				m := mockusecase.NewWeatherInteractorMock()
				var got []usecase.WeatherInput
				m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) {
					got = append(got, *args.Get(0).(*usecase.WeatherInput))
				}).Return(weatherReport("reply")).Twice()
				body := eventBody(tc.first + "," + tc.second)
				assert.Equal(t, 200, invoke(newController(m), body, true).Code)
				assert.Equal(t, tc.want, got)
				m.AssertExpectations(t)
			})
		}
	})
	t.Run("invalid reply tokens do not stop later valid events", func(t *testing.T) {
		invalidToken := strings.Repeat("0", 32)
		for _, invalidEvent := range []string{textEvent(invalidToken, "u", "ignored"), locationEvent(invalidToken, "u", "title", "address", 1, 2)} {
			reset()
			m := mockusecase.NewWeatherInteractorMock()
			var got []usecase.WeatherInput
			m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) {
				got = append(got, *args.Get(0).(*usecase.WeatherInput))
			}).Return(weatherReport("reply")).Once()
			response := invoke(newController(m), eventBody(invalidEvent+","+textEvent("valid-token", "u", "大阪")), true)
			assert.Equal(t, 200, response.Code)
			assert.Equal(t, []usecase.WeatherInput{{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50"}}, got)
			r := getRecords()
			require.Len(t, r, 1)
			assert.Equal(t, "valid-token", r[0].replyToken)
			m.AssertExpectations(t)
		}
	})
	t.Run("reply API errors are logged", func(t *testing.T) {
		for _, event := range []string{textEvent("TOKENMARK", "USERMARK", "TEXTMARK"), locationEvent("TOKENMARK", "USERMARK", "TITLEMARK", "ADDRESSMARK", 12.345, 67.89)} {
			reset()
			mu.Lock()
			status = http.StatusInternalServerError
			mu.Unlock()
			m := mockusecase.NewWeatherInteractorMock()
			m.On("GetWeatherReport", mock.Anything).Return(weatherReport("REPLYTEXTMARK")).Maybe()
			var logs bytes.Buffer
			old := log.Writer()
			log.SetOutput(&logs)
			defer log.SetOutput(old)
			assert.Equal(t, 200, invoke(newController(m), eventBody(event), true).Code)
			assert.Contains(t, logs.String(), "LINE reply failed: status 500: Invalid reply token")
			for _, marker := range []string{"REPLYTEXTMARK", weatherLineUsageGuidance, "地名", "TOKENMARK", "USERMARK", "TEXTMARK", "TITLEMARK", "ADDRESSMARK", "12.345", "67.89"} {
				assert.NotContains(t, logs.String(), marker)
			}
		}
	})
}

func TestWeatherLineController_ReturnsBeforeWeatherFinishes(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	started := make(chan struct{})
	continueWeather := make(chan struct{})
	replies := make(chan replyRecord, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ReplyToken string `json:"replyToken"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		replies <- replyRecord{replyToken: payload.ReplyToken}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	m := mockusecase.NewWeatherInteractorMock()
	m.On("GetWeatherReport", mock.Anything).Run(func(mock.Arguments) {
		close(started)
		<-continueWeather
	}).Return(weatherReport("forecast")).Once()
	c := NewWeatherLineController(m, secret, token)
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	w := httptest.NewRecorder()
	c.GetWeatherLine(w, signedRequest(secret, eventBody(textEvent("reply-token", "user", "大阪")), true))
	assert.Equal(t, http.StatusOK, w.Code)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("weather lookup did not start")
	}
	close(continueWeather)
	select {
	case got := <-replies:
		assert.Equal(t, "reply-token", got.replyToken)
	case <-time.After(3 * time.Second):
		t.Fatal("reply was not sent")
	}
	// 返信後のログが次の試験に混ざらないよう、処理の終わりまで待つ
	require.NoError(t, c.Wait(context.Background()))
	m.AssertExpectations(t)
}

func TestWeatherLineController_RecoversPerEvent(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	replies := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ReplyToken string `json:"replyToken"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		replies <- payload.ReplyToken
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	m := mockusecase.NewWeatherInteractorMock()
	var calls int
	m.On("GetWeatherReport", mock.Anything).Run(func(mock.Arguments) {
		calls++
		if calls == 1 {
			panic("PRIVATE_PANIC_VALUE")
		}
	}).Return(weatherReport("forecast")).Twice()
	c := NewWeatherLineController(m, secret, token)
	c.run = func(f func()) { f() }
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	var logs bytes.Buffer
	old := log.Writer()
	oldFlags := log.Flags()
	log.SetFlags(0)
	log.SetOutput(&logs)
	defer func() { log.SetOutput(old); log.SetFlags(oldFlags) }()
	w := httptest.NewRecorder()
	body := eventBody(textEvent("first", "user", "大阪") + "," + textEvent("second", "user", "東京"))
	c.GetWeatherLine(w, signedRequest(secret, body, true))
	assert.Equal(t, http.StatusOK, w.Code)
	select {
	case got := <-replies:
		assert.Equal(t, "second", got)
	case <-time.After(3 * time.Second):
		t.Fatal("second event was not replied to")
	}
	assert.Equal(t, "LINE event processing panicked\nLINE reply: kind=now ok=true redelivery=false\n", logs.String())
	assert.NotContains(t, logs.String(), "PRIVATE_PANIC_VALUE")
	m.AssertExpectations(t)
}

func TestWeatherLineController_InvalidRequestDoesNotRun(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	for _, tc := range []struct {
		body  []byte
		valid bool
	}{
		{eventBody(textEvent("reply", "user", "大阪")), false},
		{[]byte("not json"), true},
	} {
		m := mockusecase.NewWeatherInteractorMock()
		c := NewWeatherLineController(m, secret, token)
		called := false
		c.run = func(func()) { called = true }
		w := httptest.NewRecorder()
		c.GetWeatherLine(w, signedRequest(secret, tc.body, tc.valid))
		assert.False(t, called)
	}
}

func TestWeatherLineController_RejectsMissingCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, secret, token string
	}{
		{"empty secret", "", "channel-token"},
		{"empty token", "channel-secret", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var replies int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				replies++
				_, _ = io.WriteString(w, `{}`)
			}))
			defer server.Close()
			m := mockusecase.NewWeatherInteractorMock()
			c := NewWeatherLineController(m, tc.secret, tc.token)
			c.run = func(f func()) { f() }
			c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
			w := httptest.NewRecorder()
			var logs bytes.Buffer
			oldLog := log.Writer()
			log.SetOutput(&logs)
			defer log.SetOutput(oldLog)
			c.GetWeatherLine(w, signedRequest(tc.secret, eventBody(textEvent("reply", "user", "大阪")), true))
			assert.Equal(t, http.StatusInternalServerError, w.Code)
			assert.Contains(t, logs.String(), "LINE channel secret or token is not set")
			m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
			assert.Zero(t, replies)
		})
	}
}

func TestWeatherLineController_DoesNotLogMalformedBody(t *testing.T) {
	const secret, token, marker = "channel-secret", "channel-token", "PRIVATE_BODY_MARKER"
	m := mockusecase.NewWeatherInteractorMock()
	c := NewWeatherLineController(m, secret, token)
	c.run = func(f func()) { f() }
	body := []byte(`{"broken":"` + marker)
	var logs bytes.Buffer
	oldLog := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(oldLog)
	oldOut := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	response := httptest.NewRecorder()
	c.GetWeatherLine(response, signedRequest(secret, body, true))
	_ = w.Close()
	os.Stdout = oldOut
	output, err := io.ReadAll(r)
	require.NoError(t, err)
	_ = r.Close()
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.NotContains(t, string(output)+logs.String(), marker)
	m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
}

func TestWeatherLineController_DoesNotLogPersonalData(t *testing.T) {
	const secret, token = "secret", "token"
	var mu sync.Mutex
	var recorded []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Messages []struct {
				Text string `json:"text"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		mu.Lock()
		recorded = append(recorded, b.Messages[0].Text)
		mu.Unlock()
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	m := mockusecase.NewWeatherInteractorMock()
	m.On("GetWeatherReport", mock.Anything).Return(weatherReport("safe reply")).Twice()
	c := NewWeatherLineController(m, secret, token)
	c.run = func(f func()) { f() }
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	body := eventBody(textEvent("REPLYTOKENMARK", "USERIDMARK", "大阪TEXTMARK") + "," + locationEvent("LOCATIONTOKENMARK", "USERIDMARK2", "TITLEMARK", "ADDRESSMARK", 12.345, 67.89))
	oldOut, oldLog := os.Stdout, log.Writer()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	var logs bytes.Buffer
	os.Stdout = writer
	log.SetOutput(&logs)
	assert.Equal(t, 200, func() int {
		w := httptest.NewRecorder()
		c.GetWeatherLine(w, signedRequest(secret, body, true))
		return w.Code
	}())
	_ = writer.Close()
	os.Stdout = oldOut
	log.SetOutput(oldLog)
	stdout, err := io.ReadAll(reader)
	require.NoError(t, err)
	_ = reader.Close()
	output := string(stdout) + logs.String()
	for _, marker := range []string{"TEXTMARK", "12.345", "67.89", "ADDRESSMARK", "TITLEMARK", "USERIDMARK", "REPLYTOKENMARK", "LOCATIONTOKENMARK", "appid-value"} {
		assert.NotContains(t, output, marker)
	}
	assert.Contains(t, output, "LINE event: message")
	assert.Contains(t, output, "LINE message: text")
	assert.Contains(t, output, "LINE message: location")
}

func TestWeatherLineController_WaitTracksRealCallbackAndPanic(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	for _, panicInteractor := range []bool{false, true} {
		m := mockusecase.NewWeatherInteractorMock()
		started, release := make(chan struct{}), make(chan struct{})
		m.On("GetWeatherReport", mock.Anything).Run(func(mock.Arguments) {
			close(started)
			<-release
			if panicInteractor {
				panic("private panic value")
			}
		}).Return(weatherReport("forecast")).Once()
		c := NewWeatherLineController(m, secret, token)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{}`) }))
		defer server.Close()
		c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
		w := httptest.NewRecorder()
		c.GetWeatherLine(w, signedRequest(secret, eventBody(textEvent("reply-token", "user", "大阪")), true))
		assert.Equal(t, http.StatusOK, w.Code)
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("interactor did not start")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		assert.ErrorIs(t, c.Wait(ctx), context.Canceled)
		waitDone := make(chan error, 1)
		go func() { waitDone <- c.Wait(context.Background()) }()
		select {
		case err := <-waitDone:
			t.Fatalf("Wait returned before event was released: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
		close(release)
		select {
		case err := <-waitDone:
			assert.NoError(t, err)
		case <-time.After(time.Second):
			t.Fatal("Wait did not return after event finished")
		}
	}
}

func TestWeatherLineController_RejectsOversizedCallback(t *testing.T) {
	const secret = "channel-secret"
	c := NewWeatherLineController(mockusecase.NewWeatherInteractorMock(), secret, "channel-token")
	body := append([]byte(`{"events":[],"padding":"`), bytes.Repeat([]byte("x"), (1<<20)+1)...)
	body = append(body, '"', '}')
	w := httptest.NewRecorder()
	c.GetWeatherLine(w, signedRequest(secret, body, true))
	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
}

func TestWeatherLineController_ReplyTimeoutWaitReturns(t *testing.T) {
	const secret, token = "channel-secret", "channel-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	m := mockusecase.NewWeatherInteractorMock()
	m.On("GetWeatherReport", mock.Anything).Return(weatherReport("private response")).Once()
	c := NewWeatherLineController(m, secret, token)
	c.replyTimeout = 10 * time.Millisecond
	c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(old)
	response := httptest.NewRecorder()
	c.GetWeatherLine(response, signedRequest(secret, eventBody(textEvent("reply-token", "user-id", "大阪")), true))
	assert.Equal(t, http.StatusOK, response.Code)
	assert.NoError(t, c.Wait(context.Background()))
	assert.Contains(t, logs.String(), "LINE reply: kind=now ok=false redelivery=false")
	for _, private := range []string{"reply-token", "user-id", "private response"} {
		assert.NotContains(t, logs.String(), private)
	}
	m.AssertExpectations(t)
}
