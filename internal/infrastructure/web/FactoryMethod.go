package web

import (
	"sync"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/controller"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/adapter/presenter"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/infrastructure/openweathermap"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// FactoryMethod ファクトリーメソッド
type FactoryMethod struct {
	mu sync.Mutex
	// repositories は API 設定ごとに共有するキャッシュ付きリポジトリを保持する。
	repositories map[repositoryConfig]usecase.OpenWeatherMapRepositoryIF
}
type repositoryConfig struct{ appid, url string }

// NewFactoryMethod コンストラクタ
func NewFactoryMethod() *FactoryMethod {
	return &FactoryMethod{
		repositories: make(map[repositoryConfig]usecase.OpenWeatherMapRepositoryIF),
	}
}

func (f *FactoryMethod) repository(appid, url string) usecase.OpenWeatherMapRepositoryIF {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := repositoryConfig{appid: appid, url: url}
	if repo := f.repositories[key]; repo != nil {
		return repo
	}
	repo := openweathermap.NewCachedRepository(openweathermap.NewOpenWeatherMapRepository(url, appid))
	f.repositories[key] = repo
	return repo
}

// GetWeatherController 天気情報取得メソッド
func (f *FactoryMethod) GetWeatherController(appid string, url string) controller.WeatherControllerIF {
	return controller.NewWeatherController(usecase.NewWeatherInteractor(f.repository(appid, url), presenter.NewWeatherPresenter()))
}

// GetWeatherLineController 天気情報取得メソッド
func (f *FactoryMethod) GetWeatherLineController(appid string, url string, channelSecret string, channelToken string) controller.WeatherLineControllerIF {
	return controller.NewWeatherLineController(usecase.NewWeatherInteractor(f.repository(appid, url), presenter.NewWeatherPresenter()), channelSecret, channelToken)
}
