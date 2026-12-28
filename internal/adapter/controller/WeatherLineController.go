package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/line/line-bot-sdk-go/v8/linebot/webhook"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

const maxCallbackBodyBytes = 1 << 20

const weatherLineUnsupportedDate = "お知らせできるのは、今日から4日後までの天気です。「明日」「明後日」「3日後」のように送ってください。"
const weatherLineHTTPTimeout = 10 * time.Second

// WeatherLineController validates LINE callbacks and sends weather replies asynchronously.
type WeatherLineController struct {
	WeatherController
	ChannelSecret string // LINE channel secret used to validate callback signatures.
	ChannelToken  string // LINE channel access token used to send replies.
	clientOptions []messaging_api.MessagingApiAPIOption
	replyTimeout  time.Duration
	run           func(func()) // 応答後の処理の起動方法。試験では同期実行に差し替える
	pending       *sync.WaitGroup
	now           func() time.Time
}

// NewWeatherLineController creates a LINE controller using the interactor and channel credentials.
func NewWeatherLineController(interactor usecase.WeatherInteractorIF, ChannelSecret string, ChannelToken string) *WeatherLineController {
	weatherController := new(WeatherLineController)
	weatherController.interactor = interactor
	weatherController.ChannelSecret = ChannelSecret
	weatherController.ChannelToken = ChannelToken
	weatherController.replyTimeout = weatherLineHTTPTimeout
	weatherController.run = func(f func()) { go f() }
	weatherController.pending = new(sync.WaitGroup)
	weatherController.now = time.Now
	return weatherController
}

// GetWeatherLine validates a callback and answers 200 before the replies are sent, because LINE
// expects an answer within two seconds. It answers 400 to a bad signature, 413 to a body that is
// too large, and 500 when the channel secret or token is empty.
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

// Wait blocks until the accepted events are processed. It returns the error of ctx if ctx ends first.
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
	if postbackEvent, ok := event.(webhook.PostbackEvent); ok {
		if postbackEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		if postbackEvent.Postback == nil {
			log.Print("LINE postback: unsupported data")
			return
		}
		input, isPlace, valid := parseWeatherPostback(postbackEvent.Postback.Data)
		if !valid {
			log.Print("LINE postback: unsupported data")
			return
		}
		kind := weatherReplyKind(input, isPlace)
		quickReply := weatherQuickReply(input, isPlace)
		report := weatherController.interactor.GetWeatherReport(&input)
		ok := weatherController.replyWeatherReport(bot, postbackEvent.ReplyToken, &input, isPlace, report, quickReply)
		logReply(kind, ok, postbackEvent.DeliveryContext)
		return
	}
	fmt.Println("LINE event:", event.GetType())
	if followEvent, ok := event.(webhook.FollowEvent); ok {
		if followEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		ok := replyText(bot, followEvent.ReplyToken, "友だち追加ありがとうございます。\n"+weatherLineUsageGuidance, guidanceQuickReply())
		logReply("follow", ok, followEvent.DeliveryContext)
		return
	}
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
		cleanText := stripURLs(message.Text)
		selectedPlace, found := findPlaceWithReadings(cleanText)
		if found {
			input.Name = selectedPlace.name
			input.Lat = selectedPlace.lat
			input.Lon = selectedPlace.lon
		}
		if isGroupSource(messageEvent.Source) && (!found || !hasGroupWeatherIntent(cleanText)) {
			return
		}
		now := weatherController.now
		if now == nil {
			now = time.Now
		}
		reply, shouldGetWeather, kind := weatherLineReply(resolveCalendarDays(cleanText, now()), found, input)
		var report *presenter.WeatherReport
		if shouldGetWeather {
			report = weatherController.interactor.GetWeatherReport(input)
			if report != nil {
				reply = report.Text
			}
		}
		var quickReply *messaging_api.QuickReply
		if kind == "guidance" {
			quickReply = guidanceQuickReply()
		} else if shouldGetWeather {
			quickReply = weatherQuickReply(*input, found)
		} else if kind == "unsupported-date" && found {
			quickReply = unsupportedDateQuickReply(*input, found)
		}
		var ok bool
		if shouldGetWeather {
			ok = weatherController.replyWeatherReport(bot, messageEvent.ReplyToken, input, found, report, quickReply)
		} else {
			ok = replyText(bot, messageEvent.ReplyToken, reply, quickReply)
		}
		logReply(kind, ok, messageEvent.DeliveryContext)
	case webhook.LocationMessageContent:
		fmt.Println("LINE message: location")
		if messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		input.Lat = strconv.FormatFloat(message.Latitude, 'f', -1, 64)
		input.Lon = strconv.FormatFloat(message.Longitude, 'f', -1, 64)
		quickReply := locationQuickReply(input.Lat, input.Lon)
		report := weatherController.interactor.GetWeatherReport(input)
		ok := weatherController.replyWeatherReport(bot, messageEvent.ReplyToken, input, false, report, quickReply)
		logReply("location", ok, messageEvent.DeliveryContext)
	case webhook.StickerMessageContent:
		if isGroupSource(messageEvent.Source) || messageEvent.ReplyToken == "00000000000000000000000000000000" {
			return
		}
		ok := replyText(bot, messageEvent.ReplyToken, weatherLineUsageGuidance, guidanceQuickReply())
		logReply("sticker", ok, messageEvent.DeliveryContext)
	}
}

func (weatherController WeatherLineController) replyWeatherReport(bot *messaging_api.MessagingApiAPI, token string, input *usecase.WeatherInput, isPlace bool, report *presenter.WeatherReport, quickReply *messaging_api.QuickReply) bool {
	if input == nil {
		return replyWeather(bot, token, report, quickReply)
	}
	if report == nil || report.Card == nil {
		quickReply = addRetryQuickReply(quickReply, *input, isPlace)
	}
	return replyWeather(bot, token, report, quickReply)
}

func isGroupSource(source webhook.SourceInterface) bool {
	switch source.(type) {
	case webhook.GroupSource, webhook.RoomSource:
		return true
	default:
		return false
	}
}

func hasGroupWeatherIntent(message string) bool {
	message = stripURLs(message)
	if _, found := findPlaceWithReadings(message); !found {
		return false
	}
	intentText := normalizeDayEnglish(removeNonDatePhrases(message))
	if _, kanjiFound := findPlace(message); kanjiFound {
		return groupIntentPattern.MatchString(intentText) || asuPattern.MatchString(intentText)
	}
	return kanaGroupIntentPattern.MatchString(intentText)
}

// groupIntentPattern は、漢字の地名と一緒にあるとき、グループで天気を聞いているとみなす語。
// 「来週大阪行く」「15日先方と」のような雑談に返信しないよう、日の語は findDay より絞る
var groupIntentPattern = regexp.MustCompile(`天気|てんき|傘|予報|よほう|気温|雨|雪|晴れ|降水|今日|きょう(?:[のはも、 \n]|$)|本日|明日|あした|明後日|あさって|日後|日先(?:[^に方生輩着発勝]|$)|\b(?:weather|forecast|umbrella|rain|tenki|today|tomorrow)\b`)

// kanaGroupIntentPattern は、かなやローマ字の地名のときの語。人名や普通の言葉と重なりやすいので、はっきり天気を聞く語に限る
var kanaGroupIntentPattern = regexp.MustCompile(`天気|てんき|傘|\b(?:weather|forecast|tenki|umbrella|kasa)\b`)

var umbrellaReadingPattern = regexp.MustCompile(`かさ(?:は|が)?(?:いる|要る|いります|必要|ひつよう)`)
var umbrellaEnglishPattern = regexp.MustCompile(`\b(?:umbrella|kasa)\b`)
var (
	weeklyEnglishPattern = regexp.MustCompile(`\bweekly\s+(?:weather|forecast)\b`)
	weekRangePattern     = regexp.MustCompile(`(?:[1１一][ 　]*)?週間`)
	fiveDayRangePattern  = regexp.MustCompile(`(?:5|５|五)[ 　]*日間`)
)

// weekIntent は、5 日間の天気を指す語を探す。
// direct は「週間天気」のように天気そのものを指すとき true。without は、その語を除いた文
func weekIntent(message string) (found, direct bool, without string) {
	text := normalizeDayEnglish(stripURLs(message))
	if loc := weeklyEnglishPattern.FindStringIndex(text); loc != nil {
		return true, true, text[:loc[0]] + text[loc[1]:]
	}
	for _, pattern := range []*regexp.Regexp{weekRangePattern, fiveDayRangePattern} {
		for _, loc := range pattern.FindAllStringIndex(text, -1) {
			before := strings.TrimRight(text[:loc[0]], " 　")
			after := strings.TrimLeft(text[loc[1]:], " 　")
			prev := lastRune(before)
			if pattern == weekRangePattern {
				if strings.ContainsRune("0123456789０１２３４５６７８９一二三四五六七八九十数何第先今来毎", prev) {
					continue
				}
			} else if strings.ContainsRune("0123456789０１２３４５６７８９一二三四五六七八九十", prev) {
				continue
			}
			if strings.HasPrefix(after, "後") || strings.HasPrefix(after, "前") {
				continue
			}
			weather := strings.TrimLeft(after, "の")
			weather = strings.TrimLeft(weather, " 　")
			direct = strings.HasPrefix(weather, "天気") || strings.HasPrefix(weather, "予報")
			return true, direct, text[:loc[0]] + text[loc[1]:]
		}
	}
	return false, false, message
}

// asksUmbrella は、傘が要るかを聞いている文かを返す
func asksUmbrella(message string) bool {
	text := removeNonDatePhrases(message)
	return strings.Contains(text, "傘") || umbrellaReadingPattern.MatchString(text) || umbrellaEnglishPattern.MatchString(normalizeDayEnglish(text))
}

func lastRune(text string) rune {
	r, _ := utf8.DecodeLastRuneInString(text)
	return r
}

func logReply(kind string, ok bool, delivery *webhook.DeliveryContext) {
	log.Printf("LINE reply: kind=%s ok=%t redelivery=%t", kind, ok, delivery != nil && delivery.IsRedelivery)
}

// weatherLineReply は受信文から天気取得の要否と固定返信を決める。
func weatherLineReply(message string, found bool, input *usecase.WeatherInput) (string, bool, string) {
	message = stripURLs(message)
	if !found {
		return weatherLineUsageGuidance, false, "guidance"
	}
	weekFound, weekDirect, withoutWeek := weekIntent(message)
	if weekFound {
		day, supported := findDay(withoutWeek)
		if !supported {
			return weatherLineUnsupportedDate, false, "unsupported-date"
		}
		if weekDirect || (day == 0 && !asksUmbrella(message)) {
			input.Week = true
			input.Day = 0
			input.Umbrella = false
			return "", true, "week"
		}
	}
	day, supported := findDay(message)
	if !supported {
		return weatherLineUnsupportedDate, false, "unsupported-date"
	}
	input.Day = day
	input.Umbrella = asksUmbrella(message)
	kind := "now"
	if input.Day == 1 {
		kind = "tomorrow"
	} else if input.Day >= 2 {
		kind = "day" + strconv.Itoa(input.Day)
	}
	return "", true, kind
}

// replyText は、テキストを返信する
// 失敗したときのログには、LINE の応答本文を丸ごと残さず、状態コードとエラーの説明だけを残す
func replyText(bot *messaging_api.MessagingApiAPI, replyToken string, text string, quickReply *messaging_api.QuickReply) bool {
	res, _, err := bot.ReplyMessageWithHttpInfo(&messaging_api.ReplyMessageRequest{
		ReplyToken: replyToken,
		Messages:   []messaging_api.MessageInterface{&messaging_api.TextMessage{Text: text, QuickReply: quickReply}},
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

func replyWeather(bot *messaging_api.MessagingApiAPI, replyToken string, report *presenter.WeatherReport, quickReply *messaging_api.QuickReply) bool {
	if report == nil {
		report = &presenter.WeatherReport{}
	}
	if report.Card == nil {
		return replyText(bot, replyToken, report.Text, quickReply)
	}
	message := weatherFlexMessage(report)
	message.QuickReply = quickReply
	res, _, err := bot.ReplyMessageWithHttpInfo(&messaging_api.ReplyMessageRequest{ReplyToken: replyToken, Messages: []messaging_api.MessageInterface{message}})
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
	if res.StatusCode == http.StatusBadRequest {
		log.Printf("LINE card rejected: status 400: %s", body.Message)
		return replyText(bot, replyToken, report.Text, quickReply)
	}
	log.Printf("LINE reply failed: status %d: %s", res.StatusCode, body.Message)
	return false
}

func locationQuickReply(lat, lon string) *messaging_api.QuickReply {
	input := usecase.WeatherInput{Lat: lat, Lon: lon, LocalDate: true}
	return weatherQuickReply(input, false)
}

func weatherReplyKind(input usecase.WeatherInput, isPlace bool) string {
	prefix := "location-"
	if isPlace {
		prefix = "place-"
	}
	if input.Week {
		return prefix + "week"
	}
	switch input.Day {
	case 1:
		return prefix + "tomorrow"
	case 2:
		return prefix + "day2"
	case 3:
		return prefix + "day3"
	case 4:
		return prefix + "day4"
	default:
		return prefix + "now"
	}
}

func weatherQuickReply(input usecase.WeatherInput, isPlace bool) *messaging_api.QuickReply {
	items := make([]messaging_api.QuickReplyItem, 0, 5)
	button := func(label, display string, day int, umbrella bool) {
		data := makeLocationPostback(input.Lat, input.Lon, day, umbrella)
		if isPlace {
			data = makePlacePostback(input.Name, day, umbrella)
		}
		items = append(items, messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.PostbackAction{Label: label, Data: data, DisplayText: display}})
	}
	if input.Week {
		for _, day := range []int{0, 1, 2} {
			label, display := dayButtonText(day)
			button(label, display, day, false)
		}
		return &messaging_api.QuickReply{Items: items}
	}
	days := []int{}
	if input.Day <= 2 {
		for _, day := range []int{0, 1, 2} {
			if day != input.Day {
				days = append(days, day)
			}
		}
	} else {
		days = []int{0, 1, 2}
	}
	for _, day := range days {
		label, display := dayButtonText(day)
		button(label, display, day, false)
	}
	if !input.Umbrella {
		display := "傘いる？"
		if input.Day == 1 {
			display = "明日、傘いる？"
		} else if input.Day == 2 {
			display = "明後日、傘いる？"
		} else if input.Day >= 3 {
			display = strconv.Itoa(input.Day) + "日後、傘いる？"
		}
		button("傘いる？", display, input.Day, true)
	}
	data := makeLocationWeekPostback(input.Lat, input.Lon)
	if isPlace {
		data = makePlaceWeekPostback(input.Name)
	}
	items = append(items, messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.PostbackAction{Label: "5日間", Data: data, DisplayText: "5日間の天気"}})
	return &messaging_api.QuickReply{Items: items}
}

func dayButtonText(day int) (string, string) {
	switch day {
	case 0:
		return "今日", "今日の天気"
	case 1:
		return "明日", "明日の天気"
	case 2:
		return "明後日", "明後日の天気"
	default:
		label := strconv.Itoa(day) + "日後"
		return label, label + "の天気"
	}
}

func unsupportedDateQuickReply(input usecase.WeatherInput, isPlace bool) *messaging_api.QuickReply {
	items := make([]messaging_api.QuickReplyItem, 0, 4)
	for day := 0; day <= 2; day++ {
		label, display := dayButtonText(day)
		data := makeLocationPostback(input.Lat, input.Lon, day, false)
		if isPlace {
			data = makePlacePostback(input.Name, day, false)
		}
		items = append(items, messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.PostbackAction{Label: label, Data: data, DisplayText: display}})
	}
	data := makeLocationWeekPostback(input.Lat, input.Lon)
	if isPlace {
		data = makePlaceWeekPostback(input.Name)
	}
	items = append(items, messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.PostbackAction{Label: "5日間", Data: data, DisplayText: "5日間の天気"}})
	return &messaging_api.QuickReply{Items: items}
}

func addRetryQuickReply(quickReply *messaging_api.QuickReply, input usecase.WeatherInput, isPlace bool) *messaging_api.QuickReply {
	data := makeLocationPostback(input.Lat, input.Lon, input.Day, input.Umbrella)
	if input.Week {
		data = makeLocationWeekPostback(input.Lat, input.Lon)
	}
	if isPlace {
		data = makePlacePostback(input.Name, input.Day, input.Umbrella)
		if input.Week {
			data = makePlaceWeekPostback(input.Name)
		}
	}
	items := []messaging_api.QuickReplyItem{{Type: "action", Action: &messaging_api.PostbackAction{Label: "もう一度", Data: data, DisplayText: "もう一度"}}}
	if quickReply != nil {
		items = append(items, quickReply.Items...)
	}
	return &messaging_api.QuickReply{Items: items}
}
