package usecase

import (
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// Render は UTC で動き、tzdata に頼らないため固定オフセットを使う。
var jst = time.FixedZone("JST", 9*60*60)

// WeatherInteractor retrieves weather data and builds a report for the requested period.
type WeatherInteractor struct {
	repository OpenWeatherMapRepositoryIF
	presenter  presenter.WeatherPresenterIF
	now        func() time.Time
}

// NewWeatherInteractor creates an interactor using the supplied repository and presenter.
func NewWeatherInteractor(repository OpenWeatherMapRepositoryIF, presenter presenter.WeatherPresenterIF) *WeatherInteractor {
	weatherInteractor := new(WeatherInteractor)
	weatherInteractor.repository = repository
	weatherInteractor.presenter = presenter
	weatherInteractor.now = time.Now
	return weatherInteractor
}

// GetWeather returns the reply text for the requested current weather or forecast.
func (weatherInteractor WeatherInteractor) GetWeather(input *WeatherInput) string {
	return weatherInteractor.GetWeatherReport(input).Text
}

// GetWeatherReport retrieves current weather or a forecast up to four days ahead, or five days when requested.
// Forecast dates use JST unless LocalDate is set and the API provides a location offset.
func (weatherInteractor WeatherInteractor) GetWeatherReport(input *WeatherInput) *presenter.WeatherReport {
	if input.Week {
		return weatherInteractor.getWeekWeather(input)
	}
	if input.Day >= 1 && input.Day <= 4 {
		return weatherInteractor.getDayWeather(input)
	}
	weatherOutput := new(presenter.WeatherOutput)
	weatherOutput.Day = input.Day
	weatherOutput.Weather = weatherInteractor.repository.GetCurrentWeather(input.Lat, input.Lon)
	if weatherOutput.Weather != nil {
		weatherOutput.Name = input.Name
		if weatherOutput.Name == "" {
			weatherOutput.Name = weatherOutput.Weather.Name
		}
	}
	if weatherOutput.Weather != nil && len(weatherOutput.Weather.Weather) > 0 {
		weatherOutput.Forecast = weatherInteractor.repository.GetForecast(input.Lat, input.Lon, 8)
	}
	if input.Umbrella && weatherOutput.Weather != nil && len(weatherOutput.Weather.Weather) > 0 {
		weatherOutput.Umbrella = umbrellaAdvice(weatherOutput.Weather, weatherOutput.Forecast)
	}
	return weatherInteractor.presenter.GetWeatherReport(weatherOutput)
}

func (weatherInteractor WeatherInteractor) getWeekWeather(input *WeatherInput) *presenter.WeatherReport {
	forecast := weatherInteractor.repository.GetForecast(input.Lat, input.Lon, 40)
	location := jst
	if input.LocalDate && forecast != nil && forecast.City.Timezone != nil {
		location = time.FixedZone("forecast", *forecast.City.Timezone)
	}
	output := &presenter.WeatherOutput{Name: input.Name, Location: location}
	if output.Name == "" && forecast != nil {
		output.Name = forecast.City.Name
	}
	if output.Name == "" {
		output.Name = "送信された場所"
	}
	output.Week = make([]*domain.Forecast, 0, 5)
	now := weatherInteractor.now()
	// 夜は今日の予報が残っていないので、明日から数えて 5 日分にする
	for day := 0; day <= 5 && len(output.Week) < 5; day++ {
		if daily := dayForecast(forecast, now, day, location); daily != nil {
			output.Week = append(output.Week, daily)
			if len(output.Week) == 1 && day == 0 {
				output.WeekFromToday = true
			}
		}
	}
	return weatherInteractor.presenter.GetWeatherReport(output)
}

func (weatherInteractor WeatherInteractor) getDayWeather(input *WeatherInput) *presenter.WeatherReport {
	weatherOutput := new(presenter.WeatherOutput)
	weatherOutput.Day = input.Day
	weatherOutput.Name = input.Name
	// 0 時に聞かれても対象日の 21 時まで届く件数。無料の予報は 40 件まで。
	forecast := weatherInteractor.repository.GetForecast(input.Lat, input.Lon, 8*(input.Day+1))
	location := jst
	if input.LocalDate && forecast != nil && forecast.City.Timezone != nil {
		location = time.FixedZone("forecast", *forecast.City.Timezone)
	}
	if input.LocalDate {
		weatherOutput.Location = location
	}
	if weatherOutput.Name == "" && forecast != nil {
		weatherOutput.Name = forecast.City.Name
	}
	if weatherOutput.Name == "" {
		weatherOutput.Name = "送信された場所"
	}
	weatherOutput.Forecast = dayForecast(forecast, weatherInteractor.now(), input.Day, location)
	if input.Umbrella && weatherOutput.Forecast != nil {
		weatherOutput.Umbrella = umbrellaAdvice(nil, weatherOutput.Forecast)
	}
	return weatherInteractor.presenter.GetWeatherReport(weatherOutput)
}

// dayForecast は指定日の現地時刻に当たる予報だけを返す。
func dayForecast(forecast *domain.Forecast, now time.Time, day int, location *time.Location) *domain.Forecast {
	if forecast == nil || len(forecast.List) == 0 {
		return nil
	}
	if location == nil {
		location = jst
	}
	today := now.In(location)
	start := time.Date(today.Year(), today.Month(), today.Day()+day, 0, 0, 0, 0, location)
	end := start.AddDate(0, 0, 1)
	filtered := make([]domain.ForecastEntry, 0, 8)
	for _, entry := range forecast.List {
		at := time.Unix(entry.Dt, 0).In(location)
		if !at.Before(start) && at.Before(end) {
			filtered = append(filtered, entry)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return &domain.Forecast{List: filtered}
}
