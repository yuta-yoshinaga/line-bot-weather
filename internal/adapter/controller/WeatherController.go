package controller

import (
	"fmt"
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// WeatherController 天気情報取得コントローラ
type WeatherController struct {
	interactor usecase.WeatherInteractorIF
}

// NewWeatherController コンストラクタ
func NewWeatherController(interactor usecase.WeatherInteractorIF) *WeatherController {
	weatherController := new(WeatherController)
	weatherController.interactor = interactor
	return weatherController
}

// GetWeather 天気情報取得メソッド
func (weatherController WeatherController) GetWeather(w http.ResponseWriter, r *http.Request) {
	input := new(usecase.WeatherInput)
	tokyo, _ := findPlace("東京")
	input.Lat = tokyo.lat
	input.Lon = tokyo.lon
	input.Name = tokyo.name
	_, _ = fmt.Fprintf(w, "%s", weatherController.interactor.GetWeather(input))
}
