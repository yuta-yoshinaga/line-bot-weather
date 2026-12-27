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
	if output != nil && output.Tomorrow {
		if output.Forecast == nil || len(output.Forecast.List) == 0 {
			return weatherUnavailableText
		}
		return weatherPresenter.tomorrowText(output)
	}
	if err := weatherPresenter.validate(output); err != nil {
		return weatherUnavailableText
	}
	currentText := output.Weather.Name + "の現在の天気は" + output.Weather.Weather[0].Description + "、気温は" + formatTemp(output.Weather.Main.Temp) + "°です。"
	currentlyRaining := false
	if output.Umbrella {
		for _, condition := range output.Weather.Weather {
			currentlyRaining = currentlyRaining || isRainOrSnow(condition.ID)
		}
	}
	if output.Forecast == nil || len(output.Forecast.List) == 0 {
		if output.Umbrella {
			if currentlyRaining {
				return currentText + "\n" + umbrellaAdvice(100)
			}
			return currentText + "\n予報を取得できなかったため、傘が必要かはわかりません。"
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
	if output.Umbrella {
		advice := umbrellaAdvice(roundedPop(maxPop))
		if currentlyRaining {
			advice = umbrellaAdvice(100)
		} else if forecastHasRainOrSnow(output.Forecast.List) && roundedPop(maxPop) < 30 {
			advice = umbrellaAdvice(30)
		}
		result += "\n" + advice
	}
	return result
}

func (weatherPresenter WeatherPresenter) tomorrowText(output *usecasepresenter.WeatherOutput) string {
	maxTemp, minTemp, maxPop := output.Forecast.List[0].Main.Temp, output.Forecast.List[0].Main.Temp, 0.0
	var daytime *domain.ForecastEntry
	forecastRainOrSnow := false
	dayDistance := time.Duration(1<<63 - 1)
	jst := time.FixedZone("JST", 9*60*60)
	for i := range output.Forecast.List {
		entry := output.Forecast.List[i]
		maxTemp, minTemp, maxPop = max(maxTemp, entry.Main.Temp), min(minTemp, entry.Main.Temp), max(maxPop, entry.Pop)
		forecastRainOrSnow = forecastRainOrSnow || hasRainOrSnow(entry.Weather)
		if len(entry.Weather) == 0 {
			continue
		}
		at := time.Unix(entry.Dt, 0).In(jst)
		distance := at.Sub(time.Date(at.Year(), at.Month(), at.Day(), 12, 0, 0, 0, jst))
		if distance < 0 {
			distance = -distance
		}
		if daytime == nil || distance < dayDistance {
			daytime, dayDistance = &output.Forecast.List[i], distance
		}
	}
	text := "明日の" + output.Name + "の"
	if daytime != nil {
		text += "昼の天気は" + daytime.Weather[0].Description + "、"
	}
	text += forecastSummary("", maxTemp, minTemp, maxPop)
	if output.Umbrella {
		advicePop := roundedPop(maxPop)
		if forecastRainOrSnow && advicePop < 30 {
			advicePop = 30
		}
		text += "\n" + umbrellaAdvice(advicePop)
	}
	return text
}

// isRainOrSnow は天気 ID が雨または雪の範囲かを返す。
func isRainOrSnow(id int) bool {
	return id >= 200 && id <= 699
}

// hasRainOrSnow は予報項目のいずれかが雨または雪かを返す。
func hasRainOrSnow(weather []domain.Weather) bool {
	for _, condition := range weather {
		if isRainOrSnow(condition.ID) {
			return true
		}
	}
	return false
}

// forecastHasRainOrSnow は予報のいずれかに雨または雪があるかを返す。
func forecastHasRainOrSnow(entries []domain.ForecastEntry) bool {
	for _, entry := range entries {
		if hasRainOrSnow(entry.Weather) {
			return true
		}
	}
	return false
}

// forecastSummary は予報期間の最高気温、最低気温、最大降水確率を文にする。
func forecastSummary(period string, maxTemp, minTemp, maxPop float64) string {
	return period + "最高気温は" + formatTemp(maxTemp) + "°、最低気温は" + formatTemp(minTemp) + "°、降水確率は最大" + strconv.Itoa(roundedPop(maxPop)) + "%です。"
}

// roundedPop は降水確率を整数のパーセントに丸める。
func roundedPop(pop float64) int {
	return int(math.Round(pop * 100))
}

// umbrellaAdvice は降水確率に応じた傘の案内文を返す。
func umbrellaAdvice(pop int) string {
	if pop >= 50 {
		return "傘を持っていくのがおすすめです。"
	}
	if pop >= 30 {
		return "折りたたみ傘があると安心です。"
	}
	return "傘はなくても大丈夫そうです。"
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
