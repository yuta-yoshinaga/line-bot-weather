package web

import (
	"net/http"
	"net/http/httptest"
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
