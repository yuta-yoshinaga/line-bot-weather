package presenter

import (
	"fmt"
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
	return output.Weather.Name + "の本日の天気は" + output.Weather.Weather[0].Description + "。現在の気温は" + strconv.FormatFloat(output.Weather.Main.Temp, 'f', -1, 64) + "°、最高気温は" + strconv.FormatFloat(output.Weather.Main.TempMax, 'f', -1, 64) + "°、最低気温は" + strconv.FormatFloat(output.Weather.Main.TempMin, 'f', -1, 64) + "°です。"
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
