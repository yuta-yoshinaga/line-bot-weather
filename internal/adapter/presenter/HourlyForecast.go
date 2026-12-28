package presenter

import (
	"strconv"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// hourlyLocation は現在予報のタイムゾーンを決める。
func hourlyLocation(forecast *domain.Forecast, location *time.Location) *time.Location {
	if forecast != nil && forecast.City.Timezone != nil {
		return time.FixedZone("forecast", *forecast.City.Timezone)
	}
	return outputLocation(location)
}

// hourlyForecasts は表示する3時間ごとの予報を作る。
func hourlyForecasts(entries []domain.ForecastEntry, location *time.Location, current bool) []usecasepresenter.HourForecast {
	hours := make([]usecasepresenter.HourForecast, 0, 6)
	for _, entry := range entries {
		if entry.Dt == 0 || len(entry.Weather) == 0 {
			continue
		}
		at := time.Unix(entry.Dt, 0).In(location)
		if !current && at.Hour() < 6 {
			continue
		}
		hours = append(hours, usecasepresenter.HourForecast{
			Time: strconv.Itoa(at.Hour()) + "時", Kind: weatherKind(entry.Weather[0]),
			Temp: formatTemp(entry.Main.Temp) + "°", Pop: strconv.Itoa(roundedPop(entry.Pop)) + "%",
		})
		if current && len(hours) == 6 {
			break
		}
	}
	if len(hours) == 0 {
		return nil
	}
	return hours
}

// precipitationNote は最初に降水が見込まれる時刻を文にする。
func precipitationNote(entries []domain.ForecastEntry, location *time.Location, currentWeather *domain.CurrentWeather, current bool) string {
	if current && currentWeather != nil && rainOrSnow(currentWeather.Weather) != "" {
		return ""
	}
	var observed time.Time
	if current && currentWeather != nil && currentWeather.Dt != 0 {
		observed = time.Unix(int64(currentWeather.Dt), 0).In(location)
	}
	for _, entry := range entries {
		kind := rainOrSnow(entry.Weather)
		if entry.Dt == 0 || kind == "" || roundedPop(entry.Pop) < 30 {
			continue
		}
		at := time.Unix(entry.Dt, 0).In(location)
		likelihood := "の見込みです。"
		if roundedPop(entry.Pop) < 50 {
			likelihood = "の可能性があります。"
		}
		prefix := ""
		tomorrow := observed.AddDate(0, 0, 1)
		if !observed.IsZero() && at.Year() == tomorrow.Year() && at.YearDay() == tomorrow.YearDay() {
			prefix = "明日の"
		}
		return prefix + strconv.Itoa(at.Hour()) + "時ごろから" + kind + likelihood
	}
	return ""
}

// rainOrSnow は、並んだ天気の中で最初の雨か雪を「雨」「雪」で返す。なければ空にする。
func rainOrSnow(conditions []domain.Weather) string {
	for _, condition := range conditions {
		if condition.IsRainOrSnow() {
			if condition.ID >= 600 {
				return "雪"
			}
			return "雨"
		}
	}
	return ""
}
