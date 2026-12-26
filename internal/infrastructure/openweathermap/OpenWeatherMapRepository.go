package openweathermap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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
	url := openWeatherMapRepository.weatherURL
	url += "?" + query
	resp, err := openWeatherMapRepository.client.Get(url)
	if err != nil {
		fmt.Println("HTTP GET error:", withoutURL(err))
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	byteArray, _ := io.ReadAll(resp.Body)
	fmt.Println("OpenWeatherMap status:", resp.StatusCode)
	jsonBytes := ([]byte)(byteArray)
	if err := json.Unmarshal(jsonBytes, currentWeather); err != nil {
		fmt.Println("JSON Unmarshal error:", err)
		return nil
	}
	return currentWeather
}

// withoutURL は、APIキーを含むリクエストURLがログに残らないよう、エラーから原因だけを取り出す
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}
