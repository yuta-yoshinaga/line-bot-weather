package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func TestCalendarDaysReply(t *testing.T) {
	const secret, token = "secret", "token"
	var replies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Text string `json:"text"`
			} `json:"messages"`
		}
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &body)
		if len(body.Messages) > 0 {
			replies = append(replies, body.Messages[0].Text)
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	now := func() time.Time { return time.Date(2026, 12, 28, 10, 0, 0, 0, time.FixedZone("JST", 9*60*60)) }
	run := func(text string, group bool, m *mockusecase.WeatherInteractorMock) {
		t.Helper()
		c := NewWeatherLineController(m, secret, token)
		c.now = now
		c.run = func(f func()) { f() }
		c.clientOptions = []messaging_api.MessagingApiAPIOption{messaging_api.WithEndpoint(server.URL)}
		var event string
		if group {
			event = sourcedTextEvent("reply", "group", "group-id", text)
		} else {
			event = textEvent("reply", "user", text)
		}
		w := httptest.NewRecorder()
		c.GetWeatherLine(w, signedRequest(secret, eventBody(event), true))
		require.Equal(t, http.StatusOK, w.Code)
	}
	t.Run("weekday resolves to forecast day", func(t *testing.T) {
		replies = nil
		m := mockusecase.NewWeatherInteractorMock()
		m.On("GetWeatherReport", mock.AnythingOfType("*usecase.WeatherInput")).Run(func(args mock.Arguments) { assert.Equal(t, 2, args.Get(0).(*usecase.WeatherInput).Day) }).Return(weatherReport("forecast")).Once()
		run("水曜の大阪", false, m)
		assert.Equal(t, []string{"forecast"}, replies)
		m.AssertExpectations(t)
	})
	t.Run("out of range date replies with guidance", func(t *testing.T) {
		replies = nil
		m := mockusecase.NewWeatherInteractorMock()
		run("1/2の大阪", false, m)
		assert.Equal(t, []string{weatherLineUnsupportedDate}, replies)
		m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
	})
	t.Run("group weekday without weather intent is ignored", func(t *testing.T) {
		replies = nil
		m := mockusecase.NewWeatherInteractorMock()
		run("土曜の大阪", true, m)
		assert.Empty(t, replies)
		m.AssertNotCalled(t, "GetWeatherReport", mock.Anything)
	})
}
