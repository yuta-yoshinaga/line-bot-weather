package usecase

import "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

// WeatherInteractor 天気情報取得ユースケースインタラクター
type WeatherInteractor struct {
	repository OpenWeatherMapRepositoryIF
	presenter  presenter.WeatherPresenterIF
}

// NewWeatherInteractor コンストラクタ
func NewWeatherInteractor(repository OpenWeatherMapRepositoryIF, presenter presenter.WeatherPresenterIF) *WeatherInteractor {
	weatherInteractor := new(WeatherInteractor)
	weatherInteractor.repository = repository
	weatherInteractor.presenter = presenter
	return weatherInteractor
}

// GetCurrentWeather 天気情報取得メソッド
func (weatherInteractor WeatherInteractor) GetCurrentWeather(input *WeatherInput) string {
	weatherOutput := new(presenter.WeatherOutput)
	query := ""
	if input.City != "" {
		query += "q=" + input.City
	}
	if input.Lat != "" {
		query += "&lat=" + input.Lat
	}
	if input.Lon != "" {
		query += "&lon=" + input.Lon
	}
	query += "&appid=" + input.Appid
	query += "&lang=ja"
	query += "&units=metric"
	weatherOutput.Weather = weatherInteractor.repository.GetCurrentWeather(query)
	if weatherOutput.Weather != nil && len(weatherOutput.Weather.Weather) > 0 {
		weatherOutput.Forecast = weatherInteractor.repository.GetForecast(query + "&cnt=8")
	}
	return weatherInteractor.presenter.GetWeatherText(weatherOutput)
}
