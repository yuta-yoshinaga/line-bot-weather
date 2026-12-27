package controller

import (
	"strconv"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase"
)

// weatherButtons は、同じ場所の別の天気を聞くボタンの並び。
type weatherButtons []messaging_api.QuickReplyItem

func weatherButton(label, display, data string) messaging_api.QuickReplyItem {
	return messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.PostbackAction{Label: label, Data: data, DisplayText: display}}
}

// dayButtons は、days の日ごとのボタンを作る。
func dayButtons(inputs []usecase.WeatherInput, isPlace bool, days ...int) weatherButtons {
	buttons := make(weatherButtons, 0, len(days)+2)
	for _, day := range days {
		label := dayLabel(day)
		buttons = append(buttons, weatherButton(label, label+"の天気", makePostback(inputs, isPlace, usecase.WeatherInput{Day: day})))
	}
	return buttons
}

func (buttons weatherButtons) withWeek(inputs []usecase.WeatherInput, isPlace bool) weatherButtons {
	return append(buttons, weatherButton("5日間", "5日間の天気", makePostback(inputs, isPlace, usecase.WeatherInput{Week: true})))
}

func (buttons weatherButtons) quickReply() *messaging_api.QuickReply {
	return &messaging_api.QuickReply{Items: buttons}
}

func dayLabel(day int) string {
	switch day {
	case 0:
		return "今日"
	case 1:
		return "明日"
	case 2:
		return "明後日"
	default:
		return strconv.Itoa(day) + "日後"
	}
}

// weatherQuickReply は、天気の返信に付けるボタンを作る。今見ているものは除く。
func weatherQuickReply(inputs []usecase.WeatherInput, isPlace bool) *messaging_api.QuickReply {
	input := inputs[0]
	if input.Week {
		return dayButtons(inputs, isPlace, 0, 1, 2).quickReply()
	}
	days := make([]int, 0, 3)
	for day := range 3 {
		if day != input.Day {
			days = append(days, day)
		}
	}
	buttons := dayButtons(inputs, isPlace, days...)
	if !input.Umbrella {
		display := "傘いる？"
		if input.Day > 0 {
			display = dayLabel(input.Day) + "、" + display
		}
		buttons = append(buttons, weatherButton("傘いる？", display, makePostback(inputs, isPlace, usecase.WeatherInput{Day: input.Day, Umbrella: true})))
	}
	return buttons.withWeek(inputs, isPlace).quickReply()
}

// addRetryQuickReply は、同じ天気をもう一度聞くボタンを先頭に足す。
func addRetryQuickReply(quickReply *messaging_api.QuickReply, inputs []usecase.WeatherInput, isPlace bool) *messaging_api.QuickReply {
	retry := weatherButton("もう一度", "もう一度", makePostback(inputs, isPlace, inputs[0]))
	return &messaging_api.QuickReply{Items: append([]messaging_api.QuickReplyItem{retry}, quickReply.Items...)}
}
