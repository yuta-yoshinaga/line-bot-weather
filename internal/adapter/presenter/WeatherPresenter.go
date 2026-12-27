package presenter

import (
	"fmt"
	"math"
	"strconv"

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
	if err := weatherPresenter.validate(output); err != nil {
		return weatherUnavailableText
	}
	currentText := output.Weather.Name + "の現在の天気は" + output.Weather.Weather[0].Description + "、気温は" + formatTemp(output.Weather.Main.Temp) + "°です。"
	if output.Forecast == nil || len(output.Forecast.List) == 0 {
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
	return currentText + "\nこれから24時間の最高気温は" + formatTemp(maxTemp) + "°、最低気温は" + formatTemp(minTemp) + "°、降水確率は最大" + strconv.Itoa(int(math.Round(maxPop*100))) + "%です。"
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
