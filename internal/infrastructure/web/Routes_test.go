package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller"
)

type weatherControllerSpy struct {
	calls int
}

func (spy *weatherControllerSpy) GetWeather(w http.ResponseWriter, _ *http.Request) {
	spy.calls++
	w.WriteHeader(http.StatusNoContent)
}

type weatherLineControllerSpy struct {
	calls int
}

func (spy *weatherLineControllerSpy) GetWeatherLine(w http.ResponseWriter, _ *http.Request) {
	spy.calls++
	w.WriteHeader(http.StatusNoContent)
}

func (spy *weatherLineControllerSpy) Wait(context.Context) error { return nil }

var _ controller.WeatherControllerIF = (*weatherControllerSpy)(nil)
var _ controller.WeatherLineControllerIF = (*weatherLineControllerSpy)(nil)

func TestNewRouter(t *testing.T) {
	weather := &weatherControllerSpy{}
	line := &weatherLineControllerSpy{}
	router := NewRouter(weather, line)

	tests := []struct {
		name         string
		method       string
		path         string
		status       int
		body         string
		weatherCalls int
		lineCalls    int
	}{
		{name: "GET root", method: http.MethodGet, path: "/", status: http.StatusNoContent, weatherCalls: 1},
		{name: "POST callback", method: http.MethodPost, path: "/callback", status: http.StatusNoContent, weatherCalls: 1, lineCalls: 1},
		{name: "GET healthz", method: http.MethodGet, path: "/healthz", status: http.StatusOK, body: "ok", weatherCalls: 1, lineCalls: 1},
		{name: "GET unknown", method: http.MethodGet, path: "/no-such-page", status: http.StatusNotFound, weatherCalls: 1, lineCalls: 1},
		{name: "GET favicon", method: http.MethodGet, path: "/favicon.ico", status: http.StatusNotFound, weatherCalls: 1, lineCalls: 1},
		{name: "GET robots", method: http.MethodGet, path: "/robots.txt", status: http.StatusNotFound, weatherCalls: 1, lineCalls: 1},
		{name: "POST unknown", method: http.MethodPost, path: "/no-such-page", status: http.StatusNotFound, weatherCalls: 1, lineCalls: 1},
		{name: "GET callback wrong method", method: http.MethodGet, path: "/callback", status: http.StatusMethodNotAllowed, weatherCalls: 1, lineCalls: 1},
		{name: "POST root wrong method", method: http.MethodPost, path: "/", status: http.StatusMethodNotAllowed, weatherCalls: 1, lineCalls: 1},
		{name: "HEAD healthz", method: http.MethodHead, path: "/healthz", status: http.StatusOK, weatherCalls: 1, lineCalls: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, nil)
			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.status {
				t.Errorf("status = %d, want %d", recorder.Code, tt.status)
			}
			if tt.body != "" && recorder.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", recorder.Body.String(), tt.body)
			}
			if weather.calls != tt.weatherCalls {
				t.Errorf("weather calls = %d, want %d", weather.calls, tt.weatherCalls)
			}
			if line.calls != tt.lineCalls {
				t.Errorf("line calls = %d, want %d", line.calls, tt.lineCalls)
			}
		})
	}
}
