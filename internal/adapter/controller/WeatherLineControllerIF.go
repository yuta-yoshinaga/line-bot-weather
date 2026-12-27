package controller

import (
	"context"
	"net/http"
)

// WeatherLineControllerIF handles LINE callbacks and waits for asynchronous event work.
type WeatherLineControllerIF interface {
	// GetWeatherLine validates and accepts a LINE callback request.
	GetWeatherLine(w http.ResponseWriter, r *http.Request)
	// Wait blocks until the accepted events are processed. It returns the error of ctx if ctx ends first.
	Wait(ctx context.Context) error
}
