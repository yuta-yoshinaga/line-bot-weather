package usecase

import (
	"testing"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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

func TestWeatherInteractor_TomorrowFiltersJSTDate(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	for _, hour := range []int{0, 12, 23} {
		now := time.Date(2025, 2, 10, hour, 59, 0, 0, jst)
		if hour == 0 || hour == 12 {
			now = time.Date(2025, 2, 10, hour, 0, 0, 0, jst)
		}
		entries := make([]domain.ForecastEntry, 0, 16)
		for i := 0; i < 16; i++ {
			at := time.Date(2025, 2, 10, 0, 0, 0, 0, jst).Add(time.Duration(i*3) * time.Hour)
			pop, temp := 0.1, 5.0
			if at.Day() != 11 {
				pop, temp = 1, 99
			}
			entries = append(entries, domain.ForecastEntry{Dt: at.Unix(), Main: domain.ForecastMain{Temp: temp}, Pop: pop})
		}
		forecast := &domain.Forecast{List: entries}
		repo := NewOpenWeatherMapRepositoryMock()
		repo.On("GetForecast", "appid=key&lang=ja&units=metric&cnt=16").Return(forecast).Once()
		pre := usecasepresenter.NewWeatherPresenterMock()
		pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Forecast: &domain.Forecast{List: entries[8:]}}).Return("tomorrow").Once()
		interactor := NewWeatherInteractor(repo, pre)
		interactor.now = func() time.Time { return now }
		assert.Equal(t, "tomorrow", interactor.GetCurrentWeather(&WeatherInput{Appid: "key", Name: "大阪", Tomorrow: true}))
		repo.AssertNotCalled(t, "GetCurrentWeather", mock.Anything)
		repo.AssertExpectations(t)
	}
}

func TestWeatherInteractor_TomorrowMissingForecast(t *testing.T) {
	for _, tc := range []struct {
		name     string
		forecast *domain.Forecast
	}{
		{"nil forecast", nil},
		{"no tomorrow entries", &domain.Forecast{List: []domain.ForecastEntry{{Dt: time.Date(2025, 2, 10, 12, 0, 0, 0, time.UTC).Unix()}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOpenWeatherMapRepositoryMock()
			repo.On("GetForecast", "appid=key&lang=ja&units=metric&cnt=16").Return(tc.forecast).Once()
			pre := usecasepresenter.NewWeatherPresenterMock()
			pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Umbrella: true}).Return("unavailable").Once()
			interactor := NewWeatherInteractor(repo, pre)
			interactor.now = func() time.Time { return time.Date(2025, 2, 10, 12, 0, 0, 0, time.UTC) }
			assert.Equal(t, "unavailable", interactor.GetCurrentWeather(&WeatherInput{Appid: "key", Name: "大阪", Tomorrow: true, Umbrella: true}))
			repo.AssertExpectations(t)
			pre.AssertExpectations(t)
		})
	}
}

func TestWeatherInteractor_TomorrowPassesUmbrella(t *testing.T) {
	forecast := &domain.Forecast{List: []domain.ForecastEntry{{Dt: time.Date(2025, 2, 11, 12, 0, 0, 0, jst).Unix()}}}
	repo := NewOpenWeatherMapRepositoryMock()
	repo.On("GetForecast", "appid=key&lang=ja&units=metric&cnt=16").Return(forecast).Once()
	pre := usecasepresenter.NewWeatherPresenterMock()
	pre.On("GetWeatherText", &usecasepresenter.WeatherOutput{Name: "大阪", Tomorrow: true, Umbrella: true, Forecast: forecast}).Return("tomorrow with umbrella").Once()
	interactor := NewWeatherInteractor(repo, pre)
	interactor.now = func() time.Time { return time.Date(2025, 2, 10, 12, 0, 0, 0, time.UTC) }
	assert.Equal(t, "tomorrow with umbrella", interactor.GetCurrentWeather(&WeatherInput{Appid: "key", Name: "大阪", Tomorrow: true, Umbrella: true}))
	repo.AssertExpectations(t)
	pre.AssertExpectations(t)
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
