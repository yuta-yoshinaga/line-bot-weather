package controller

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	mockusecase "github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func TestWeatherController_GetWeather(t *testing.T) {
	appid := "appid"
	lat, lon, name := "35.69", "139.69", "東京都"
	input := new(usecase.WeatherInput)
	input.Appid = appid
	input.Lat = lat
	input.Lon = lon
	input.Name = name

	interactorMock := mockusecase.NewWeatherInteractorMock()
	interactorMock.On("GetCurrentWeather", input).Return("東京都の本日の天気は晴れ。現在の気温は15°、最高気温は20°、最低気温は10°です。")

	c := NewWeatherController(interactorMock, appid)
	testserver := httptest.NewServer(http.HandlerFunc(c.GetWeather))
	defer testserver.Close()
	t.Run("success", func(t *testing.T) {
		res, err := http.Get(testserver.URL)
		assert.Equal(t, nil, err)
		defer func() { _ = res.Body.Close() }()
		resStr, err := io.ReadAll(res.Body)
		assert.Equal(t, nil, err)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "東京都の本日の天気は晴れ。現在の気温は15°、最高気温は20°、最低気温は10°です。", string(resStr))
		interactorMock.AssertCalled(t, "GetCurrentWeather", input)
	})
}
