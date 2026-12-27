package controller

import (
	"math"
	"net/url"
	"strconv"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func makeLocationPostback(lat, lon string, day int, umbrella bool) string {
	if day < 0 || day > 4 {
		return ""
	}
	return makeLocationPostbackDay(lat, lon, strconv.Itoa(day), umbrella)
}

func makeLocationWeekPostback(lat, lon string) string {
	return makeLocationPostbackDay(lat, lon, "week", false)
}

func makeLocationPostbackDay(lat, lon, day string, umbrella bool) string {
	latValue, _ := strconv.ParseFloat(lat, 64)
	lonValue, _ := strconv.ParseFloat(lon, 64)
	values := url.Values{}
	values.Set("v", "1")
	values.Set("lat", strconv.FormatFloat(latValue, 'f', 2, 64))
	values.Set("lon", strconv.FormatFloat(lonValue, 'f', 2, 64))
	values.Set("day", day)
	if umbrella {
		values.Set("umbrella", "1")
	} else {
		values.Set("umbrella", "0")
	}
	return values.Encode()
}

func parseLocationPostback(data string) (input usecase.WeatherInput, ok bool) {
	values, err := url.ParseQuery(data)
	if err != nil || len(values) != 5 {
		return input, false
	}
	for _, value := range values {
		if len(value) != 1 {
			return input, false
		}
	}
	if values.Get("v") != "1" {
		return input, false
	}
	lat, errLat := strconv.ParseFloat(values.Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(values.Get("lon"), 64)
	day, week, errDay := parsePostbackDay(values.Get("day"))
	umbrella, errUmbrella := strconv.Atoi(values.Get("umbrella"))
	if errLat != nil || errLon != nil || errDay != nil || errUmbrella != nil || math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lon) || math.IsInf(lon, 0) || lat < -90 || lat > 90 || lon < -180 || lon > 180 || day < 0 || day > 4 || (umbrella != 0 && umbrella != 1) || (week && umbrella != 0) {
		return input, false
	}
	input.Lat = strconv.FormatFloat(lat, 'f', 2, 64)
	input.Lon = strconv.FormatFloat(lon, 'f', 2, 64)
	if !week {
		input.Day = day
	}
	input.Week = week
	input.Umbrella = umbrella == 1
	input.LocalDate = true
	return input, true
}

func makePlacePostback(name string, day int, umbrella bool) string {
	if day < 0 || day > 4 {
		return ""
	}
	return makePlacePostbackDay(name, strconv.Itoa(day), umbrella)
}

func makePlaceWeekPostback(name string) string {
	return makePlacePostbackDay(name, "week", false)
}

// makePostback は、inputs の場所について、want の日・傘・5 日間を聞くボタンの data を作る。
func makePostback(inputs []usecase.WeatherInput, isPlace bool, want usecase.WeatherInput) string {
	first := inputs[0]
	switch {
	case len(inputs) > 1:
		return makePlacePairPostback([]string{first.Name, inputs[1].Name}, want)
	case isPlace && want.Week:
		return makePlaceWeekPostback(first.Name)
	case isPlace:
		return makePlacePostback(first.Name, want.Day, want.Umbrella)
	case want.Week:
		return makeLocationWeekPostback(first.Lat, first.Lon)
	default:
		return makeLocationPostback(first.Lat, first.Lon, want.Day, want.Umbrella)
	}
}

// parsePostback は、ボタンの data から、天気を聞く場所を 1 つか 2 つ返す。
func parsePostback(data string) (inputs []usecase.WeatherInput, isPlace, ok bool) {
	if pair, ok := parsePlacePairPostback(data); ok {
		return pair, true, true
	}
	input, isPlace, ok := parseWeatherPostback(data)
	return []usecase.WeatherInput{input}, isPlace, ok
}

// makePlacePairPostback は、2 か所と、日・傘・5 日間を v3 の data にする。
func makePlacePairPostback(names []string, want usecase.WeatherInput) string {
	values := url.Values{"v": {"3"}, "place": names, "day": {strconv.Itoa(want.Day)}, "umbrella": {"0"}}
	if want.Week {
		values.Set("day", "week")
	} else if want.Umbrella {
		values.Set("umbrella", "1")
	}
	return values.Encode()
}

// parsePlacePairPostback は、v3 の data を 2 か所の入力に戻す。検証は 1 か所の v2 と同じ関数で行う。
func parsePlacePairPostback(data string) ([]usecase.WeatherInput, bool) {
	values, err := url.ParseQuery(data)
	if err != nil || values.Get("v") != "3" || len(values["v"]) != 1 || len(values["place"]) != 2 {
		return nil, false
	}
	inputs := make([]usecase.WeatherInput, 0, 2)
	names := values["place"]
	values.Set("v", "2")
	for _, name := range names {
		values.Set("place", name)
		input, _, ok := parseWeatherPostback(values.Encode())
		if !ok {
			return nil, false
		}
		inputs = append(inputs, input)
	}
	return inputs, true
}

func makePlacePostbackDay(name, day string, umbrella bool) string {
	values := url.Values{"v": {"2"}, "place": {name}, "day": {day}, "umbrella": {"0"}}
	if umbrella {
		values.Set("umbrella", "1")
	}
	return values.Encode()
}

func parseWeatherPostback(data string) (input usecase.WeatherInput, isPlace bool, ok bool) {
	values, err := url.ParseQuery(data)
	if err != nil {
		return input, false, false
	}
	if values.Get("v") != "2" {
		input, ok = parseLocationPostback(data)
		return input, false, ok
	}
	if len(values) != 4 || len(values["v"]) != 1 || len(values["place"]) != 1 || len(values["day"]) != 1 || len(values["umbrella"]) != 1 {
		return input, false, false
	}
	day, week, dayErr := parsePostbackDay(values.Get("day"))
	umbrella, umbrellaErr := strconv.Atoi(values.Get("umbrella"))
	if dayErr != nil || umbrellaErr != nil || day < 0 || day > 4 || (umbrella != 0 && umbrella != 1) || (week && umbrella != 0) {
		return input, false, false
	}
	name := values.Get("place")
	for _, candidate := range append(append([]place{}, prefectures...), cities...) {
		if candidate.name == name {
			input.Name, input.Lat, input.Lon, input.Day, input.Umbrella, input.Week = candidate.name, candidate.lat, candidate.lon, day, umbrella == 1, week
			return input, true, true
		}
	}
	return input, false, false
}

func parsePostbackDay(value string) (int, bool, error) {
	if value == "week" {
		return 0, true, nil
	}
	day, err := strconv.Atoi(value)
	return day, false, err
}
