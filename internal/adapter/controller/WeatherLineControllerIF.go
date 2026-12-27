package controller

import (
	"context"
	"net/http"
)

// WeatherLineControllerIF 天気情報取得コントローラインタフェース
type WeatherLineControllerIF interface {
	GetWeatherLine(w http.ResponseWriter, r *http.Request)
	Wait(ctx context.Context) error
}
