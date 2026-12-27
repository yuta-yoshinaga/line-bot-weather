package controller

import (
	"math"
	"net/url"
	"strconv"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

func makeLocationPostback(lat, lon string, day int, umbrella bool) string {
	latValue, _ := strconv.ParseFloat(lat, 64)
	lonValue, _ := strconv.ParseFloat(lon, 64)
	values := url.Values{}
	values.Set("v", "1")
	values.Set("lat", strconv.FormatFloat(latValue, 'f', 2, 64))
	values.Set("lon", strconv.FormatFloat(lonValue, 'f', 2, 64))
	values.Set("day", strconv.Itoa(day))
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
	if values.Get("v") != "1" {
		return input, false
	}
	lat, errLat := strconv.ParseFloat(values.Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(values.Get("lon"), 64)
	day, errDay := strconv.Atoi(values.Get("day"))
	umbrella, errUmbrella := strconv.Atoi(values.Get("umbrella"))
	if errLat != nil || errLon != nil || errDay != nil || errUmbrella != nil || math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lon) || math.IsInf(lon, 0) || lat < -90 || lat > 90 || lon < -180 || lon > 180 || day < 0 || day > 4 || (umbrella != 0 && umbrella != 1) {
		return input, false
	}
	input.Lat = strconv.FormatFloat(lat, 'f', 2, 64)
	input.Lon = strconv.FormatFloat(lon, 'f', 2, 64)
	input.Day = day
	input.Umbrella = umbrella == 1
	input.LocalDate = true
	return input, true
}
