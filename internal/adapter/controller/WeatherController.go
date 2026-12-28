// Package controller handles HTTP and LINE requests and builds weather replies.
package controller

import (
	"fmt"
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// WeatherController answers HTTP requests with the current weather in Tokyo.
type WeatherController struct {
	interactor usecase.WeatherInteractorIF
}

// NewWeatherController creates a weather controller using the supplied interactor.
func NewWeatherController(interactor usecase.WeatherInteractorIF) *WeatherController {
	weatherController := new(WeatherController)
	weatherController.interactor = interactor
	return weatherController
}

// GetWeather writes the current weather in Tokyo as plain text. It ignores the request.
func (weatherController WeatherController) GetWeather(w http.ResponseWriter, r *http.Request) {
	input := new(usecase.WeatherInput)
	tokyo, _ := findPlace("東京")
	input.Lat = tokyo.lat
	input.Lon = tokyo.lon
	input.Name = tokyo.name
	_, _ = fmt.Fprintf(w, "%s", weatherController.interactor.GetWeather(input))
}
