package controller

import (
	"strings"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

const weatherTextColor = "#1F2937"
const weatherMutedColor = "#4B5563"

// weatherFlexMessage は天気カードのデータを LINE の Flex Message に変換する。
func weatherFlexMessage(report *presenter.WeatherReport) *messaging_api.FlexMessage {
	if report == nil || report.Card == nil {
		return nil
	}
	alt := report.Text
	if len([]rune(alt)) > 1500 {
		alt = string([]rune(alt)[:1500])
	}
	card := report.Card
	header := make([]messaging_api.FlexComponentInterface, 0, 2)
	addText := func(dst *[]messaging_api.FlexComponentInterface, value, size string, weight messaging_api.FlexTextWEIGHT, color string) {
		if value == "" {
			return
		}
		*dst = append(*dst, &messaging_api.FlexText{Flex: 0, Text: value, Size: size, Weight: weight, Color: color, Wrap: true, Scaling: true})
	}
	addText(&header, card.Title, "sm", messaging_api.FlexTextWEIGHT_BOLD, weatherTextColor)
	addText(&header, card.Place, "md", messaging_api.FlexTextWEIGHT_BOLD, weatherTextColor)
	if len(header) == 0 {
		addText(&header, "天気", "sm", messaging_api.FlexTextWEIGHT_BOLD, weatherTextColor)
	}
	body := make([]messaging_api.FlexComponentInterface, 0, 8)
	answer := card.Answer
	if answer != "" {
		prefix := map[presenter.UmbrellaAdvice]string{presenter.UmbrellaNeeded: "☔ ", presenter.UmbrellaFolding: "🌂 ", presenter.UmbrellaNotNeeded: "👍 ", presenter.UmbrellaUnknown: "❓ "}[card.Umbrella]
		addText(&body, prefix+answer, "md", messaging_api.FlexTextWEIGHT_BOLD, weatherTextColor)
	}
	condition := ""
	if card.Condition != "" {
		condition = weatherKindEmoji(card.Kind) + card.Condition
	}
	if condition != "" || card.Temp != "" {
		row := make([]messaging_api.FlexComponentInterface, 0, 2)
		if condition != "" {
			row = append(row, &messaging_api.FlexText{Flex: 1, Text: condition, Size: "md", Color: weatherTextColor, Wrap: true, Scaling: true})
		}
		if card.Temp != "" {
			row = append(row, &messaging_api.FlexText{Flex: 0, Text: card.Temp, Size: "xxl", Weight: messaging_api.FlexTextWEIGHT_BOLD, Align: messaging_api.FlexTextALIGN_END, Color: weatherTextColor, Wrap: true, Scaling: true})
		}
		body = append(body, &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "horizontal", Flex: 0, Contents: row})
	}
	if details := cardItemsBox(card.Details); details != nil {
		body = append(body, details)
	}
	if len(card.Forecast) > 0 {
		body = append(body, &messaging_api.FlexSeparator{FlexComponent: messaging_api.FlexComponent{Type: "separator"}, Color: "#D1D5DB"})
		addText(&body, card.ForecastTitle, "sm", "", weatherMutedColor)
		if forecast := cardItemsBox(card.Forecast); forecast != nil {
			body = append(body, forecast)
		}
	}
	if card.Note != "" {
		addText(&body, card.Note, "sm", messaging_api.FlexTextWEIGHT_BOLD, weatherTextColor)
	}
	if len(card.Hours) > 0 {
		body = append(body, &messaging_api.FlexSeparator{FlexComponent: messaging_api.FlexComponent{Type: "separator"}, Color: "#D1D5DB"})
		columns := make([]messaging_api.FlexComponentInterface, 0, len(card.Hours))
		for _, hour := range card.Hours {
			kind := strings.TrimSpace(weatherKindEmoji(hour.Kind))
			if kind == "" {
				kind = "－"
			}
			columns = append(columns, &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "vertical", Flex: 1, Spacing: "xs", Contents: []messaging_api.FlexComponentInterface{
				&messaging_api.FlexText{Flex: 0, Text: hour.Time, Size: "xs", Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherMutedColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 0, Text: kind, Size: "sm", Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherTextColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 0, Text: hour.Temp, Size: "sm", Weight: messaging_api.FlexTextWEIGHT_BOLD, Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherTextColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 0, Text: hour.Pop, Size: "xs", Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherMutedColor, Wrap: true, Scaling: true},
			}})
		}
		body = append(body, &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "horizontal", Flex: 0, Spacing: "xs", Contents: columns})
	}
	if len(card.Days) > 0 {
		body = append(body, weekHeaderBox())
		for _, day := range card.Days {
			kind := strings.TrimSpace(weatherKindEmoji(day.Kind))
			if kind == "" {
				kind = "－"
			}
			body = append(body, &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "horizontal", Flex: 0, Spacing: "xs", Contents: []messaging_api.FlexComponentInterface{
				&messaging_api.FlexText{Flex: 4, Text: day.Date, Size: "sm", Color: weatherTextColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 1, Text: kind, Size: "sm", Color: weatherTextColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 4, Text: day.High + " / " + day.Low, Size: "sm", Weight: messaging_api.FlexTextWEIGHT_BOLD, Color: weatherTextColor, Wrap: true, Scaling: true},
				&messaging_api.FlexText{Flex: 2, Text: day.Pop, Size: "sm", Align: messaging_api.FlexTextALIGN_END, Color: weatherTextColor, Wrap: true, Scaling: true},
			}})
		}
	}
	if len(body) == 0 {
		addText(&body, "天気情報", "md", "", weatherTextColor)
	}
	size := messaging_api.FlexBubbleSIZE_KILO
	if len(card.Days) > 0 || len(card.Hours) > 0 {
		size = messaging_api.FlexBubbleSIZE_MEGA
	}
	bubble := &messaging_api.FlexBubble{FlexContainer: messaging_api.FlexContainer{Type: "bubble"}, Direction: "ltr", Size: size, Header: &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "vertical", Flex: 0, Spacing: "xs", Contents: header, BackgroundColor: weatherHeaderColor(card.Kind)}, Body: &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "vertical", Flex: 0, Spacing: "md", Contents: body, BackgroundColor: "#FFFFFF"}}
	return &messaging_api.FlexMessage{Message: messaging_api.Message{Type: "flex"}, AltText: alt, Contents: bubble}
}

func weekHeaderBox() *messaging_api.FlexBox {
	return &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "horizontal", Flex: 0, Spacing: "xs", Contents: []messaging_api.FlexComponentInterface{
		&messaging_api.FlexText{Flex: 5, Text: "日付", Size: "xs", Color: weatherMutedColor, Wrap: true, Scaling: true},
		&messaging_api.FlexText{Flex: 4, Text: "最高 / 最低", Size: "xs", Color: weatherMutedColor, Align: messaging_api.FlexTextALIGN_CENTER, Wrap: true, Scaling: true},
		&messaging_api.FlexText{Flex: 2, Text: "降水", Size: "xs", Color: weatherMutedColor, Align: messaging_api.FlexTextALIGN_END, Wrap: true, Scaling: true},
	}}
}

func cardItemsBox(items []presenter.CardItem) *messaging_api.FlexBox {
	columns := make([]messaging_api.FlexComponentInterface, 0, len(items))
	for _, item := range items {
		if item.Label == "" && item.Value == "" {
			continue
		}
		contents := make([]messaging_api.FlexComponentInterface, 0, 2)
		if item.Label != "" {
			contents = append(contents, &messaging_api.FlexText{Flex: 0, Text: item.Label, Size: "xs", Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherMutedColor, Wrap: true, Scaling: true})
		}
		if item.Value != "" {
			contents = append(contents, &messaging_api.FlexText{Flex: 0, Text: item.Value, Size: "md", Weight: messaging_api.FlexTextWEIGHT_BOLD, Align: messaging_api.FlexTextALIGN_CENTER, Color: weatherTextColor, Wrap: true, Scaling: true})
		}
		columns = append(columns, &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "vertical", Flex: 1, Spacing: "xs", Contents: contents})
	}
	if len(columns) == 0 {
		return nil
	}
	return &messaging_api.FlexBox{FlexComponent: messaging_api.FlexComponent{Type: "box"}, Layout: "horizontal", Flex: 0, Spacing: "xs", Contents: columns}
}

func weatherKindEmoji(kind presenter.WeatherKind) string {
	return map[presenter.WeatherKind]string{presenter.Thunder: "⛈️ ", presenter.Rain: "🌧️ ", presenter.Snow: "❄️ ", presenter.Fog: "🌫️ ", presenter.Sunny: "☀️ ", presenter.ClearNight: "🌙 ", presenter.PartlyCloudy: "⛅ ", presenter.Cloudy: "☁️ "}[kind]
}

func weatherHeaderColor(kind presenter.WeatherKind) string {
	return map[presenter.WeatherKind]string{presenter.Sunny: "#FFE8B3", presenter.ClearNight: "#D6DBF5", presenter.PartlyCloudy: "#DCEBFA", presenter.Cloudy: "#E3E7EC", presenter.Fog: "#E3E7EC", presenter.Rain: "#C9DDF5", presenter.Thunder: "#C9DDF5", presenter.Snow: "#E4F1FB", presenter.Unknown: "#E3E7EC"}[kind]
}
