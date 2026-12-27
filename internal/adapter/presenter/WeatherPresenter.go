package presenter

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

const weatherUnavailableText = "天気を取得できませんでした。時間をおいてお試しください。"

// WeatherPresenter 天気情報取得プレゼンター
type WeatherPresenter struct {
}

// NewWeatherPresenter コンストラクタ
func NewWeatherPresenter() *WeatherPresenter {
	weatherPresenter := new(WeatherPresenter)
	return weatherPresenter
}

// GetWeatherText 天気予報テキスト取得
func (weatherPresenter WeatherPresenter) GetWeatherText(output *usecasepresenter.WeatherOutput) string {
	if output != nil && output.Day >= 1 && output.Day <= 4 {
		if output.Forecast == nil || len(output.Forecast.List) == 0 {
			return weatherUnavailableText
		}
		return weatherPresenter.tomorrowText(output)
	}
	if err := weatherPresenter.validate(output); err != nil {
		return weatherUnavailableText
	}
	currentText := output.Name + "の現在の天気は" + output.Weather.Weather[0].Description + "、気温は" + formatTemp(output.Weather.Main.Temp) + "°（体感" + formatTemp(output.Weather.Main.FeelsLike) + "°）、湿度" + strconv.Itoa(output.Weather.Main.Humidity) + "%、風速" + formatTemp(output.Weather.Wind.Speed) + "m/sです。"
	if output.Forecast == nil || len(output.Forecast.List) == 0 {
		if output.Umbrella != usecasepresenter.UmbrellaNone {
			return currentText + "\n" + umbrellaText(output.Umbrella)
		}
		return currentText
	}
	// 予報は次の3時間から始まるので、今の気温も範囲に含める
	maxTemp := output.Weather.Main.Temp
	minTemp := output.Weather.Main.Temp
	maxPop := 0.0
	for _, entry := range output.Forecast.List {
		maxTemp = max(maxTemp, entry.Main.Temp)
		minTemp = min(minTemp, entry.Main.Temp)
		maxPop = max(maxPop, entry.Pop)
	}
	result := currentText + "\n" + forecastSummary("これから24時間の", maxTemp, minTemp, maxPop)
	if output.Umbrella != usecasepresenter.UmbrellaNone {
		result += "\n" + umbrellaText(output.Umbrella)
	}
	return result
}

func (weatherPresenter WeatherPresenter) tomorrowText(output *usecasepresenter.WeatherOutput) string {
	maxTemp, minTemp, maxPop := output.Forecast.List[0].Main.Temp, output.Forecast.List[0].Main.Temp, 0.0
	var daytime *domain.ForecastEntry
	dayDistance := time.Duration(1<<63 - 1)
	location := output.Location
	if location == nil {
		location = time.FixedZone("JST", 9*60*60)
	}
	for i := range output.Forecast.List {
		entry := output.Forecast.List[i]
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
			daytime, dayDistance = &output.Forecast.List[i], distance
		}
	}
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
		text += "\n" + umbrellaText(output.Umbrella)
	}
	return text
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
