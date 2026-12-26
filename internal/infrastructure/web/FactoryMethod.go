package web

import (
	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/presenter"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/infrastructure/openweathermap"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// FactoryMethod ファクトリーメソッド
type FactoryMethod struct {
}

// NewFactoryMethod コンストラクタ
func NewFactoryMethod() *FactoryMethod {
	factoryMethod := new(FactoryMethod)
	return factoryMethod
}

// GetWeatherContller 天気情報取得メソッド
func (factoryMethod FactoryMethod) GetWeatherContller(appid string, url string) controller.WeatherContllerIF {
	return controller.NewWeatherContller(usecase.NewWeatherInteractor(openweathermap.NewOpenWeatherMapRepository(url),
		presenter.NewWeatherPresenter()),
		appid)
}

// GetWeatherLineContller 天気情報取得メソッド
func (factoryMethod FactoryMethod) GetWeatherLineContller(appid string, url string, channelSecret string, channelToken string) controller.WeatherLineContllerIF {
	return controller.NewWeatherLineContller(usecase.NewWeatherInteractor(openweathermap.NewOpenWeatherMapRepository(url),
		presenter.NewWeatherPresenter()),
		appid,
		channelSecret,
		channelToken)
}
