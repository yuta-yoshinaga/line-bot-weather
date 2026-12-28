package web

import (
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller"
)

// NewRouter registers the weather, LINE callback, and health endpoints. Other paths return 404
// without calling the weather API.
func NewRouter(weather controller.WeatherControllerIF, line controller.WeatherLineControllerIF) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", weather.GetWeather)
	mux.HandleFunc("POST /callback", line.GetWeatherLine)
	mux.HandleFunc("GET /healthz", Healthz)
	return mux
}
