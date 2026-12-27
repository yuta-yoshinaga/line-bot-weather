package controller

import (
	"bytes"
	"encoding/json"
	"log"
	"net/url"
	"strconv"
	"testing"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"
	"github.com/stretchr/testify/mock"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocationPostbackRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name     string
		day      int
		umbrella bool
	}{{"tomorrow", 1, false}, {"day after", 2, false}, {"umbrella", 0, true}} {
		t.Run(tc.name, func(t *testing.T) {
			data := makeLocationPostback("34.69", "135.50", tc.day, tc.umbrella)
			got, ok := parseLocationPostback(data)
			require.True(t, ok)
			assert.Equal(t, "34.69", got.Lat)
			assert.Equal(t, "135.50", got.Lon)
			assert.Equal(t, tc.day, got.Day)
			assert.Equal(t, tc.umbrella, got.Umbrella)
			assert.True(t, got.LocalDate)
		})
	}
}

func TestParseLocationPostbackRejectsInvalidData(t *testing.T) {
	for _, data := range []string{"", "v=2&lat=1&lon=2&day=1&umbrella=0", "v=1&lat=91&lon=2&day=1&umbrella=0", "v=1&lat=NaN&lon=2&day=1&umbrella=0", "v=1&lat=Inf&lon=2&day=1&umbrella=0", "v=1&lat=x&lon=2&day=1&umbrella=0", "v=1&lat=1&lon=181&day=1&umbrella=0", "v=1&lat=1&day=1&umbrella=0", "v=1&lat=1&lon=2&day=5&umbrella=0", "v=1&lat=1&lon=2&day=1&umbrella=2"} {
		t.Run(data, func(t *testing.T) { _, ok := parseLocationPostback(data); assert.False(t, ok) })
	}
}

func TestLocationQuickReplyJSON(t *testing.T) {
	quickReply := locationQuickReply("34.694", "135.504")
	data, err := json.Marshal(&messaging_api.TextMessage{Text: "weather", QuickReply: quickReply})
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(data, &got))
	items := got["quickReply"].(map[string]any)["items"].([]any)
	require.Len(t, items, 3)
	for i, want := range []struct {
		label, display string
		day            int
		umbrella       string
	}{{"明日", "明日の天気", 1, "0"}, {"明後日", "明後日の天気", 2, "0"}, {"傘いる？", "傘いる？", 0, "1"}} {
		item := items[i].(map[string]any)
		assert.Equal(t, "action", item["type"])
		action := item["action"].(map[string]any)
		assert.Equal(t, want.label, action["label"])
		assert.Equal(t, want.display, action["displayText"])
		assert.NotContains(t, action, "text")
		values, parseErr := url.ParseQuery(action["data"].(string))
		require.NoError(t, parseErr)
		assert.Equal(t, "1", values.Get("v"))
		assert.Equal(t, "34.69", values.Get("lat"))
		assert.Equal(t, "135.50", values.Get("lon"))
		assert.Equal(t, strconv.Itoa(want.day), values.Get("day"))
		assert.Equal(t, want.umbrella, values.Get("umbrella"))
	}
}

func TestProcessEventRejectsMissingOrInvalidPostback(t *testing.T) {
	const secretToken = "00000000000000000000000000000000"
	for _, event := range []*webhook.PostbackEvent{
		{ReplyToken: "reply-secret", Postback: nil},
		{ReplyToken: "reply-secret", Postback: &webhook.PostbackContent{Data: "private-data"}},
	} {
		interactor := mockusecase.NewWeatherInteractorMock()
		controller := NewWeatherLineController(interactor, "", "")
		var output bytes.Buffer
		previous := log.Writer()
		log.SetOutput(&output)
		controller.processEvent(nil, *event)
		log.SetOutput(previous)
		assert.Contains(t, output.String(), "LINE postback: unsupported data")
		assert.NotContains(t, output.String(), "private-data")
		assert.NotContains(t, output.String(), "reply-secret")
		interactor.AssertNotCalled(t, "GetWeather", mock.Anything)
	}
	interactor := mockusecase.NewWeatherInteractorMock()
	controller := NewWeatherLineController(interactor, "", "")
	controller.processEvent(nil, webhook.PostbackEvent{ReplyToken: secretToken})
	interactor.AssertNotCalled(t, "GetWeather", mock.Anything)
}
