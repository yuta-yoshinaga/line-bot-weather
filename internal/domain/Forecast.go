package domain

// Forecast 3時間ごとの天気予報
type Forecast struct {
	List []ForecastEntry `json:"list"`
}

// ForecastEntry 3時間ごとの予報データ
type ForecastEntry struct {
	Main ForecastMain `json:"main"`
	Pop  float64      `json:"pop"`
}

// ForecastMain 予報時点の気温
type ForecastMain struct {
	Temp float64 `json:"temp"`
}
