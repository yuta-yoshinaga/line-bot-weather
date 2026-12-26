package controller

import (
	"fmt"
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// WeatherController 天気情報取得コントローラ
type WeatherController struct {
	interactor usecase.WeatherInteractorIF
	Appid      string
}

// NewWeatherController コンストラクタ
func NewWeatherController(interactor usecase.WeatherInteractorIF, Appid string) *WeatherController {
	weatherController := new(WeatherController)
	weatherController.interactor = interactor
	weatherController.Appid = Appid
	return weatherController
}

// GetWeather 天気情報取得メソッド
func (weatherController WeatherController) GetWeather(w http.ResponseWriter, r *http.Request) {
	input := new(usecase.WeatherInput)
	input.Appid = weatherController.Appid
	input.City = "tokyo,JP"
	_, _ = fmt.Fprintf(w, "%s", weatherController.interactor.GetCurrentWeather(input))
}
