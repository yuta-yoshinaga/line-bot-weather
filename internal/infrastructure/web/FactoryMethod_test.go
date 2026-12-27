package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFactoryMethodSharesCachedRepository(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	var appids []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		appids = append(appids, r.URL.Query().Get("appid"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/weather" {
			_, _ = w.Write([]byte(`{"weather":[{"id":800}],"name":"Tokyo"}`))
			return
		}
		_, _ = w.Write([]byte(`{"list":[{}]}`))
	}))
	defer server.Close()

	factory := NewFactoryMethod()
	for i := 0; i < 2; i++ {
		controller := factory.GetWeatherController("private-appid", server.URL+"/weather")
		recorder := httptest.NewRecorder()
		controller.GetWeather(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		assert.Equal(t, http.StatusOK, recorder.Code)
	}
	mu.Lock()
	defer mu.Unlock()
	assert.Len(t, paths, 2, "現在と予報の各 API は 1 回ずつ")
	assert.ElementsMatch(t, []string{"/weather", "/forecast"}, paths)
	assert.True(t, len(appids) == 2 && appids[0] == "private-appid" && appids[1] == "private-appid")
}

func TestFactoryMethodSharesRepositoryWithLineControllerAndSeparatesConfig(t *testing.T) {
	factory := NewFactoryMethod()
	weather := factory.repository("appid-a", "https://weather-a.invalid/weather")
	line := factory.GetWeatherLineController("appid-a", "https://weather-a.invalid/weather", "secret", "token")
	require.NotNil(t, line)
	assert.Same(t, weather, factory.repository("appid-a", "https://weather-a.invalid/weather"))
	assert.NotSame(t, weather, factory.repository("appid-b", "https://weather-a.invalid/weather"))
	assert.NotSame(t, weather, factory.repository("appid-a", "https://weather-b.invalid/weather"))
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFactoryMethodLineReplyReusesWeather(t *testing.T) {
	// 外へ出る通信をすべてここで受け、天気 API と LINE の代わりに答える。
	var mu sync.Mutex
	var weatherCalls int
	var replies []string
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		body := `{}`
		switch {
		case r.URL.Host != "weather.invalid":
			sent, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			replies = append(replies, string(sent))
		case r.URL.Path == "/weather":
			weatherCalls++
			body = `{"weather":[{"id":800,"description":"晴れ"}],"name":"Tokyo"}`
		default:
			weatherCalls++
			body = `{"list":[{}]}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})

	const secret, url = "secret", "http://weather.invalid/weather"
	factory := NewFactoryMethod()
	factory.GetWeatherController("appid", url).GetWeather(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	event := `{"events":[{"type":"message","replyToken":"token","source":{"type":"user","userId":"user"},"timestamp":0,"message":{"type":"text","id":"1","text":"東京"}}]}`
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(event))
	request := httptest.NewRequest(http.MethodPost, "/callback", strings.NewReader(event))
	request.Header.Set("X-Line-Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	line := factory.GetWeatherLineController("appid", url, secret, "channel-token")
	line.GetWeatherLine(httptest.NewRecorder(), request)
	require.NoError(t, line.Wait(context.Background()))

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, replies, 1)
	assert.Contains(t, replies[0], "東京都")
	assert.Equal(t, 2, weatherCalls, "LINE の返信は / で取得した天気を使い回す")
}
