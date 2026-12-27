package usecase

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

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

// GetWeather 天気情報取得メソッド
func (mock *WeatherInteractorMock) GetWeather(input *usecase.WeatherInput) string {
	return mock.Called(input).Get(0).(string)
}

// GetWeatherReport 天気予報レポート取得
func (mock *WeatherInteractorMock) GetWeatherReport(input *usecase.WeatherInput) *usecasepresenter.WeatherReport {
	return mock.Called(input).Get(0).(*usecasepresenter.WeatherReport)
}
