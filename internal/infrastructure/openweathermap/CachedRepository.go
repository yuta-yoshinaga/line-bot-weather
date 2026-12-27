package openweathermap

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

const cachedRepositoryTTL = 5 * time.Minute
const cachedRepositoryMaxEntries = 200

type cacheKey struct {
	kind, lat, lon string
	count          int
}
type cacheEntry struct {
	value            any
	expires, created time.Time
}

// CachedRepository 天気情報を一定時間共有するリポジトリ
// キャッシュした値は複数の返信で共有されるため、利用側は書き換えない。
type CachedRepository struct {
	next    usecase.OpenWeatherMapRepositoryIF
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
	now     func() time.Time
}

// NewCachedRepository キャッシュ付きリポジトリを作成する
func NewCachedRepository(next usecase.OpenWeatherMapRepositoryIF) *CachedRepository {
	return &CachedRepository{next: next, entries: make(map[cacheKey]cacheEntry), now: time.Now}
}

func roundedCoordinate(value string) string {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return value
	}
	return fmt.Sprintf("%.2f", n)
}

func (r *CachedRepository) get(key cacheKey, fetch func() any, cacheable func(any) bool) any {
	now := r.now()
	r.mu.Lock()
	if entry, ok := r.entries[key]; ok && now.Before(entry.expires) {
		r.mu.Unlock()
		return entry.value
	}
	delete(r.entries, key)
	r.mu.Unlock()
	value := fetch()
	if !cacheable(value) {
		return value
	}
	now = r.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, entry := range r.entries {
		if !now.Before(entry.expires) {
			delete(r.entries, k)
		}
	}
	if len(r.entries) >= cachedRepositoryMaxEntries {
		var oldestKey cacheKey
		var oldest time.Time
		first := true
		for k, entry := range r.entries {
			if first || entry.created.Before(oldest) {
				oldestKey, oldest, first = k, entry.created, false
			}
		}
		delete(r.entries, oldestKey)
	}
	r.entries[key] = cacheEntry{value: value, expires: now.Add(cachedRepositoryTTL), created: now}
	return value
}

// GetCurrentWeather 現在の天気を取得する
func (r *CachedRepository) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	lat, lon = roundedCoordinate(lat), roundedCoordinate(lon)
	value := r.get(cacheKey{kind: "current", lat: lat, lon: lon}, func() any { return r.next.GetCurrentWeather(lat, lon) }, func(v any) bool { w, ok := v.(*domain.CurrentWeather); return ok && w != nil && len(w.Weather) > 0 })
	w, _ := value.(*domain.CurrentWeather)
	return w
}

// GetForecast 天気予報を取得する
func (r *CachedRepository) GetForecast(lat, lon string, count int) *domain.Forecast {
	lat, lon = roundedCoordinate(lat), roundedCoordinate(lon)
	value := r.get(cacheKey{kind: "forecast", lat: lat, lon: lon, count: count}, func() any { return r.next.GetForecast(lat, lon, count) }, func(v any) bool { f, ok := v.(*domain.Forecast); return ok && f != nil && len(f.List) > 0 })
	f, _ := value.(*domain.Forecast)
	return f
}
