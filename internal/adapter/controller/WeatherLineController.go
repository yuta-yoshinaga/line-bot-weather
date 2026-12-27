package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

const maxCallbackBodyBytes = 1 << 20

const weatherLineUsageGuidance = "地名（例: 大阪、横浜）か位置情報を送ると、その場所の天気をお知らせします。"
const weatherLineUnsupportedDate = "お知らせできるのは、今と明日の天気です。"
const weatherLineHTTPTimeout = 10 * time.Second

// WeatherLineController LINE天気情報取得コントローラ
type WeatherLineController struct {
	WeatherController
	ChannelSecret string
	ChannelToken  string
	clientOptions []messaging_api.MessagingApiAPIOption
	replyTimeout  time.Duration
	run           func(func()) // 応答後の処理の起動方法。試験では同期実行に差し替える
	pending       *sync.WaitGroup
}

// NewWeatherLineController コンストラクタ
func NewWeatherLineController(interactor usecase.WeatherInteractorIF, ChannelSecret string, ChannelToken string) *WeatherLineController {
	weatherController := new(WeatherLineController)
	weatherController.interactor = interactor
	weatherController.ChannelSecret = ChannelSecret
	weatherController.ChannelToken = ChannelToken
	weatherController.replyTimeout = weatherLineHTTPTimeout
	weatherController.run = func(f func()) { go f() }
	weatherController.pending = new(sync.WaitGroup)
	return weatherController
}

// GetWeatherLine 天気情報取得メソッド
func (weatherController WeatherLineController) GetWeatherLine(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCallbackBodyBytes)
	if weatherController.ChannelSecret == "" || weatherController.ChannelToken == "" {
		log.Print("LINE channel secret or token is not set")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	clientOptions := append([]messaging_api.MessagingApiAPIOption{messaging_api.WithHTTPClient(&http.Client{Timeout: weatherController.replyTimeout})}, weatherController.clientOptions...)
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
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}
	// LINE は 2 秒以内の応答を求めるので、天気の取得と返信を待たずに 200 を返す
	weatherController.pending.Add(1)
	weatherController.run(func() {
		defer weatherController.pending.Done()
		weatherController.processEvents(bot, callback.Events)
	})
	w.WriteHeader(http.StatusOK)
}

// Wait は、応答後に実行中のイベント処理が終わるまで待つ。
func (weatherController WeatherLineController) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() { weatherController.pending.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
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
	switch message := messageEvent.Message.(type) {
	case webhook.TextMessageContent:
		fmt.Println("LINE message: text")
		if messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		selectedPlace, found := findPlace(message.Text)
		if found {
			input.Name = selectedPlace.name
			input.Lat = selectedPlace.lat
			input.Lon = selectedPlace.lon
		}
		reply, shouldGetWeather, kind := weatherLineReply(message.Text, found, input)
		if shouldGetWeather {
			reply = weatherController.interactor.GetWeather(input)
		}
		ok := replyText(bot, messageEvent.ReplyToken, reply)
		logReply(kind, ok, messageEvent)
	case webhook.LocationMessageContent:
		fmt.Println("LINE message: location")
		if messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		input.Lat = strconv.FormatFloat(message.Latitude, 'f', -1, 64)
		input.Lon = strconv.FormatFloat(message.Longitude, 'f', -1, 64)
		ok := replyText(bot, messageEvent.ReplyToken, weatherController.interactor.GetWeather(input))
		logReply("location", ok, messageEvent)
	}
}

func logReply(kind string, ok bool, event webhook.MessageEvent) {
	log.Printf("LINE reply: kind=%s ok=%t redelivery=%t", kind, ok, event.DeliveryContext != nil && event.DeliveryContext.IsRedelivery)
}

// weatherLineReply は受信文から天気取得の要否と固定返信を決める。
func weatherLineReply(message string, found bool, input *usecase.WeatherInput) (string, bool, string) {
	if !found {
		return weatherLineUsageGuidance, false, "guidance"
	}
	intentText := strings.ReplaceAll(message, "明日香", "")
	intentText = strings.ReplaceAll(intentText, "日傘", "")
	if strings.Contains(intentText, "明後日") || strings.Contains(intentText, "あさって") || strings.Contains(intentText, "明々後日") || strings.Contains(intentText, "明明後日") {
		return weatherLineUnsupportedDate, false, "unsupported-date"
	}
	input.Day = 0
	if strings.Contains(intentText, "明日") || strings.Contains(intentText, "あした") || strings.Contains(intentText, "あすの") {
		input.Day = 1
	}
	input.Umbrella = strings.Contains(intentText, "傘")
	kind := "now"
	if input.Day == 1 {
		kind = "tomorrow"
	}
	return "", true, kind
}

// replyText は、テキストを返信する
// 失敗したときのログには、LINE の応答本文を丸ごと残さず、状態コードとエラーの説明だけを残す
func replyText(bot *messaging_api.MessagingApiAPI, replyToken string, text string) bool {
	res, _, err := bot.ReplyMessageWithHttpInfo(&messaging_api.ReplyMessageRequest{
		ReplyToken: replyToken,
		Messages:   []messaging_api.MessageInterface{&messaging_api.TextMessage{Text: text}},
	})
	if err == nil {
		return true
	}
	if res == nil {
		log.Print("LINE reply failed: ", err)
		return false
	}
	var body struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	log.Printf("LINE reply failed: status %d: %s", res.StatusCode, body.Message)
	return false
}
