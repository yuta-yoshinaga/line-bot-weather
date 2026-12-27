package usecase

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	usecasepresenter "github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

func TestWeatherInteractor_GetWeather(t *testing.T) {
	weather := &domain.CurrentWeather{Name: "API name", Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}
	forecast := &domain.Forecast{List: []domain.ForecastEntry{{Pop: .2}}}
	for _, tc := range []struct {
		name        string
		input       WeatherInput
		current     *domain.CurrentWeather
		wantOutput  *usecasepresenter.WeatherOutput
		getForecast bool
	}{
		{"current with forecast", WeatherInput{Lat: "34.69", Lon: "135.50"}, weather, &usecasepresenter.WeatherOutput{Weather: weather, Name: "API name", Forecast: forecast}, true},
		{"provided place name", WeatherInput{Name: "大阪府（大阪市）", Lat: "34.69", Lon: "135.50"}, weather, &usecasepresenter.WeatherOutput{Weather: weather, Name: "大阪府（大阪市）", Forecast: forecast}, true},
		{"forecast skipped without current weather", WeatherInput{Lat: "1", Lon: "2"}, nil, &usecasepresenter.WeatherOutput{}, false},
		{"forecast skipped without conditions", WeatherInput{}, &domain.CurrentWeather{}, &usecasepresenter.WeatherOutput{Weather: &domain.CurrentWeather{}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewOpenWeatherMapRepositoryMock()
			repo.On("GetCurrentWeather", tc.input.Lat, tc.input.Lon).Return(tc.current).Once()
			if tc.getForecast {
				repo.On("GetForecast", tc.input.Lat, tc.input.Lon, 8).Return(forecast).Once()
			}
			pre := usecasepresenter.NewWeatherPresenterMock()
			pre.On("GetWeatherReport", tc.wantOutput).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()
			assert.Equal(t, "reply", NewWeatherInteractor(repo, pre).GetWeather(&tc.input))
			repo.AssertExpectations(t)
			pre.AssertExpectations(t)
		})
	}
}

func TestWeatherInteractor_GetWeatherReportReturnsPresenterReport(t *testing.T) {
	repo := NewOpenWeatherMapRepositoryMock()
	pre := usecasepresenter.NewWeatherPresenterMock()
	weather := &domain.CurrentWeather{Weather: []domain.Weather{{Description: "晴れ"}}}
	want := &usecasepresenter.WeatherReport{Text: "report text", Card: &usecasepresenter.WeatherCard{Title: "今の天気"}}
	repo.On("GetCurrentWeather", "1", "2").Return(weather).Once()
	repo.On("GetForecast", "1", "2", 8).Return((*domain.Forecast)(nil)).Once()
	pre.On("GetWeatherReport", mock.AnythingOfType("*presenter.WeatherOutput")).Return(want).Once()
	got := NewWeatherInteractor(repo, pre).GetWeatherReport(&WeatherInput{Lat: "1", Lon: "2"})
	assert.Same(t, want, got)
	repo.AssertExpectations(t)
	pre.AssertExpectations(t)
}

func TestWeatherInteractor_TomorrowFiltersJSTDate(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	for _, hour := range []int{0, 12, 23} {
		now := time.Date(2025, 2, 10, hour, 0, 0, 0, jst)
		if hour == 23 {
			now = time.Date(2025, 2, 10, 23, 59, 0, 0, jst)
		}
		start := time.Date(2025, 2, 10, 3, 0, 0, 0, jst)
		if hour == 12 {
			start = time.Date(2025, 2, 10, 15, 0, 0, 0, jst)
		}
		if hour == 23 {
			start = time.Date(2025, 2, 11, 0, 0, 0, 0, jst)
		}
		entries := make([]domain.ForecastEntry, 16)
		for i := range entries {
			at := start.Add(time.Duration(i) * 3 * time.Hour)
			entries[i] = domain.ForecastEntry{Dt: at.Unix()}
		}
		forecast := &domain.Forecast{List: entries}
		repo := NewOpenWeatherMapRepositoryMock()
		repo.On("GetForecast", "", "", 16).Return(forecast).Once()
		pre := usecasepresenter.NewWeatherPresenterMock()
		filteredEntries := make([]domain.ForecastEntry, 0, 8)
		for _, entry := range entries {
			if time.Unix(entry.Dt, 0).In(jst).Day() == 11 {
				filteredEntries = append(filteredEntries, entry)
			}
		}
		require.Len(t, filteredEntries, 8, "明日の 0 時から 21 時まで")
		filtered := &domain.Forecast{List: filteredEntries}
		pre.On("GetWeatherReport", &usecasepresenter.WeatherOutput{Name: "大阪", Day: 1, Forecast: filtered}).Return(&usecasepresenter.WeatherReport{Text: "tomorrow"}).Once()
		interactor := NewWeatherInteractor(repo, pre)
		interactor.now = func() time.Time { return now }
		assert.Equal(t, "tomorrow", interactor.GetWeather(&WeatherInput{Name: "大阪", Day: 1}))
		repo.AssertNotCalled(t, "GetCurrentWeather", mock.Anything, mock.Anything)
		repo.AssertExpectations(t)
		pre.AssertExpectations(t)
	}
}

func TestWeatherInteractor_TomorrowMissingForecast(t *testing.T) {
	for _, forecast := range []*domain.Forecast{nil, {List: []domain.ForecastEntry{{Dt: time.Date(2025, 2, 10, 12, 0, 0, 0, time.UTC).Unix()}}}} {
		repo := NewOpenWeatherMapRepositoryMock()
		repo.On("GetForecast", "", "", 16).Return(forecast).Once()
		pre := usecasepresenter.NewWeatherPresenterMock()
		pre.On("GetWeatherReport", &usecasepresenter.WeatherOutput{Name: "大阪", Day: 1}).Return(&usecasepresenter.WeatherReport{Text: "unavailable"}).Once()
		interactor := NewWeatherInteractor(repo, pre)
		interactor.now = func() time.Time { return time.Date(2025, 2, 10, 12, 0, 0, 0, time.UTC) }
		assert.Equal(t, "unavailable", interactor.GetWeather(&WeatherInput{Name: "大阪", Day: 1, Umbrella: true}))
		repo.AssertExpectations(t)
		pre.AssertExpectations(t)
	}
}

func TestWeatherInteractor_DayForecastRange(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	for _, day := range []int{1, 2, 3, 4} {
		for _, now := range []time.Time{
			time.Date(2025, 12, 30, 0, 0, 0, 0, jst),
			time.Date(2025, 12, 30, 12, 0, 0, 0, jst),
			time.Date(2025, 12, 30, 23, 59, 0, 0, jst),
		} {
			start := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, jst)
			if now.Hour() == 0 {
				start = time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, jst)
			}
			if now.Hour() == 12 {
				start = time.Date(now.Year(), now.Month(), now.Day(), 15, 0, 0, 0, jst)
			}
			if now.Hour() == 23 {
				start = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, jst)
			}
			entries := make([]domain.ForecastEntry, 8*(day+1))
			for i := range entries {
				entries[i].Dt = start.Add(time.Duration(i) * 3 * time.Hour).Unix()
			}
			filtered := dayForecast(&domain.Forecast{List: entries}, now, day, jst)
			require.Len(t, filtered.List, 8, "day=%d now=%s", day, now)
			wantStart := time.Date(2025, 12, 30+day, 0, 0, 0, 0, jst)
			assert.Equal(t, wantStart, time.Unix(filtered.List[0].Dt, 0).In(jst))

			repo := NewOpenWeatherMapRepositoryMock()
			repo.On("GetForecast", "", "", 8*(day+1)).Return(&domain.Forecast{List: entries}).Once()
			pre := usecasepresenter.NewWeatherPresenterMock()
			pre.On("GetWeatherReport", mock.MatchedBy(func(out *usecasepresenter.WeatherOutput) bool {
				return out.Day == day && out.Forecast != nil && len(out.Forecast.List) == 8
			})).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()
			interactor := NewWeatherInteractor(repo, pre)
			interactor.now = func() time.Time { return now }
			assert.Equal(t, "reply", interactor.GetWeather(&WeatherInput{Day: day}))
			repo.AssertExpectations(t)
			pre.AssertExpectations(t)
		}
	}
}

func TestWeatherInteractor_UmbrellaAdvice(t *testing.T) {
	for _, tc := range []struct {
		name     string
		id       int
		pop      float64
		tomorrow bool
		want     usecasepresenter.UmbrellaAdvice
	}{
		{"29", 800, .29, false, usecasepresenter.UmbrellaNotNeeded}, {"30", 800, .30, false, usecasepresenter.UmbrellaFolding}, {"49", 800, .49, false, usecasepresenter.UmbrellaFolding}, {"50", 800, .50, false, usecasepresenter.UmbrellaNeeded},
		{"199", 199, 0, false, usecasepresenter.UmbrellaNotNeeded}, {"200", 200, 0, false, usecasepresenter.UmbrellaNeeded}, {"699", 699, 0, false, usecasepresenter.UmbrellaNeeded}, {"700", 700, 0, false, usecasepresenter.UmbrellaNotNeeded},
		{"forecast rain", 800, 0, false, usecasepresenter.UmbrellaFolding}, {"no forecast", 800, 0, false, usecasepresenter.UmbrellaUnknown},
		{"tomorrow rain", 800, 0, true, usecasepresenter.UmbrellaFolding}, {"tomorrow 50", 800, .50, true, usecasepresenter.UmbrellaNeeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := &domain.CurrentWeather{Weather: []domain.Weather{{ID: tc.id}}}
			var f *domain.Forecast
			if tc.name != "no forecast" {
				f = &domain.Forecast{List: []domain.ForecastEntry{{Pop: tc.pop}}}
				if tc.tomorrow {
					f.List[0].Dt = time.Date(2025, 2, 11, 12, 0, 0, 0, jst).Unix()
				}
				if tc.name == "forecast rain" || tc.name == "tomorrow rain" {
					f.List[0].Weather = []domain.Weather{{ID: 600}}
				}
			}
			repo := NewOpenWeatherMapRepositoryMock()
			pre := usecasepresenter.NewWeatherPresenterMock()
			var out *usecasepresenter.WeatherOutput
			if tc.tomorrow {
				repo.On("GetForecast", "", "", 16).Return(f).Once()
				out = &usecasepresenter.WeatherOutput{Name: "X", Day: 1, Umbrella: tc.want, Forecast: f}
			} else {
				repo.On("GetCurrentWeather", "", "").Return(current).Once()
				repo.On("GetForecast", "", "", 8).Return(f).Maybe()
				out = &usecasepresenter.WeatherOutput{Weather: current, Name: "X", Forecast: f, Umbrella: tc.want}
			}
			pre.On("GetWeatherReport", out).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()
			in := &WeatherInput{Name: "X", Umbrella: true}
			if tc.tomorrow {
				in.Day = 1
			}
			interactor := NewWeatherInteractor(repo, pre)
			if tc.tomorrow {
				interactor.now = func() time.Time { return time.Date(2025, 2, 10, 12, 0, 0, 0, jst) }
			}
			assert.Equal(t, "reply", interactor.GetWeather(in))
			repo.AssertExpectations(t)
			pre.AssertExpectations(t)
		})
	}
}

func TestWeatherInteractor_DoesNotMutateCurrentWeather(t *testing.T) {
	weather := &domain.CurrentWeather{Name: "API name", Weather: []domain.Weather{{ID: 800, Description: "晴れ"}}}
	before := *weather
	before.Weather = append([]domain.Weather(nil), weather.Weather...)
	repo := NewOpenWeatherMapRepositoryMock()
	repo.On("GetCurrentWeather", "1", "2").Return(weather).Once()
	repo.On("GetForecast", "1", "2", 8).Return((*domain.Forecast)(nil)).Once()
	pre := usecasepresenter.NewWeatherPresenterMock()
	pre.On("GetWeatherReport", mock.AnythingOfType("*presenter.WeatherOutput")).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()
	assert.Equal(t, "reply", NewWeatherInteractor(repo, pre).GetWeather(&WeatherInput{Name: "別名", Lat: "1", Lon: "2"}))
	assert.Equal(t, before, *weather)
}

func TestWeatherInteractor_UmbrellaNeededFromCurrentWeatherWithoutForecast(t *testing.T) {
	current := &domain.CurrentWeather{Weather: []domain.Weather{{ID: 701}, {ID: 500}}}
	repo := NewOpenWeatherMapRepositoryMock()
	repo.On("GetCurrentWeather", "1", "2").Return(current).Once()
	repo.On("GetForecast", "1", "2", 8).Return((*domain.Forecast)(nil)).Once()
	pre := usecasepresenter.NewWeatherPresenterMock()
	pre.On("GetWeatherReport", &usecasepresenter.WeatherOutput{
		Weather: current, Name: "", Forecast: nil, Umbrella: usecasepresenter.UmbrellaNeeded,
	}).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()

	assert.Equal(t, "reply", NewWeatherInteractor(repo, pre).GetWeather(&WeatherInput{Lat: "1", Lon: "2", Umbrella: true}))
	repo.AssertExpectations(t)
	pre.AssertExpectations(t)
}

func TestWeatherInteractor_LocalDateForecastAndNameFallback(t *testing.T) {
	for _, tc := range []struct {
		name      string
		offset    *int
		inputName string
		wantName  string
	}{
		{"Kuala Lumpur", intPointer(28800), "", "予報都市"},
		{"New York", intPointer(-18000), "", "予報都市"},
		{"London", intPointer(0), "", "予報都市"},
		{"timezone missing", nil, "", "予報都市"},
		{"provided name wins", intPointer(28800), "入力された名前", "入力された名前"},
		{"empty names use location label", intPointer(28800), "", "送信された場所"},
	} {
		for _, day := range []int{1, 2} {
			t.Run(tc.name+"/day"+string(rune('0'+day)), func(t *testing.T) {
				jst := time.FixedZone("JST", 9*60*60)
				now := time.Date(2025, 12, 27, 0, 30, 0, 0, jst)
				offset := 0
				if tc.offset != nil {
					offset = *tc.offset
				}
				location := time.FixedZone(tc.name, offset)
				forecast := &domain.Forecast{City: domain.City{Timezone: tc.offset}}
				if tc.name != "empty names use location label" {
					forecast.City.Name = "予報都市"
				}
				start := time.Date(now.In(location).Year(), now.In(location).Month(), now.In(location).Day()+1, 0, 0, 0, 0, location)
				for i := 0; i < 24; i++ {
					forecast.List = append(forecast.List, domain.ForecastEntry{Dt: start.Add(time.Duration(i) * 3 * time.Hour).Unix()})
				}
				repo := NewOpenWeatherMapRepositoryMock()
				repo.On("GetForecast", "", "", 8*(day+1)).Return(forecast).Once()
				pre := usecasepresenter.NewWeatherPresenterMock()
				wantLocation := jst
				if tc.offset != nil {
					wantLocation = location
				}
				pre.On("GetWeatherReport", mock.MatchedBy(func(out *usecasepresenter.WeatherOutput) bool {
					return out.Name == tc.wantName && out.Location != nil && sameLocationOffset(out.Location, wantLocation) && len(out.Forecast.List) == 8 && time.Unix(out.Forecast.List[0].Dt, 0).In(wantLocation).Day() == now.In(wantLocation).Day()+day
				})).Return(&usecasepresenter.WeatherReport{Text: "reply"}).Once()
				interactor := NewWeatherInteractor(repo, pre)
				interactor.now = func() time.Time { return now }
				assert.Equal(t, "reply", interactor.GetWeather(&WeatherInput{Day: day, LocalDate: true, Name: tc.inputName}))
				repo.AssertExpectations(t)
				pre.AssertExpectations(t)
			})
		}
	}
}

func intPointer(value int) *int { return &value }

func sameLocationOffset(a, b *time.Location) bool {
	_, aOffset := time.Unix(0, 0).In(a).Zone()
	_, bOffset := time.Unix(0, 0).In(b).Zone()
	return aOffset == bOffset
}

func TestWeatherInteractorWeekFetchesFortyAndUsesLocalDays(t *testing.T) {
	repo := NewOpenWeatherMapRepositoryMock()
	forecast := &domain.Forecast{}
	repo.On("GetForecast", "1", "2", 40).Return(forecast).Once()
	pre := usecasepresenter.NewWeatherPresenterMock()
	pre.On("GetWeatherReport", mock.MatchedBy(func(out *usecasepresenter.WeatherOutput) bool {
		return out.Weather == nil && out.Forecast == nil && out.Week != nil && len(out.Week) == 0
	})).Return(&usecasepresenter.WeatherReport{Text: "week"}).Once()
	i := NewWeatherInteractor(repo, pre)
	i.now = func() time.Time { return time.Date(2025, 12, 31, 22, 0, 0, 0, time.UTC) }
	assert.Equal(t, "week", i.GetWeather(&WeatherInput{Name: "X", Lat: "1", Lon: "2", Week: true, Umbrella: true}))
	repo.AssertExpectations(t)
	pre.AssertExpectations(t)
}
