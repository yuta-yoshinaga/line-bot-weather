package frameworksanddrivers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenWeatherMapRepository_GetCurrentWeather(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		queryValues := make(chan map[string]string, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query()
			queryValues <- map[string]string{
				"q":     query.Get("q"),
				"appid": query.Get("appid"),
				"lang":  query.Get("lang"),
				"units": query.Get("units"),
			}
			_, _ = fmt.Fprint(w, `{"cod":200,"name":"Tokyo","main":{"temp":18.5},"weather":[{"description":"clear sky"}]}`)
		}))
		defer server.Close()

		repository := NewOpenWeatherMapRepository(server.URL)
		weather := repository.GetCurrentWeather("q=tokyo%2CJP&appid=test-key&lang=ja&units=metric")

		require.NotNil(t, weather)
		assert.Equal(t, map[string]string{
			"q": "tokyo,JP", "appid": "test-key", "lang": "ja", "units": "metric",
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

		weather := NewOpenWeatherMapRepository(server.URL).GetCurrentWeather("")
		require.NotNil(t, weather)
		assert.Equal(t, 401, weather.Cod)
	})

	t.Run("empty URL", func(t *testing.T) {
		weather := NewOpenWeatherMapRepository("").GetCurrentWeather("")
		assert.Nil(t, weather)
	})

	t.Run("non JSON response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "not JSON")
		}))
		defer server.Close()

		weather := NewOpenWeatherMapRepository(server.URL).GetCurrentWeather("")
		assert.Nil(t, weather)
	})
}
