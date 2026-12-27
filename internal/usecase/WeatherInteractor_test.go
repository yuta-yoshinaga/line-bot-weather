package usecase

import (
	"testing"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

	"github.com/stretchr/testify/assert"
)

// TestWeatherInteractor_GetCurrentWeather GetCurrentWeatherのテスト
func TestWeatherInteractor_GetCurrentWeather(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockRepo := NewOpenWeatherMapRepositoryMock()
		mockRepo.On("GetCurrentWeather", "appid=&lang=ja&units=metric").Return(&domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}).Once()
		mockRepo.On("GetForecast", "appid=&lang=ja&units=metric&cnt=8").Return((*domain.Forecast)(nil)).Once()

		testWeatherOut := new(usecasepresenter.WeatherOutput)
		testWeatherOut.Weather = &domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}
		mockPre := usecasepresenter.NewWeatherPresenterMock()
		mockPre.On("GetWeatherText", testWeatherOut).Return("東京都の現在の天気は晴れ、気温は15°です。").Once()

		weatherInteractor := NewWeatherInteractor(mockRepo, mockPre)

		input := new(WeatherInput)
		currentWeather := weatherInteractor.GetCurrentWeather(input)
		assert.Equal(t, "東京都の現在の天気は晴れ、気温は15°です。", currentWeather)
		mockRepo.AssertCalled(t, "GetCurrentWeather", "appid=&lang=ja&units=metric")
		mockRepo.AssertNumberOfCalls(t, "GetCurrentWeather", 1)
		mockRepo.AssertCalled(t, "GetForecast", "appid=&lang=ja&units=metric&cnt=8")
		mockPre.AssertCalled(t, "GetWeatherText", testWeatherOut)
		mockPre.AssertNumberOfCalls(t, "GetWeatherText", 1)
	})
	t.Run("success", func(t *testing.T) {
		mockRepo := NewOpenWeatherMapRepositoryMock()
		mockRepo.On("GetCurrentWeather", "lat=Lat&lon=Lon&appid=Appid&lang=ja&units=metric").Return(&domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}).Once()
		mockRepo.On("GetForecast", "lat=Lat&lon=Lon&appid=Appid&lang=ja&units=metric&cnt=8").Return((*domain.Forecast)(nil)).Once()

		testWeatherOut := new(usecasepresenter.WeatherOutput)
		testWeatherOut.Weather = &domain.CurrentWeather{Name: "表示名", Weather: []domain.Weather{{Description: "晴れ"}}}
		mockPre := usecasepresenter.NewWeatherPresenterMock()
		mockPre.On("GetWeatherText", testWeatherOut).Return("東京都の現在の天気は晴れ、気温は15°です。").Once()

		weatherInteractor := NewWeatherInteractor(mockRepo, mockPre)

		input := new(WeatherInput)
		input.Appid = "Appid"
		input.Name = "表示名"
		input.Lat = "Lat"
		input.Lon = "Lon"
		currentWeather := weatherInteractor.GetCurrentWeather(input)
		assert.Equal(t, "東京都の現在の天気は晴れ、気温は15°です。", currentWeather)
		mockRepo.AssertCalled(t, "GetCurrentWeather", "lat=Lat&lon=Lon&appid=Appid&lang=ja&units=metric")
		mockRepo.AssertNumberOfCalls(t, "GetCurrentWeather", 1)
		mockRepo.AssertCalled(t, "GetForecast", "lat=Lat&lon=Lon&appid=Appid&lang=ja&units=metric&cnt=8")
		mockPre.AssertCalled(t, "GetWeatherText", testWeatherOut)
		mockPre.AssertNumberOfCalls(t, "GetWeatherText", 1)
	})
	t.Run("forecast reaches the presenter", func(t *testing.T) {
		weather := &domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}
		forecast := &domain.Forecast{List: []domain.ForecastEntry{{Pop: 0.4}}}
		repo := NewOpenWeatherMapRepositoryMock()
		repo.On("GetCurrentWeather", "appid=&lang=ja&units=metric").Return(weather).Once()
		repo.On("GetForecast", "appid=&lang=ja&units=metric&cnt=8").Return(forecast).Once()
		pre := usecasepresenter.NewWeatherPresenterMock()
		pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Weather: weather, Forecast: forecast}).Return("予報つき").Once()
		assert.Equal(t, "予報つき", NewWeatherInteractor(repo, pre).GetCurrentWeather(new(WeatherInput)))
		repo.AssertExpectations(t)
		pre.AssertExpectations(t)
	})
	t.Run("forecast skipped without current weather", func(t *testing.T) {
		for _, weather := range []*domain.CurrentWeather{nil, {}} {
			repo := NewOpenWeatherMapRepositoryMock()
			repo.On("GetCurrentWeather", "appid=&lang=ja&units=metric").Return(weather).Once()
			repo.On("GetForecast", "appid=&lang=ja&units=metric&cnt=8").Return((*domain.Forecast)(nil)).Maybe()
			pre := usecasepresenter.NewWeatherPresenterMock()
			pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Weather: weather}).Return("unavailable").Once()
			assert.Equal(t, "unavailable", NewWeatherInteractor(repo, pre).GetCurrentWeather(new(WeatherInput)))
			repo.AssertNotCalled(t, "GetForecast", "appid=&lang=ja&units=metric&cnt=8")
		}
	})
}

func TestWeatherInteractor_UsesNameAndCoordinates(t *testing.T) {
	weather := &domain.CurrentWeather{Name: "API name", Weather: []domain.Weather{{Description: "晴れ"}}}
	repo := NewOpenWeatherMapRepositoryMock()
	repo.On("GetCurrentWeather", "lat=34.69&lon=135.50&appid=key&lang=ja&units=metric").Return(weather).Once()
	repo.On("GetForecast", "lat=34.69&lon=135.50&appid=key&lang=ja&units=metric&cnt=8").Return((*domain.Forecast)(nil)).Once()
	pre := usecasepresenter.NewWeatherPresenterMock()
	pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{Name: "大阪府（大阪市）", Weather: []domain.Weather{{Description: "晴れ"}}}}).Return("reply").Once()
	input := &WeatherInput{Appid: "key", Lat: "34.69", Lon: "135.50", Name: "大阪府（大阪市）"}
	assert.Equal(t, "reply", NewWeatherInteractor(repo, pre).GetCurrentWeather(input))
	repo.AssertExpectations(t)
	pre.AssertExpectations(t)
}
