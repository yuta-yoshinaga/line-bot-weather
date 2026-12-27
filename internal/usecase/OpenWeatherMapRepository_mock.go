package usecase

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"

	"github.com/stretchr/testify/mock"
)

// OpenWeatherMapRepositoryMock is a mock implementation of OpenWeatherMapRepositoryIF.
type OpenWeatherMapRepositoryMock struct {
	mock.Mock
}

// NewOpenWeatherMapRepositoryMock creates a repository mock for use in tests.
func NewOpenWeatherMapRepositoryMock() *OpenWeatherMapRepositoryMock {
	openWeatherMapRepositoryMock := new(OpenWeatherMapRepositoryMock)
	return openWeatherMapRepositoryMock
}

// GetCurrentWeather returns the configured current-weather result, or nil when unset.
func (mock *OpenWeatherMapRepositoryMock) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	result := mock.Called(lat, lon).Get(0)
	if result == nil {
		return nil
	}
	return result.(*domain.CurrentWeather)
}

// GetForecast returns the configured forecast result, or nil when unset.
func (mock *OpenWeatherMapRepositoryMock) GetForecast(lat, lon string, count int) *domain.Forecast {
	result := mock.Called(lat, lon, count).Get(0)
	if result == nil {
		return nil
	}
	return result.(*domain.Forecast)
}
