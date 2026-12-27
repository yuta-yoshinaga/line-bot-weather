package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

const weatherLineUsageGuidance = "都道府県名（例: 大阪）か位置情報を送ると、その場所の天気をお知らせします。"
const weatherLineHTTPTimeout = 10 * time.Second

// WeatherLineController LINE天気情報取得コントローラ
type WeatherLineController struct {
	WeatherController
	ChannelSecret string
	ChannelToken  string
	clientOptions []messaging_api.MessagingApiAPIOption
	run           func(func()) // 応答後の処理の起動方法。試験では同期実行に差し替える
}

// NewWeatherLineController コンストラクタ
func NewWeatherLineController(interactor usecase.WeatherInteractorIF, Appid string, ChannelSecret string, ChannelToken string) *WeatherLineController {
	weatherController := new(WeatherLineController)
	weatherController.interactor = interactor
	weatherController.Appid = Appid
	weatherController.ChannelSecret = ChannelSecret
	weatherController.ChannelToken = ChannelToken
	weatherController.run = func(f func()) { go f() }
	return weatherController
}

// GetWeatherLine 天気情報取得メソッド
func (weatherController WeatherLineController) GetWeatherLine(w http.ResponseWriter, r *http.Request) {
	if weatherController.ChannelSecret == "" || weatherController.ChannelToken == "" {
		log.Print("LINE channel secret or token is not set")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	clientOptions := append([]messaging_api.MessagingApiAPIOption{messaging_api.WithHTTPClient(&http.Client{Timeout: weatherLineHTTPTimeout})}, weatherController.clientOptions...)
	bot, err := messaging_api.NewMessagingApiAPI(weatherController.ChannelToken, clientOptions...)
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	callback, err := webhook.ParseRequest(weatherController.ChannelSecret, r)
	if err != nil {
		if errors.Is(err, webhook.ErrInvalidSignature) {
			w.WriteHeader(http.StatusBadRequest)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}
	// LINE は 2 秒以内の応答を求めるので、天気の取得と返信を待たずに 200 を返す
	weatherController.run(func() {
		weatherController.processEvents(bot, callback.Events)
	})
	w.WriteHeader(http.StatusOK)
}

// processEvents は、イベントを届いた順に処理する
func (weatherController WeatherLineController) processEvents(bot *messaging_api.MessagingApiAPI, events []webhook.EventInterface) {
	for _, event := range events {
		weatherController.processEvent(bot, event)
	}
}

// processEvent は、イベントを 1 件処理する
// net/http の外で動くので、panic でサーバーごと落ちないようここで受け止める。内容はログに残さない
func (weatherController WeatherLineController) processEvent(bot *messaging_api.MessagingApiAPI, event webhook.EventInterface) {
	defer func() {
		if recover() != nil {
			log.Print("LINE event processing panicked")
		}
	}()
	fmt.Println("LINE event:", event.GetType())
	messageEvent, ok := event.(webhook.MessageEvent)
	if !ok {
		return
	}
	input := new(usecase.WeatherInput)
	input.Appid = weatherController.Appid
	switch message := messageEvent.Message.(type) {
	case webhook.TextMessageContent:
		fmt.Println("LINE message: text")
		if messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		input.City = getCityNameASCII(message.Text)
		reply := weatherLineUsageGuidance
		if input.City != "" {
			reply = weatherController.interactor.GetCurrentWeather(input)
		}
		replyText(bot, messageEvent.ReplyToken, reply)
	case webhook.LocationMessageContent:
		fmt.Println("LINE message: location")
		if messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		input.Lat = strconv.FormatFloat(message.Latitude, 'f', -1, 64)
		input.Lon = strconv.FormatFloat(message.Longitude, 'f', -1, 64)
		replyText(bot, messageEvent.ReplyToken, weatherController.interactor.GetCurrentWeather(input))
	}
}

// replyText は、テキストを返信する
// 失敗したときのログには、LINE の応答本文を丸ごと残さず、状態コードとエラーの説明だけを残す
func replyText(bot *messaging_api.MessagingApiAPI, replyToken string, text string) {
	res, _, err := bot.ReplyMessageWithHttpInfo(&messaging_api.ReplyMessageRequest{
		ReplyToken: replyToken,
		Messages:   []messaging_api.MessageInterface{&messaging_api.TextMessage{Text: text}},
	})
	if err == nil {
		return
	}
	if res == nil {
		log.Print("LINE reply failed: ", err)
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	log.Printf("LINE reply failed: status %d: %s", res.StatusCode, body.Message)
}

func getCityNameASCII(text string) string {
	res := ""
	if strings.HasPrefix(text, "北海道") {
		res = "hokkaido,JP"
	} else if strings.HasPrefix(text, "青森") {
		res = "aomori,JP"
	} else if strings.HasPrefix(text, "岩手") {
		res = "iwate,JP"
	} else if strings.HasPrefix(text, "宮城") {
		res = "miyagi,JP"
	} else if strings.HasPrefix(text, "秋田") {
		res = "akita,JP"
	} else if strings.HasPrefix(text, "山形") {
		res = "yamagata,JP"
	} else if strings.HasPrefix(text, "福島") {
		res = "fukushima,JP"
	} else if strings.HasPrefix(text, "茨城") {
		res = "ibaraki,JP"
	} else if strings.HasPrefix(text, "栃木") {
		res = "tochigi,JP"
	} else if strings.HasPrefix(text, "群馬") {
		res = "gunma,JP"
	} else if strings.HasPrefix(text, "埼玉") {
		res = "saitama,JP"
	} else if strings.HasPrefix(text, "千葉") {
		res = "chiba,JP"
	} else if strings.HasPrefix(text, "東京") {
		res = "tokyo,JP"
	} else if strings.HasPrefix(text, "神奈川") {
		res = "kanagawa,JP"
	} else if strings.HasPrefix(text, "新潟") {
		res = "niigata,JP"
	} else if strings.HasPrefix(text, "富山") {
		res = "toyama,JP"
	} else if strings.HasPrefix(text, "石川") {
		res = "ishikawa,JP"
	} else if strings.HasPrefix(text, "福井") {
		res = "fukui,JP"
	} else if strings.HasPrefix(text, "山梨") {
		res = "yamanashi,JP"
	} else if strings.HasPrefix(text, "長野") {
		res = "nagano,JP"
	} else if strings.HasPrefix(text, "岐阜") {
		res = "gifu,JP"
	} else if strings.HasPrefix(text, "静岡") {
		res = "shizuoka,JP"
	} else if strings.HasPrefix(text, "愛知") {
		res = "aichi,JP"
	} else if strings.HasPrefix(text, "三重") {
		res = "mie,JP"
	} else if strings.HasPrefix(text, "滋賀") {
		res = "shiga,JP"
	} else if strings.HasPrefix(text, "京都") {
		res = "kyoto,JP"
	} else if strings.HasPrefix(text, "大阪") {
		res = "osaka,JP"
	} else if strings.HasPrefix(text, "兵庫") {
		res = "hyogo,JP"
	} else if strings.HasPrefix(text, "奈良") {
		res = "nara,JP"
	} else if strings.HasPrefix(text, "和歌山") {
		res = "wakayama,JP"
	} else if strings.HasPrefix(text, "鳥取") {
		res = "tottori,JP"
	} else if strings.HasPrefix(text, "島根") {
		res = "shimane,JP"
	} else if strings.HasPrefix(text, "岡山") {
		res = "okayama,JP"
	} else if strings.HasPrefix(text, "広島") {
		res = "hiroshima,JP"
	} else if strings.HasPrefix(text, "山口") {
		res = "yamaguchi,JP"
	} else if strings.HasPrefix(text, "徳島") {
		res = "tokushima,JP"
	} else if strings.HasPrefix(text, "香川") {
		res = "kagawa,JP"
	} else if strings.HasPrefix(text, "愛媛") {
		res = "ehime,JP"
	} else if strings.HasPrefix(text, "高知") {
		res = "kochi,JP"
	} else if strings.HasPrefix(text, "福岡") {
		res = "fukuoka,JP"
	} else if strings.HasPrefix(text, "佐賀") {
		res = "saga,JP"
	} else if strings.HasPrefix(text, "長崎") {
		res = "nagasaki,JP"
	} else if strings.HasPrefix(text, "熊本") {
		res = "kumamoto,JP"
	} else if strings.HasPrefix(text, "大分") {
		res = "oita,JP"
	} else if strings.HasPrefix(text, "宮崎") {
		res = "miyazaki,JP"
	} else if strings.HasPrefix(text, "鹿児島") {
		res = "kagoshima,JP"
	} else if strings.HasPrefix(text, "沖縄") {
		res = "okinawa,JP"
	}
	return res
}
