package controller

import (
	"fmt"
	"net/http"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// WeatherContller 天気情報取得コントローラ
type WeatherContller struct {
	interactor usecase.WeatherInteractorIF
	Appid      string
}

// NewWeatherContller コンストラクタ
func NewWeatherContller(interactor usecase.WeatherInteractorIF, Appid string) *WeatherContller {
	weatherContller := new(WeatherContller)
	weatherContller.interactor = interactor
	weatherContller.Appid = Appid
	return weatherContller
}

// GetWeather 天気情報取得メソッド
func (weatherContller WeatherContller) GetWeather(w http.ResponseWriter, r *http.Request) {
	input := new(usecase.WeatherInput)
	input.Appid = weatherContller.Appid
	input.City = "tokyo,JP"
	_, _ = fmt.Fprintf(w, "%s", weatherContller.interactor.GetCurrentWeather(input))
}
