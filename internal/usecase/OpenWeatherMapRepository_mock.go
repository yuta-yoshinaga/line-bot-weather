package usecase

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"

	"github.com/stretchr/testify/mock"
)

// OpenWeatherMapRepositoryMock OpenWeatherMapRepositoryクラスのモック
type OpenWeatherMapRepositoryMock struct {
	mock.Mock
}

// NewOpenWeatherMapRepositoryMock コンストラクタ
func NewOpenWeatherMapRepositoryMock() *OpenWeatherMapRepositoryMock {
	openWeatherMapRepositoryMock := new(OpenWeatherMapRepositoryMock)
	return openWeatherMapRepositoryMock
}

// GetCurrentWeather 天気情報取得メソッド
func (mock *OpenWeatherMapRepositoryMock) GetCurrentWeather(query string) *domain.CurrentWeather {
	return mock.Called(query).Get(0).(*domain.CurrentWeather)
}
