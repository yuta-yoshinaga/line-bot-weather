package usecase

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"

	"github.com/stretchr/testify/mock"
)

// WeatherInteractorMock WeatherInteractorクラスのモック
type WeatherInteractorMock struct {
	mock.Mock
}

// NewWeatherInteractorMock コンストラクタ
func NewWeatherInteractorMock() *WeatherInteractorMock {
	weatherInteractorMock := new(WeatherInteractorMock)
	return weatherInteractorMock
}

// GetCurrentWeather 天気情報取得メソッド
func (mock *WeatherInteractorMock) GetCurrentWeather(input *usecase.WeatherInput) string {
	return mock.Called(input).Get(0).(string)
}
