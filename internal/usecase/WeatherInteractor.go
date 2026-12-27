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
	if input.Lat != "" {
		query += "lat=" + input.Lat
	}
	if input.Lon != "" {
		if query != "" {
			query += "&"
		}
		query += "lon=" + input.Lon
	}
	if query != "" {
		query += "&"
	}
	query += "appid=" + input.Appid + "&lang=ja&units=metric"
	weatherOutput.Weather = weatherInteractor.repository.GetCurrentWeather(query)
	if weatherOutput.Weather != nil && input.Name != "" {
		weatherOutput.Weather.Name = input.Name
	}
	if weatherOutput.Weather != nil && len(weatherOutput.Weather.Weather) > 0 {
		weatherOutput.Forecast = weatherInteractor.repository.GetForecast(query + "&cnt=8")
	}
	return weatherInteractor.presenter.GetWeatherText(weatherOutput)
}
