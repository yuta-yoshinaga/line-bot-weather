// Package usecase provides test doubles for controller dependencies.
package usecase

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

	"github.com/stretchr/testify/mock"
)

// WeatherInteractorMock is a mock implementation of the weather interactor interface.
type WeatherInteractorMock struct {
	mock.Mock
}

// NewWeatherInteractorMock creates an interactor mock for use in tests.
func NewWeatherInteractorMock() *WeatherInteractorMock {
	weatherInteractorMock := new(WeatherInteractorMock)
	return weatherInteractorMock
}

// GetWeather returns the configured reply text.
func (mock *WeatherInteractorMock) GetWeather(input *usecase.WeatherInput) string {
	return mock.Called(input).Get(0).(string)
}

// GetWeatherReport returns the report configured in the mock expectation.
func (mock *WeatherInteractorMock) GetWeatherReport(input *usecase.WeatherInput) *usecasepresenter.WeatherReport {
	return mock.Called(input).Get(0).(*usecasepresenter.WeatherReport)
}
