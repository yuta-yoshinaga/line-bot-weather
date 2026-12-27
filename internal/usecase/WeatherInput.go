package usecase

// WeatherInput 天気情報取得インプットデータ
type WeatherInput struct {
	Name      string
	Lat       string
	Lon       string
	Day       int
	Umbrella  bool
	LocalDate bool
	Week      bool
}
