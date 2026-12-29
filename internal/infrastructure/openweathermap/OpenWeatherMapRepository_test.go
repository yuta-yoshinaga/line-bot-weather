package openweathermap

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
)

func TestOpenWeatherMapRepository_GetCurrentWeather(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		queryValues := make(chan map[string]string, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query()
			queryValues <- map[string]string{
				"lat":   query.Get("lat"),
				"lon":   query.Get("lon"),
				"appid": query.Get("appid"),
				"lang":  query.Get("lang"),
				"units": query.Get("units"),
			}
			_, _ = fmt.Fprint(w, `{"cod":200,"name":"Tokyo","main":{"temp":18.5},"weather":[{"description":"clear sky"}]}`)
		}))
		defer server.Close()

		repository := NewOpenWeatherMapRepository(server.URL, "test-key")
		weather := repository.GetCurrentWeather("35.68", "139.69")

		require.NotNil(t, weather)
		assert.Equal(t, map[string]string{
			"lat": "35.68", "lon": "139.69", "appid": "test-key", "lang": "ja", "units": "metric",
		}, <-queryValues)
		assert.Equal(t, 200, weather.Cod)
		assert.Equal(t, "Tokyo", weather.Name)
		assert.Equal(t, 18.5, weather.Main.Temp)
		require.Len(t, weather.Weather, 1)
		assert.Equal(t, "clear sky", weather.Weather[0].Description)
	})

	t.Run("unauthorized", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprint(w, `{"cod":401,"message":"Invalid API key"}`)
		}))
		defer server.Close()

		weather := NewOpenWeatherMapRepository(server.URL, "test-key").GetCurrentWeather("", "")
		assert.Nil(t, weather)
	})

	t.Run("server error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = fmt.Fprint(w, `{"cod":500,"message":"server error"}`)
		}))
		defer server.Close()
		assert.Nil(t, NewOpenWeatherMapRepository(server.URL, "test-key").GetCurrentWeather("", ""))
	})

	t.Run("empty URL", func(t *testing.T) {
		weather := NewOpenWeatherMapRepository("", "").GetCurrentWeather("", "")
		assert.Nil(t, weather)
	})

	t.Run("non JSON response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "not JSON")
		}))
		defer server.Close()

		weather := NewOpenWeatherMapRepository(server.URL, "test-key").GetCurrentWeather("", "")
		assert.Nil(t, weather)
	})
}

// captureStdout returns everything f prints to standard output.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	original := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	f()

	require.NoError(t, writer.Close())
	output, err := io.ReadAll(reader)
	require.NoError(t, err)
	return string(output)
}

func TestOpenWeatherMapRepository_GetCurrentWeather_DoesNotLogAPIKey(t *testing.T) {
	closedServer := httptest.NewServer(http.NotFoundHandler())
	closedServer.Close()

	tests := []struct {
		name      string
		url       string
		wantCause string
	}{
		{name: "connection refused", url: closedServer.URL, wantCause: "connect"},
		{name: "missing scheme", url: "", wantCause: "unsupported protocol scheme"},
		{name: "unparsable URL", url: "http://example.com:port", wantCause: "invalid port"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureStdout(t, func() {
				weather := NewOpenWeatherMapRepository(tt.url, "secret-key").GetCurrentWeather("", "")
				assert.Nil(t, weather)
			})

			assert.NotContains(t, output, "secret-key")
			assert.NotContains(t, output, "appid")
			assert.Contains(t, output, "HTTP GET error:")
			assert.Contains(t, output, tt.wantCause)
		})
	}
}

func TestOpenWeatherMapRepository_DoesNotLogLocationResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"cod":200,"name":"NAME-MARKER","coord":{"lat":12.34,"lon":56.78}}`)
	}))
	defer server.Close()
	output := captureStdout(t, func() {
		weather := NewOpenWeatherMapRepository(server.URL, "").GetCurrentWeather("12.34", "56.78")
		require.NotNil(t, weather)
	})
	assert.NotContains(t, output, "NAME-MARKER")
	assert.NotContains(t, output, "12.34")
	assert.NotContains(t, output, "56.78")
	assert.Contains(t, output, "OpenWeatherMap status: 200")
}

func TestOpenWeatherMapRepository_GetCurrentWeather_Timeout(t *testing.T) {
	releaseHandler := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case <-releaseHandler:
		case <-time.After(3 * time.Second):
		}
		_, _ = fmt.Fprint(w, `{"cod":200}`)
	}))
	repository := NewOpenWeatherMapRepository(server.URL, "secret-key")
	repository.client.Timeout = 50 * time.Millisecond

	started := time.Now()
	output := captureStdout(t, func() {
		assert.Nil(t, repository.GetCurrentWeather("", ""))
	})
	assert.Less(t, time.Since(started), 2*time.Second)
	assert.NotContains(t, output, "secret-key")
	assert.NotContains(t, output, "appid")
	assert.Contains(t, output, "HTTP GET error:")

	close(releaseHandler)
	server.Close()
}

func TestOpenWeatherMapRepository_ConnectionClosedWhileReading(t *testing.T) {
	// The JSON is complete, but fewer bytes arrive than Content-Length promises.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = fmt.Fprint(w, `{"name":"Tokyo","list":[]}`)
	}))
	defer server.Close()
	repository := NewOpenWeatherMapRepository(server.URL+"/weather", "test-key")

	for name, call := range map[string]func(t *testing.T){
		"current weather": func(t *testing.T) { assert.Nil(t, repository.GetCurrentWeather("35.68", "139.69")) },
		"forecast":        func(t *testing.T) { assert.Nil(t, repository.GetForecast("35.68", "139.69", 8)) },
	} {
		t.Run(name, func(t *testing.T) {
			output := captureStdout(t, func() { call(t) })
			assert.Contains(t, output, "HTTP read error: unexpected EOF")
			assert.NotContains(t, output, "JSON Unmarshal error")
			assert.NotContains(t, output, "test-key")
		})
	}
}

func TestNewOpenWeatherMapRepository_ClientTimeout(t *testing.T) {
	repository := NewOpenWeatherMapRepository("", "")
	require.NotNil(t, repository.client)
	assert.Equal(t, 5*time.Second, repository.client.Timeout)
}

func TestOpenWeatherMapRepository_GetForecast(t *testing.T) {
	forecastJSON, err := os.ReadFile("testdata/forecast.json")
	require.NoError(t, err)

	t.Run("success uses forecast path and query", func(t *testing.T) {
		gotPath := ""
		gotQuery := ""
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotQuery = r.URL.RawQuery
			_, _ = w.Write(forecastJSON)
		}))
		defer server.Close()

		forecast := NewOpenWeatherMapRepository(server.URL+"/data/2.5/weather", "secret-key").GetForecast("35.6", "139.7", 8)
		require.NotNil(t, forecast)
		assert.Equal(t, "/data/2.5/forecast", gotPath)
		assert.Equal(t, "appid=secret-key&cnt=8&lang=ja&lat=35.6&lon=139.7&units=metric", gotQuery)
		assert.Equal(t, []domain.ForecastEntry{
			{Dt: 1661871600, Main: domain.ForecastMain{Temp: 296.76}, Pop: 0.32, Weather: []domain.Weather{{ID: 500, Main: "Rain", Description: "light rain", Icon: "10d"}}},
			{Dt: 1661882400, Main: domain.ForecastMain{Temp: 295.45}, Pop: 0.33, Weather: []domain.Weather{{ID: 500, Main: "Rain", Description: "light rain", Icon: "10n"}}},
			{Dt: 1661893200, Main: domain.ForecastMain{Temp: 292.46}, Pop: 0.7, Weather: []domain.Weather{{ID: 500, Main: "Rain", Description: "light rain", Icon: "10n"}}},
			{Dt: 1662292800, Main: domain.ForecastMain{Temp: 294.93}, Pop: 0, Weather: []domain.Weather{{ID: 804, Main: "Clouds", Description: "overcast clouds", Icon: "04d"}}},
		}, forecast.List)
	})

	t.Run("wrong path does not make a request", func(t *testing.T) {
		called := false
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
		defer server.Close()
		output := captureStdout(t, func() {
			assert.Nil(t, NewOpenWeatherMapRepository(server.URL+"/data/2.5/other", "secret-key").GetForecast("", "", 8))
		})
		assert.Equal(t, "Forecast skipped: WEATHER_URL does not end in /weather\n", output)
		assert.False(t, called)
	})

	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{name: "server error", handler: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write(forecastJSON)
		}},
		{name: "invalid json", handler: func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, "{") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()
			assert.Nil(t, NewOpenWeatherMapRepository(server.URL+"/data/2.5/weather", "secret-key").GetForecast("", "", 8))
		})
	}

	t.Run("connection failure does not log key", func(t *testing.T) {
		closedServer := httptest.NewServer(http.NotFoundHandler())
		closedServer.Close()
		output := captureStdout(t, func() {
			assert.Nil(t, NewOpenWeatherMapRepository(closedServer.URL+"/data/2.5/weather", "secret-key").GetForecast("", "", 8))
		})
		assert.NotContains(t, output, "secret-key")
		assert.NotContains(t, output, "appid")
	})

	t.Run("timeout does not log key", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { time.Sleep(200 * time.Millisecond) }))
		defer server.Close()
		repository := NewOpenWeatherMapRepository(server.URL+"/data/2.5/weather", "secret-key")
		repository.client.Timeout = 20 * time.Millisecond
		output := captureStdout(t, func() { assert.Nil(t, repository.GetForecast("", "", 8)) })
		assert.NotContains(t, output, "secret-key")
		assert.NotContains(t, output, "appid")
	})
}

func TestOpenWeatherMapRepository_GetForecastCity(t *testing.T) {
	for _, tc := range []struct {
		body   string
		name   string
		offset *int
	}{
		{`{"city":{"name":"Kuala Lumpur","timezone":28800},"list":[]}`, "Kuala Lumpur", func() *int { v := 28800; return &v }()},
		{`{"list":[]}`, "", nil},
	} {
		repository := NewOpenWeatherMapRepository("https://weather.invalid/weather", "test-key")
		repository.client = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
		})}
		got := repository.GetForecast("", "", 8)
		require.NotNil(t, got)
		assert.Equal(t, tc.name, got.City.Name)
		assert.Equal(t, tc.offset, got.City.Timezone)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }
