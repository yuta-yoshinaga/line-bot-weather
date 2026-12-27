package usecase

import (
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// WeatherInteractor 天気情報取得ユースケースインタラクター
type WeatherInteractor struct {
	repository OpenWeatherMapRepositoryIF
	presenter  presenter.WeatherPresenterIF
	now        func() time.Time
}

// NewWeatherInteractor コンストラクタ
func NewWeatherInteractor(repository OpenWeatherMapRepositoryIF, presenter presenter.WeatherPresenterIF) *WeatherInteractor {
	weatherInteractor := new(WeatherInteractor)
	weatherInteractor.repository = repository
	weatherInteractor.presenter = presenter
	weatherInteractor.now = time.Now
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
	weatherOutput.Tomorrow = input.Tomorrow
	weatherOutput.Umbrella = input.Umbrella
	if input.Tomorrow {
		weatherOutput.Name = input.Name
		forecast := weatherInteractor.repository.GetForecast(query + "&cnt=16")
		if forecast != nil {
			jst := time.FixedZone("JST", 9*60*60)
			today := weatherInteractor.now().In(jst)
			start := time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, jst)
			end := start.AddDate(0, 0, 1)
			filtered := make([]domain.ForecastEntry, 0, 8)
			for _, entry := range forecast.List {
				at := time.Unix(entry.Dt, 0).In(jst)
				if !at.Before(start) && at.Before(end) {
					filtered = append(filtered, entry)
				}
			}
			if len(filtered) > 0 {
				weatherOutput.Forecast = &domain.Forecast{List: filtered}
			}
		}
		return weatherInteractor.presenter.GetWeatherText(weatherOutput)
	}
	weatherOutput.Weather = weatherInteractor.repository.GetCurrentWeather(query)
	if weatherOutput.Weather != nil && input.Name != "" {
		weatherOutput.Weather.Name = input.Name
	}
	if weatherOutput.Weather != nil && len(weatherOutput.Weather.Weather) > 0 {
		weatherOutput.Forecast = weatherInteractor.repository.GetForecast(query + "&cnt=8")
	}
	return weatherInteractor.presenter.GetWeatherText(weatherOutput)
}
