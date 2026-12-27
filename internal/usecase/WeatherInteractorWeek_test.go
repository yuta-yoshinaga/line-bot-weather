package usecase

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

func TestWeatherInteractor_WeekDays(t *testing.T) {
	newYork := -5 * 60 * 60
	for _, tc := range []struct {
		name      string
		now       time.Time
		localDate bool
		want      []string // 日ごとの最初の予報の日付
		counts    []int
	}{
		{"朝", time.Date(2026, 12, 28, 6, 30, 0, 0, jst), false, []string{"12/28", "12/29", "12/30", "12/31", "1/1"}, []int{5, 8, 8, 8, 8}},
		{"0時すぎ", time.Date(2026, 12, 28, 0, 10, 0, 0, jst), false, []string{"12/28", "12/29", "12/30", "12/31", "1/1"}, []int{7, 8, 8, 8, 8}},
		{"21時すぎは明日から5日分", time.Date(2026, 12, 28, 21, 30, 0, 0, jst), false, []string{"12/29", "12/30", "12/31", "1/1", "1/2"}, []int{8, 8, 8, 8, 8}},
		{"現地の日付", time.Date(2026, 12, 28, 9, 30, 0, 0, jst), true, []string{"12/27", "12/28", "12/29", "12/30", "12/31"}, []int{1, 8, 8, 8, 8}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forecast := &domain.Forecast{}
			forecast.City.Timezone = &newYork
			first := tc.now.UTC().Truncate(3 * time.Hour).Add(3 * time.Hour)
			for i := 0; i < 40; i++ {
				forecast.List = append(forecast.List, domain.ForecastEntry{Dt: first.Add(time.Duration(i) * 3 * time.Hour).Unix()})
			}
			repo := NewOpenWeatherMapRepositoryMock()
			repo.On("GetForecast", "1", "2", 40).Return(forecast).Once()
			var output presenter.WeatherOutput
			pre := presenter.NewWeatherPresenterMock()
			pre.On("GetWeatherReport", mock.Anything).Run(func(args mock.Arguments) { output = *args.Get(0).(*presenter.WeatherOutput) }).Return(&presenter.WeatherReport{}).Once()
			interactor := NewWeatherInteractor(repo, pre)
			interactor.now = func() time.Time { return tc.now }
			interactor.GetWeatherReport(&WeatherInput{Name: "大阪", Lat: "1", Lon: "2", Week: true, LocalDate: tc.localDate})
			require.Len(t, output.Week, 5)
			assert.Equal(t, tc.name != "21時すぎは明日から5日分", output.WeekFromToday)
			assert.Equal(t, "大阪", output.Name)
			for i, day := range output.Week {
				require.NotNil(t, day)
				require.Len(t, day.List, tc.counts[i], tc.want[i])
				assert.Equal(t, tc.want[i], time.Unix(day.List[0].Dt, 0).In(output.Location).Format("1/2"))
			}
			repo.AssertExpectations(t)
			repo.AssertNotCalled(t, "GetCurrentWeather", mock.Anything, mock.Anything)
		})
	}
}

func TestWeatherInteractor_WeekPlaceName(t *testing.T) {
	for _, tc := range []struct {
		city string
		want string
	}{{"横浜市", "横浜市"}, {"", "送信された場所"}} {
		repo := NewOpenWeatherMapRepositoryMock()
		forecast := &domain.Forecast{}
		forecast.City.Name = tc.city
		repo.On("GetForecast", "1", "2", 40).Return(forecast).Once()
		var output presenter.WeatherOutput
		pre := presenter.NewWeatherPresenterMock()
		pre.On("GetWeatherReport", mock.Anything).Run(func(args mock.Arguments) { output = *args.Get(0).(*presenter.WeatherOutput) }).Return(&presenter.WeatherReport{}).Once()
		NewWeatherInteractor(repo, pre).GetWeatherReport(&WeatherInput{Lat: "1", Lon: "2", Week: true})
		assert.Equal(t, tc.want, output.Name)
		assert.NotNil(t, output.Week, "予報がなくても 5 日間の返信として扱う")
		assert.Empty(t, output.Week)
	}
}
