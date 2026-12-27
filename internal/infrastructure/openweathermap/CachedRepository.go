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

// maxForecastEntries は、無料の予報で取れる件数の上限 (5 日分)。
const maxForecastEntries = 40

type cacheKey struct {
	kind, lat, lon string
}
type cacheEntry struct {
	value            any
	expires, created time.Time
}

// CachedRepository keeps up to 200 successful responses for five minutes and shares them across
// callers, who must not modify them. Coordinates are rounded to two decimal places. Failures and
// empty responses are not cached. It is safe for concurrent use.
type CachedRepository struct {
	next    usecase.OpenWeatherMapRepositoryIF
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
	now     func() time.Time
}

// NewCachedRepository creates a cache wrapper around the supplied repository.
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

// GetCurrentWeather returns the cached or newly fetched current conditions, or nil on failure.
func (r *CachedRepository) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	lat, lon = roundedCoordinate(lat), roundedCoordinate(lon)
	value := r.get(cacheKey{kind: "current", lat: lat, lon: lon}, func() any { return r.next.GetCurrentWeather(lat, lon) }, func(v any) bool { w, ok := v.(*domain.CurrentWeather); return ok && w != nil && len(w.Weather) > 0 })
	w, _ := value.(*domain.CurrentWeather)
	return w
}

// GetForecast returns up to count entries of the cached or newly fetched forecast, or nil on
// failure. It always fetches the full five days, so every count for a place shares one API call.
func (r *CachedRepository) GetForecast(lat, lon string, count int) *domain.Forecast {
	lat, lon = roundedCoordinate(lat), roundedCoordinate(lon)
	value := r.get(cacheKey{kind: "forecast", lat: lat, lon: lon}, func() any { return r.next.GetForecast(lat, lon, maxForecastEntries) }, func(v any) bool { f, ok := v.(*domain.Forecast); return ok && f != nil && len(f.List) > 0 })
	f, _ := value.(*domain.Forecast)
	if f == nil || count <= 0 || len(f.List) <= count {
		return f
	}
	// 使い回す予報を変えないよう、必要な分だけの別の値を返す
	return &domain.Forecast{City: f.City, List: f.List[:count:count]}
}
