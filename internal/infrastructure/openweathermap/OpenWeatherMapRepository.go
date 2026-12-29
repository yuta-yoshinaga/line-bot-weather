// Package openweathermap retrieves and caches weather data from OpenWeatherMap.
package openweathermap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/domain"
)

const openWeatherMapClientTimeout = 5 * time.Second

// OpenWeatherMapRepository retrieves current conditions and forecasts from the configured API.
type OpenWeatherMapRepository struct {
	weatherURL string
	appid      string
	client     *http.Client
}

// NewOpenWeatherMapRepository creates a repository using the current-weather URL and the API key.
// The path must end in /weather, because the forecast URL is derived from it.
func NewOpenWeatherMapRepository(weatherURL, appid string) *OpenWeatherMapRepository {
	openWeatherMapRepository := new(OpenWeatherMapRepository)
	openWeatherMapRepository.weatherURL = weatherURL
	openWeatherMapRepository.appid = appid
	openWeatherMapRepository.client = &http.Client{Timeout: openWeatherMapClientTimeout}
	return openWeatherMapRepository
}

// GetCurrentWeather returns current conditions in Celsius for the coordinates, or nil on failure.
func (openWeatherMapRepository OpenWeatherMapRepository) GetCurrentWeather(lat, lon string) *domain.CurrentWeather {
	currentWeather := new(domain.CurrentWeather)
	resp, err := openWeatherMapRepository.get(openWeatherMapRepository.query(lat, lon, 0))
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	byteArray, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("HTTP read error:", withoutURL(err))
		return nil
	}
	if err := json.Unmarshal(byteArray, currentWeather); err != nil {
		fmt.Println("JSON Unmarshal error:", err)
		return nil
	}
	return currentWeather
}

// GetForecast returns up to count three-hour forecast entries in Celsius, or nil on failure.
func (openWeatherMapRepository OpenWeatherMapRepository) GetForecast(lat, lon string, count int) *domain.Forecast {
	parsedURL, err := url.Parse(openWeatherMapRepository.weatherURL)
	if err != nil {
		return nil
	}
	pathParts := strings.Split(strings.TrimSuffix(parsedURL.Path, "/"), "/")
	if len(pathParts) == 0 || pathParts[len(pathParts)-1] != "weather" {
		fmt.Println("Forecast skipped: WEATHER_URL does not end in /weather")
		return nil
	}
	pathParts[len(pathParts)-1] = "forecast"
	parsedURL.Path = strings.Join(pathParts, "/")
	forecast := new(domain.Forecast)
	resp, err := openWeatherMapRepository.getFromURL(parsedURL.String(), openWeatherMapRepository.query(lat, lon, count))
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	byteArray, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("HTTP read error:", withoutURL(err))
		return nil
	}
	if err := json.Unmarshal(byteArray, forecast); err != nil {
		fmt.Println("JSON Unmarshal error:", err)
		return nil
	}
	return forecast
}

func (openWeatherMapRepository OpenWeatherMapRepository) query(lat, lon string, count int) string {
	values := url.Values{}
	if lat != "" {
		values.Set("lat", lat)
	}
	if lon != "" {
		values.Set("lon", lon)
	}
	values.Set("appid", openWeatherMapRepository.appid)
	values.Set("lang", "ja")
	values.Set("units", "metric")
	if count > 0 {
		values.Set("cnt", fmt.Sprint(count))
	}
	return values.Encode()
}

func (openWeatherMapRepository OpenWeatherMapRepository) get(query string) (*http.Response, error) {
	return openWeatherMapRepository.getFromURL(openWeatherMapRepository.weatherURL, query)
}

func (openWeatherMapRepository OpenWeatherMapRepository) getFromURL(baseURL string, query string) (*http.Response, error) {
	requestURL := baseURL + "?" + query
	resp, err := openWeatherMapRepository.client.Get(requestURL)
	if err != nil {
		fmt.Println("HTTP GET error:", withoutURL(err))
		return nil, err
	}
	fmt.Println("OpenWeatherMap status:", resp.StatusCode)
	return resp, nil
}

// withoutURL は、APIキーを含むリクエストURLがログに残らないよう、エラーから原因だけを取り出す
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}
