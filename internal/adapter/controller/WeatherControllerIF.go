package controller

import "net/http"

// WeatherControllerIF 天気情報取得コントローラインタフェース
type WeatherControllerIF interface {
	GetWeather(w http.ResponseWriter, r *http.Request)
}
