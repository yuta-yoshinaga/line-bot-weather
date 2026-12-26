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

// GetWeatherController 天気情報取得メソッド
func (factoryMethod FactoryMethod) GetWeatherController(appid string, url string) controller.WeatherControllerIF {
	return controller.NewWeatherController(usecase.NewWeatherInteractor(openweathermap.NewOpenWeatherMapRepository(url),
		presenter.NewWeatherPresenter()),
		appid)
}

// GetWeatherLineController 天気情報取得メソッド
func (factoryMethod FactoryMethod) GetWeatherLineController(appid string, url string, channelSecret string, channelToken string) controller.WeatherLineControllerIF {
	return controller.NewWeatherLineController(usecase.NewWeatherInteractor(openweathermap.NewOpenWeatherMapRepository(url),
		presenter.NewWeatherPresenter()),
		appid,
		channelSecret,
		channelToken)
}
