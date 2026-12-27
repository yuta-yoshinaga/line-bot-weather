package usecase

// WeatherInput 天気情報取得インプットデータ
type WeatherInput struct {
	Appid    string
	Name     string
	Lat      string
	Lon      string
	Tomorrow bool
	Umbrella bool
}
