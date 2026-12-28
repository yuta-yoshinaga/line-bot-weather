package controller

import "net/http"

// WeatherControllerIF handles HTTP weather requests.
type WeatherControllerIF interface {
	// GetWeather writes the current weather in Tokyo as plain text.
	GetWeather(w http.ResponseWriter, r *http.Request)
}
