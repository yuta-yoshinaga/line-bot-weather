// Package presenter formats weather data as text and structured card output.
package presenter

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

const weatherUnavailableText = "天気を取得できませんでした。時間をおいてお試しください。"

// WeatherPresenter formats weather output for user-facing replies.
type WeatherPresenter struct {
}

// NewWeatherPresenter creates a presenter with no external dependencies.
func NewWeatherPresenter() *WeatherPresenter {
	weatherPresenter := new(WeatherPresenter)
	return weatherPresenter
}

// GetWeatherText formats the supplied output as a plain-text reply.
func (weatherPresenter WeatherPresenter) GetWeatherText(output *usecasepresenter.WeatherOutput) string {
	return weatherPresenter.GetWeatherReport(output).Text
}

// GetWeatherReport formats the reply text and optional card data for the supplied weather output.
func (weatherPresenter WeatherPresenter) GetWeatherReport(output *usecasepresenter.WeatherOutput) *usecasepresenter.WeatherReport {
	text := weatherPresenter.weatherText(output)
	report := &usecasepresenter.WeatherReport{Text: text}
	card := weatherPresenter.weatherCard(output)
	if card != nil {
		report.Card = card
	}
	return report
}

func (weatherPresenter WeatherPresenter) weatherText(output *usecasepresenter.WeatherOutput) string {
	if output != nil && output.Week != nil {
		return weatherPresenter.weekText(output)
	}
	if output != nil && output.Day >= 1 && output.Day <= 4 {
		if output.Forecast == nil || len(output.Forecast.List) == 0 {
			return weatherUnavailableText
		}
		text := weatherPresenter.dayText(output)
		location := outputLocation(output.Location)
		if note := precipitationNote(output.Forecast.List, location, nil, false); note != "" {
			text += "\n" + note
		}
		return text
	}
	if err := weatherPresenter.validate(output); err != nil {
		return weatherUnavailableText
	}
	currentText := output.Name + "の現在の天気は" + output.Weather.Weather[0].Description + "、気温は" + formatTemp(output.Weather.Main.Temp) + "°（体感" + formatTemp(output.Weather.Main.FeelsLike) + "°）、湿度" + strconv.Itoa(output.Weather.Main.Humidity) + "%、風速" + formatTemp(output.Weather.Wind.Speed) + "m/sです。"
	if output.Forecast == nil || len(output.Forecast.List) == 0 {
		if output.Umbrella != usecasepresenter.UmbrellaNone {
			return umbrellaText(output.Umbrella) + "\n" + currentText
		}
		return currentText
	}
	// 予報は次の3時間から始まるので、今の気温も範囲に含める
	location := hourlyLocation(output.Forecast, output.Location)
	maxTemp, minTemp, maxPop, _ := forecastValues(output.Forecast.List, location)
	maxTemp, minTemp = max(maxTemp, output.Weather.Main.Temp), min(minTemp, output.Weather.Main.Temp)
	result := currentText + "\n" + forecastSummary("これから24時間の", maxTemp, minTemp, maxPop)
	if output.Umbrella != usecasepresenter.UmbrellaNone {
		result = umbrellaText(output.Umbrella) + "\n" + result
	}
	if note := precipitationNote(output.Forecast.List, location, output.Weather, true); note != "" {
		result += "\n" + note
	}
	return result
}

func (weatherPresenter WeatherPresenter) weekText(output *usecasepresenter.WeatherOutput) string {
	if len(output.Week) == 0 {
		return weatherUnavailableText
	}
	lines := []string{output.Name + "の5日間の天気です。"}
	for i, day := range weekForecastDays(output.Week, outputLocation(output.Location)) {
		line := day.values.Date
		if i == 0 && output.WeekFromToday {
			line = "今日これから"
		}
		if day.description != "" {
			line += " " + day.description
		}
		line += " 最高" + day.values.High + " 最低" + day.values.Low + " 降水" + day.values.Pop
		lines = append(lines, line)
	}
	if len(lines) == 1 {
		return weatherUnavailableText
	}
	return strings.Join(lines, "\n")
}

func (weatherPresenter WeatherPresenter) dayText(output *usecasepresenter.WeatherOutput) string {
	location := outputLocation(output.Location)
	maxTemp, minTemp, maxPop, daytime := forecastValues(output.Forecast.List, location)
	dayName := "明日"
	if output.Day >= 2 {
		dayName = strconv.Itoa(output.Day) + "日後"
		if output.Day == 2 {
			dayName = "明後日"
		}
		at := time.Unix(output.Forecast.List[0].Dt, 0).In(location)
		dayName += "（" + strconv.Itoa(int(at.Month())) + "月" + strconv.Itoa(at.Day()) + "日）"
	}
	text := dayName + "の" + output.Name + "の"
	if daytime != nil {
		text += "昼の天気は" + daytime.Weather[0].Description + "、"
	}
	text += forecastSummary("", maxTemp, minTemp, maxPop)
	if output.Umbrella != usecasepresenter.UmbrellaNone {
		text = umbrellaText(output.Umbrella) + "\n" + text
	}
	return text
}

func (weatherPresenter WeatherPresenter) weatherCard(output *usecasepresenter.WeatherOutput) *usecasepresenter.WeatherCard {
	if output == nil {
		return nil
	}
	card := &usecasepresenter.WeatherCard{Place: output.Name, Umbrella: output.Umbrella}
	if output.Week != nil {
		return weatherWeekCard(output)
	}
	if output.Umbrella != usecasepresenter.UmbrellaNone {
		card.Answer = umbrellaText(output.Umbrella)
	}
	location := outputLocation(output.Location)
	if output.Day >= 1 && output.Day <= 4 {
		if output.Forecast == nil || len(output.Forecast.List) == 0 {
			return nil
		}
		at := time.Unix(output.Forecast.List[0].Dt, 0).In(location)
		labels := []string{"", "明日", "明後日", "3日後", "4日後"}
		card.Title = labels[output.Day] + " " + formatForecastDate(at)
		maxTemp, minTemp, maxPop, daytime := forecastValues(output.Forecast.List, location)
		if daytime != nil {
			card.Condition = daytime.Weather[0].Description
			card.Kind = weatherKind(daytime.Weather[0])
		}
		card.Forecast = []usecasepresenter.CardItem{{Label: "最高", Value: formatTemp(maxTemp) + "°"}, {Label: "最低", Value: formatTemp(minTemp) + "°"}, {Label: "降水確率", Value: strconv.Itoa(roundedPop(maxPop)) + "%"}}
		card.Hours = hourlyForecasts(output.Forecast.List, location, false)
		card.Note = precipitationNote(output.Forecast.List, location, nil, false)
		return card
	}
	if err := weatherPresenter.validate(output); err != nil {
		return nil
	}
	card.Title = "今の天気"
	current := output.Weather.Weather[0]
	card.Kind, card.Condition = weatherKind(current), current.Description
	card.Temp = formatTemp(output.Weather.Main.Temp) + "°"
	card.Details = []usecasepresenter.CardItem{{Label: "体感", Value: formatTemp(output.Weather.Main.FeelsLike) + "°"}, {Label: "湿度", Value: strconv.Itoa(output.Weather.Main.Humidity) + "%"}, {Label: "風速", Value: formatTemp(output.Weather.Wind.Speed) + "m/s"}}
	if output.Forecast != nil && len(output.Forecast.List) > 0 {
		maxTemp, minTemp, maxPop, _ := forecastValues(output.Forecast.List, location)
		maxTemp, minTemp = max(maxTemp, output.Weather.Main.Temp), min(minTemp, output.Weather.Main.Temp)
		card.ForecastTitle = "これから24時間"
		card.Forecast = []usecasepresenter.CardItem{{Label: "最高", Value: formatTemp(maxTemp) + "°"}, {Label: "最低", Value: formatTemp(minTemp) + "°"}, {Label: "降水確率", Value: strconv.Itoa(roundedPop(maxPop)) + "%"}}
		location = hourlyLocation(output.Forecast, output.Location)
		card.Hours = hourlyForecasts(output.Forecast.List, location, true)
		card.Note = precipitationNote(output.Forecast.List, location, output.Weather, true)
	}
	return card
}

type weekDayValues struct {
	values      usecasepresenter.DayForecast
	description string
	kind        usecasepresenter.WeatherKind
}

func weatherWeekCard(output *usecasepresenter.WeatherOutput) *usecasepresenter.WeatherCard {
	days := weekForecastDays(output.Week, outputLocation(output.Location))
	if len(days) == 0 {
		return nil
	}
	card := &usecasepresenter.WeatherCard{Title: "5日間の天気", Place: output.Name, Umbrella: output.Umbrella}
	for i, day := range days {
		forecast := day.values
		if i == 0 && output.WeekFromToday {
			forecast.Date = "今日これから"
		}
		forecast.Kind = day.kind
		card.Days = append(card.Days, forecast)
	}
	return card
}

func weekForecastDays(week []*domain.Forecast, location *time.Location) []weekDayValues {
	days := make([]weekDayValues, 0, len(week))
	for _, forecast := range week {
		if forecast == nil || len(forecast.List) == 0 {
			continue
		}
		maxTemp, minTemp, maxPop, daytime := forecastValues(forecast.List, location)
		at := time.Unix(forecast.List[0].Dt, 0).In(location)
		day := weekDayValues{values: usecasepresenter.DayForecast{
			Date: formatForecastDate(at), High: formatTemp(maxTemp) + "°", Low: formatTemp(minTemp) + "°", Pop: strconv.Itoa(roundedPop(maxPop)) + "%",
		}}
		if daytime != nil {
			day.description = daytime.Weather[0].Description
			day.kind = weatherKind(daytime.Weather[0])
		}
		days = append(days, day)
	}
	return days
}

func formatForecastDate(at time.Time) string {
	weekdays := []string{"日", "月", "火", "水", "木", "金", "土"}
	return at.Format("1/2") + "（" + weekdays[at.Weekday()] + "）"
}

func outputLocation(location *time.Location) *time.Location {
	if location == nil {
		return time.FixedZone("JST", 9*60*60)
	}
	return location
}

func weatherKind(weather domain.Weather) usecasepresenter.WeatherKind {
	switch {
	case weather.ID >= 200 && weather.ID <= 299:
		return usecasepresenter.Thunder
	case weather.ID >= 300 && weather.ID <= 599:
		return usecasepresenter.Rain
	case weather.ID >= 600 && weather.ID <= 699:
		return usecasepresenter.Snow
	case weather.ID >= 700 && weather.ID <= 799:
		return usecasepresenter.Fog
	case weather.ID == 800 && len(weather.Icon) > 0 && weather.Icon[len(weather.Icon)-1] == 'n':
		return usecasepresenter.ClearNight
	case weather.ID == 800:
		return usecasepresenter.Sunny
	case weather.ID == 801 || weather.ID == 802:
		return usecasepresenter.PartlyCloudy
	case weather.ID == 803 || weather.ID == 804:
		return usecasepresenter.Cloudy
	default:
		return usecasepresenter.Unknown
	}
}

func forecastValues(entries []domain.ForecastEntry, location *time.Location) (float64, float64, float64, *domain.ForecastEntry) {
	maxTemp, minTemp, maxPop := entries[0].Main.Temp, entries[0].Main.Temp, 0.0
	var daytime *domain.ForecastEntry
	location = outputLocation(location)
	dayDistance := time.Duration(1<<63 - 1)
	for i := range entries {
		entry := &entries[i]
		maxTemp, minTemp, maxPop = max(maxTemp, entry.Main.Temp), min(minTemp, entry.Main.Temp), max(maxPop, entry.Pop)
		if len(entry.Weather) == 0 {
			continue
		}
		at := time.Unix(entry.Dt, 0).In(location)
		distance := at.Sub(time.Date(at.Year(), at.Month(), at.Day(), 12, 0, 0, 0, location))
		if distance < 0 {
			distance = -distance
		}
		if daytime == nil || distance < dayDistance {
			daytime, dayDistance = entry, distance
		}
	}
	return maxTemp, minTemp, maxPop, daytime
}

// forecastSummary は予報期間の最高気温、最低気温、最大降水確率を文にする。
func forecastSummary(period string, maxTemp, minTemp, maxPop float64) string {
	return period + "最高気温は" + formatTemp(maxTemp) + "°、最低気温は" + formatTemp(minTemp) + "°、降水確率は最大" + strconv.Itoa(roundedPop(maxPop)) + "%です。"
}

// roundedPop は降水確率を整数のパーセントに丸める。
func roundedPop(pop float64) int {
	return int(math.Round(pop * 100))
}

// umbrellaText は傘の案内種別を返信文にする。
func umbrellaText(advice usecasepresenter.UmbrellaAdvice) string {
	switch advice {
	case usecasepresenter.UmbrellaNeeded:
		return "傘を持っていくのがおすすめです。"
	case usecasepresenter.UmbrellaFolding:
		return "折りたたみ傘があると安心です。"
	case usecasepresenter.UmbrellaNotNeeded:
		return "傘はなくても大丈夫そうです。"
	case usecasepresenter.UmbrellaUnknown:
		return "予報を取得できなかったため、傘が必要かはわかりません。"
	default:
		return ""
	}
}

// formatTemp は、気温を整数に丸める。整数にしてから文字にするので「-0」にはならない
func formatTemp(temp float64) string {
	return strconv.Itoa(int(math.Round(temp)))
}

// validate 入力オブジェクト検証
func (weatherPresenter WeatherPresenter) validate(output *usecasepresenter.WeatherOutput) error {
	if output == nil {
		return fmt.Errorf("output nil")
	}
	if output.Weather == nil {
		return fmt.Errorf("output.Weather nil")
	}
	if len(output.Weather.Weather) == 0 {
		return fmt.Errorf("output.Weather.Weather size zero")
	}
	return nil
}
