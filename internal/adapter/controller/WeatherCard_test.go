package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

func TestWeatherCardJSONHasCompleteFlexComponents(t *testing.T) {
	kinds := []presenter.WeatherKind{presenter.Unknown, presenter.Thunder, presenter.Rain, presenter.Snow, presenter.Fog, presenter.Sunny, presenter.ClearNight, presenter.PartlyCloudy, presenter.Cloudy}
	umbrellas := []presenter.UmbrellaAdvice{presenter.UmbrellaNeeded, presenter.UmbrellaFolding, presenter.UmbrellaNotNeeded, presenter.UmbrellaUnknown}
	for _, kind := range kinds {
		for _, umbrella := range umbrellas {
			card := &presenter.WeatherCard{Title: "今日の天気", Place: "大阪府", Answer: "傘の案内", Umbrella: umbrella, Kind: kind, Condition: "晴れ", Temp: "18°", Details: []presenter.CardItem{{Label: "最高", Value: "20°"}}, ForecastTitle: "週間予報", Forecast: []presenter.CardItem{{Label: "明日", Value: "晴れ"}}}
			message := weatherFlexMessage(&presenter.WeatherReport{Text: "天気の返信", Card: card})
			require.NotNil(t, message)
			require.Equal(t, "天気の返信", message.AltText)
			encoded, err := json.Marshal(message)
			require.NoError(t, err)
			var raw map[string]any
			require.NoError(t, json.Unmarshal(encoded, &raw))
			validateFlexJSON(t, raw)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func TestReplyWeatherRetriesOnlyBadRequest(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			var secondBody map[string]any
			transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
				call := calls.Add(1)
				if call == 2 {
					body, _ := io.ReadAll(request.Body)
					_ = json.Unmarshal(body, &secondBody)
				}
				code := status
				if status == http.StatusBadRequest && call == 2 {
					code = http.StatusOK
				}
				payload := `{"message":"bad card"}`
				return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(bytes.NewBufferString(payload)), Request: request}, nil
			})
			bot, err := messaging_api.NewMessagingApiAPI("token", messaging_api.WithHTTPClient(&http.Client{Transport: transport}))
			require.NoError(t, err)
			quickReply := &messaging_api.QuickReply{Items: []messaging_api.QuickReplyItem{{Type: "action", Action: &messaging_api.MessageAction{Label: "again", Text: "again"}}}}
			report := &presenter.WeatherReport{Text: "plain fallback", Card: &presenter.WeatherCard{Title: "Today", Place: "Osaka"}}
			ok := replyReports(bot, "reply-token", []*presenter.WeatherReport{report}, quickReply)
			if status == http.StatusBadRequest {
				require.True(t, ok)
				require.EqualValues(t, 2, calls.Load())
				require.NotNil(t, secondBody)
				message := secondBody["messages"].([]any)[0].(map[string]any)
				assert.Equal(t, "text", message["type"])
				assert.Equal(t, "plain fallback", message["text"])
				assert.NotNil(t, message["quickReply"])
			} else {
				require.False(t, ok)
				require.EqualValues(t, 1, calls.Load())
			}
		})
	}
}

func TestReplyWeatherDoesNotRetryTransportFailure(t *testing.T) {
	var calls atomic.Int32
	bot, err := messaging_api.NewMessagingApiAPI("token", messaging_api.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { calls.Add(1); return nil, errors.New("timeout") })}))
	require.NoError(t, err)
	ok := replyReports(bot, "reply-token", []*presenter.WeatherReport{{Text: "plain", Card: &presenter.WeatherCard{Title: "Today"}}}, nil)
	require.False(t, ok)
	require.EqualValues(t, 1, calls.Load())
}

func TestWeatherCardOmitsEmptyComponentsAndCapsAltText(t *testing.T) {
	report := &presenter.WeatherReport{Text: strings.Repeat("あ", 1600), Card: &presenter.WeatherCard{Title: "今日", Place: "東京", Kind: presenter.Unknown}}
	message := weatherFlexMessage(report)
	require.Equal(t, 1500, utf8.RuneCountInString(message.AltText))
	encoded, err := json.Marshal(message)
	require.NoError(t, err)
	var raw map[string]any
	require.NoError(t, json.Unmarshal(encoded, &raw))
	validateFlexJSON(t, raw)
	contents := raw["contents"].(map[string]any)
	body := contents["body"].(map[string]any)
	require.Len(t, body["contents"], 1)
}

func validateFlexJSON(t *testing.T, value any) {
	t.Helper()
	switch node := value.(type) {
	case map[string]any:
		require.NotEmpty(t, node["type"])
		if typ, ok := node["type"].(string); ok {
			require.NotEmpty(t, typ)
			if typ == "text" {
				require.NotEmpty(t, node["text"])
				require.NotEmpty(t, node["color"])
			}
			if typ == "box" {
				contents, ok := node["contents"].([]any)
				require.True(t, ok)
				require.NotEmpty(t, contents)
			}
		}
		for key, child := range node {
			if key == "backgroundColor" || key == "color" {
				require.NotEmpty(t, child)
			}
			validateFlexJSON(t, child)
		}
	case []any:
		for _, child := range node {
			validateFlexJSON(t, child)
		}
	}
}

func TestWeeklyWeatherCardFlexJSON(t *testing.T) {
	report := &presenter.WeatherReport{Text: "大阪府（大阪市）の5日間の天気です。", Card: &presenter.WeatherCard{Title: "5日間の天気", Place: "大阪府（大阪市）", Days: []presenter.DayForecast{{Date: "12/28（月）", Kind: presenter.Unknown, High: "9°", Low: "3°", Pop: "40%"}}}}
	message := weatherFlexMessage(report)
	require.NotNil(t, message)
	encoded, err := json.Marshal(message)
	require.NoError(t, err)
	var raw map[string]any
	require.NoError(t, json.Unmarshal(encoded, &raw))
	validateFlexJSON(t, raw)
	contents := raw["contents"].(map[string]any)
	assert.Equal(t, "mega", contents["size"])
	for _, key := range []string{"header", "body"} {
		box := contents[key].(map[string]any)
		assert.NotEmpty(t, box["backgroundColor"])
	}
	body := contents["body"].(map[string]any)
	require.NotEmpty(t, body["contents"])
}
