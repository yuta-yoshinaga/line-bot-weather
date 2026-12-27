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
func (mock *OpenWeatherMapRepositoryMock) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	result := mock.Called(lat, lon).Get(0)
	if result == nil {
		return nil
	}
	return result.(*domain.CurrentWeather)
}

// GetForecast 3時間ごとの天気予報取得メソッド
func (mock *OpenWeatherMapRepositoryMock) GetForecast(lat, lon string, count int) *domain.Forecast {
	result := mock.Called(lat, lon, count).Get(0)
	if result == nil {
		return nil
	}
	return result.(*domain.Forecast)
}
