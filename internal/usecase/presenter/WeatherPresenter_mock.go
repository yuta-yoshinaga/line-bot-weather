package presenter

import (
	"github.com/stretchr/testify/mock"
)

// WeatherPresenterMock is a mock implementation of WeatherPresenterIF.
type WeatherPresenterMock struct {
	mock.Mock
}

// NewWeatherPresenterMock creates a presenter mock for use in tests.
func NewWeatherPresenterMock() *WeatherPresenterMock {
	weatherPresenterMock := new(WeatherPresenterMock)
	return weatherPresenterMock
}

// GetWeatherText returns the configured plain-text reply.
func (mock *WeatherPresenterMock) GetWeatherText(output *WeatherOutput) string {
	return mock.Called(output).Get(0).(string)
}

// GetWeatherReport returns the report configured in the mock expectation.
func (mock *WeatherPresenterMock) GetWeatherReport(output *WeatherOutput) *WeatherReport {
	return mock.Called(output).Get(0).(*WeatherReport)
}
