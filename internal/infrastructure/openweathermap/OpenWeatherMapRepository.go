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

// OpenWeatherMapRepository 天気情報取得リポジトリ
type OpenWeatherMapRepository struct {
	weatherURL string
	client     *http.Client
}

// NewOpenWeatherMapRepository コンストラクタ
func NewOpenWeatherMapRepository(weatherURL string) *OpenWeatherMapRepository {
	openWeatherMapRepository := new(OpenWeatherMapRepository)
	openWeatherMapRepository.weatherURL = weatherURL
	openWeatherMapRepository.client = &http.Client{Timeout: openWeatherMapClientTimeout}
	return openWeatherMapRepository
}

// GetCurrentWeather 天気情報取得メソッド
func (openWeatherMapRepository OpenWeatherMapRepository) GetCurrentWeather(query string) *domain.CurrentWeather {
	currentWeather := new(domain.CurrentWeather)
	resp, err := openWeatherMapRepository.get(query)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	byteArray, _ := io.ReadAll(resp.Body)
	jsonBytes := ([]byte)(byteArray)
	if err := json.Unmarshal(jsonBytes, currentWeather); err != nil {
		fmt.Println("JSON Unmarshal error:", err)
		return nil
	}
	return currentWeather
}

// GetForecast 3時間ごとの天気予報取得メソッド
func (openWeatherMapRepository OpenWeatherMapRepository) GetForecast(query string) *domain.Forecast {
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
	resp, err := openWeatherMapRepository.getFromURL(parsedURL.String(), query)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	byteArray, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(byteArray, forecast); err != nil {
		fmt.Println("JSON Unmarshal error:", err)
		return nil
	}
	return forecast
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
