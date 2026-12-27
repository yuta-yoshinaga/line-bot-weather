package web

import (
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller"
)

// NewRouter は、使うパスだけを登録したルーターを返す。ほかのパスは 404 になり、天気 API を呼ばない
func NewRouter(weather controller.WeatherControllerIF, line controller.WeatherLineControllerIF) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", weather.GetWeather)
	mux.HandleFunc("POST /callback", line.GetWeatherLine)
	mux.HandleFunc("GET /healthz", Healthz)
	return mux
}
