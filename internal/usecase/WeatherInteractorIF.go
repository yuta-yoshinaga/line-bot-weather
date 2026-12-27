package usecase

// WeatherInteractorIF 天気情報取得インプットインタフェース
type WeatherInteractorIF interface {
	GetWeather(input *WeatherInput) string
}
