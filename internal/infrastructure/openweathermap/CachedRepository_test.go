package openweathermap

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
)

type cachedRepoStub struct {
	mu            sync.Mutex
	currentCalls  int
	forecastCalls int
	lat, lon      string
	current       *domain.CurrentWeather
	nilCurrent    bool
}

func (s *cachedRepoStub) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentCalls++
	s.lat, s.lon = lat, lon
	if s.nilCurrent {
		return nil
	}
	if s.current != nil {
		return s.current
	}
	return &domain.CurrentWeather{Weather: []domain.Weather{{ID: 800}}}
}
func (s *cachedRepoStub) GetForecast(lat, lon string, count int) *domain.Forecast {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forecastCalls++
	s.lat, s.lon = lat, lon
	return &domain.Forecast{List: []domain.ForecastEntry{{}}}
}

func TestCachedRepositoryTTLAndRoundedCoordinates(t *testing.T) {
	stub := &cachedRepoStub{}
	repo := NewCachedRepository(stub)
	now := time.Unix(100, 0)
	repo.now = func() time.Time { return now }
	repo.GetCurrentWeather("34.6901", "135.1234")
	repo.GetCurrentWeather("34.6949", "135.1234")
	assert.True(t, stub.currentCalls == 1 && stub.lat == "34.69" && stub.lon == "135.12")
	now = now.Add(5 * time.Minute)
	repo.GetCurrentWeather("34.6901", "135.1234")
	assert.Equal(t, 2, stub.currentCalls)
}

// placeStub は受け取った場所と件数がわかる値を返す。
type placeStub struct{ calls int }

func (s *placeStub) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	s.calls++
	return &domain.CurrentWeather{Name: lat + "," + lon, Weather: []domain.Weather{{ID: 800}}}
}

func (s *placeStub) GetForecast(lat, lon string, count int) *domain.Forecast {
	s.calls++
	return &domain.Forecast{List: []domain.ForecastEntry{{Weather: []domain.Weather{{Description: fmt.Sprintf("%s,%s,%d", lat, lon, count)}}}}}
}

func TestCachedRepositorySeparatesKeys(t *testing.T) {
	stub := &placeStub{}
	repo := NewCachedRepository(stub)
	places := [][2]string{{"1.00", "2.00"}, {"3.00", "2.00"}, {"1.00", "4.00"}}
	// 2 周目はすべて使い回しになり、それぞれの場所の値が返る。
	for range 2 {
		for _, place := range places {
			assert.Equal(t, place[0]+","+place[1], repo.GetCurrentWeather(place[0], place[1]).Name)
			for _, count := range []int{8, 16} {
				want := fmt.Sprintf("%s,%s,40", place[0], place[1])
				assert.Equal(t, want, repo.GetForecast(place[0], place[1], count).List[0].Weather[0].Description)
			}
		}
		assert.Equal(t, 6, stub.calls)
	}
}

// longForecastStub は、頼まれた件数の予報を返す。
type longForecastStub struct {
	placeStub
	counts []int
}

func (s *longForecastStub) GetForecast(_, _ string, count int) *domain.Forecast {
	s.counts = append(s.counts, count)
	forecast := &domain.Forecast{City: domain.City{Name: "大阪"}}
	for i := range count {
		forecast.List = append(forecast.List, domain.ForecastEntry{Dt: int64(i)})
	}
	return forecast
}

func TestCachedRepositorySharesOneForecastAcrossCounts(t *testing.T) {
	stub := &longForecastStub{}
	repo := NewCachedRepository(stub)
	for _, count := range []int{8, 16, 24, 40, 8} {
		forecast := repo.GetForecast("1", "2", count)
		require.Len(t, forecast.List, count)
		assert.Equal(t, "大阪", forecast.City.Name)
		assert.Equal(t, int64(0), forecast.List[0].Dt)
		assert.Equal(t, int64(count-1), forecast.List[count-1].Dt)
	}
	assert.Equal(t, []int{40}, stub.counts, "天気 API は 1 回だけ、40 件で呼ぶ")

	// 短い予報に足しても、使い回す予報は変わらない
	short := repo.GetForecast("1", "2", 8)
	_ = append(short.List, domain.ForecastEntry{Dt: 999})
	assert.Equal(t, int64(8), repo.GetForecast("1", "2", 16).List[8].Dt)
}

func TestCachedRepositoryDoesNotCacheEmptyForecast(t *testing.T) {
	stub := &emptyForecastStub{}
	repo := NewCachedRepository(stub)
	repo.GetForecast("1", "2", 8)
	repo.GetForecast("1", "2", 8)
	assert.Equal(t, 2, stub.calls)
}

type emptyForecastStub struct{ placeStub }

func (s *emptyForecastStub) GetForecast(_, _ string, _ int) *domain.Forecast {
	s.calls++
	return &domain.Forecast{}
}

func TestCachedRepositoryDoesNotCacheNilOrEmptyCurrentWeather(t *testing.T) {
	stub := &cachedRepoStub{}
	repo := NewCachedRepository(stub)
	empty := &domain.CurrentWeather{}
	stub.current = empty
	repo.GetCurrentWeather("1", "2")
	repo.GetCurrentWeather("1", "2")
	assert.Equal(t, 2, stub.currentCalls)
	stub.current = nil
	stub.nilCurrent = true
	repo.GetCurrentWeather("1", "2")
	repo.GetCurrentWeather("1", "2")
	assert.Equal(t, 4, stub.currentCalls)
}

func TestCachedRepositoryEvictsOldestAndExpiredEntries(t *testing.T) {
	t.Run("evicts only oldest at capacity", func(t *testing.T) {
		stub := &cachedRepoStub{}
		repo := NewCachedRepository(stub)
		now := time.Unix(100, 0)
		repo.now = func() time.Time { return now }
		for i := 0; i < cachedRepositoryMaxEntries; i++ {
			repo.GetCurrentWeather("1", string(rune(i+1000)))
			now = now.Add(time.Second)
		}
		repo.GetCurrentWeather("1", string(rune(1200)))
		assert.Len(t, repo.entries, cachedRepositoryMaxEntries)
		secondCalls := stub.currentCalls
		repo.GetCurrentWeather("1", string(rune(1001)))
		assert.Equal(t, secondCalls, stub.currentCalls, "2 番目の場所はキャッシュに残る")
		repo.GetCurrentWeather("1", string(rune(1000)))
		assert.Equal(t, secondCalls+1, stub.currentCalls, "最初の場所は再取得される")
	})

	t.Run("removes expired entries before evicting live entries", func(t *testing.T) {
		stub := &cachedRepoStub{}
		repo := NewCachedRepository(stub)
		now := time.Unix(100, 0)
		repo.now = func() time.Time { return now }
		for i := 0; i < cachedRepositoryMaxEntries; i++ {
			repo.GetCurrentWeather("1", string(rune(i+1000)))
			now = now.Add(time.Second)
		}
		// 最初の項目だけ期限切れにして、残りは期限内に保つ。
		now = time.Unix(100, 0).Add(cachedRepositoryTTL)
		repo.GetCurrentWeather("1", string(rune(1200)))
		assert.Len(t, repo.entries, cachedRepositoryMaxEntries)
		before := stub.currentCalls
		repo.GetCurrentWeather("1", string(rune(1001)))
		assert.Equal(t, before, stub.currentCalls, "期限内の項目は残る")
	})
}

func TestCachedRepositoryForecastTTLAndNil(t *testing.T) {
	t.Run("forecast is reused through just before expiry", func(t *testing.T) {
		stub := &cachedRepoStub{}
		repo := NewCachedRepository(stub)
		now := time.Unix(100, 0)
		repo.now = func() time.Time { return now }
		first := repo.GetForecast("1", "2", 8)
		now = now.Add(cachedRepositoryTTL - time.Nanosecond)
		second := repo.GetForecast("1", "2", 8)
		require.Same(t, first, second)
		assert.Equal(t, 1, stub.forecastCalls)
	})

	t.Run("nil forecast is not cached", func(t *testing.T) {
		stub := &cachedRepoStub{nilCurrent: true}
		// 予報の返却値を切り替えるスタブを使う。
		repo := NewCachedRepository(forecastResultStub{cachedRepoStub: stub, nilForecast: true})
		assert.Nil(t, repo.GetForecast("1", "2", 8))
		assert.Nil(t, repo.GetForecast("1", "2", 8))
		assert.Equal(t, 2, stub.forecastCalls)
	})
}

type forecastResultStub struct {
	*cachedRepoStub
	nilForecast bool
}

func (s forecastResultStub) GetForecast(lat, lon string, count int) *domain.Forecast {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forecastCalls++
	if s.nilForecast {
		return nil
	}
	return &domain.Forecast{List: []domain.ForecastEntry{{}}}
}

func TestCachedRepositoryPassesUnparseableCoordinatesUnchanged(t *testing.T) {
	stub := &cachedRepoStub{}
	repo := NewCachedRepository(stub)
	repo.GetCurrentWeather("north", "east")
	assert.True(t, stub.lat == "north" && stub.lon == "east")
}

func TestCachedRepositoryConcurrentCurrentAndForecast(t *testing.T) {
	stub := &cachedRepoStub{}
	repo := NewCachedRepository(stub)
	var wg sync.WaitGroup
	errors := make(chan string, 200)
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			location := "same"
			if i%2 != 0 {
				location = "different"
			}
			current := repo.GetCurrentWeather(location, "2")
			forecast := repo.GetForecast(location, "2", 8)
			if current == nil || forecast == nil {
				errors <- "missing weather result"
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		assert.Empty(t, err)
	}
}
