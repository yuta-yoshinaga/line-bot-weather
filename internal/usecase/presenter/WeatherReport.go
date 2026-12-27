package presenter

// WeatherReport は天気の返信文とカード用データをまとめる。
type WeatherReport struct {
	Text string
	Card *WeatherCard
}

// WeatherCard は天気カードに表示する情報を表す。
type WeatherCard struct {
	Title         string
	Place         string
	Answer        string
	Umbrella      UmbrellaAdvice
	Kind          WeatherKind
	Condition     string
	Temp          string
	Details       []CardItem
	Forecast      []CardItem
	ForecastTitle string
	Days          []DayForecast
}

// DayForecast は週間カードに表示する 1 日分の予報。
type DayForecast struct {
	Date string
	Kind WeatherKind
	High string
	Low  string
	Pop  string
}

// CardItem はカードのラベルと値を表す。
type CardItem struct{ Label, Value string }

// WeatherKind は天気の見た目の種類を表す。
type WeatherKind int

const (
	// Unknown は判定できない天気。
	Unknown WeatherKind = iota
	// Thunder は雷。
	Thunder
	// Rain は雨。
	Rain
	// Snow は雪。
	Snow
	// Fog は霧。
	Fog
	// Sunny は晴れ。
	Sunny
	// ClearNight は夜の晴れ。
	ClearNight
	// PartlyCloudy は一部曇り。
	PartlyCloudy
	// Cloudy は曇り。
	Cloudy
)
