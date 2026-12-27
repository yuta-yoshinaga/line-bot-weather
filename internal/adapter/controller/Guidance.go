package controller

import "github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"

const weatherLineUsageGuidance = "地名（例: 大阪、横浜）か位置情報を送ると、その場所の天気をお知らせします。\n「明日の大阪」「大阪、傘いる？」のようにも聞けます。"

// guidanceQuickReply は案内から位置情報や例文を送れるボタンを返す。
func guidanceQuickReply() *messaging_api.QuickReply {
	items := []messaging_api.QuickReplyItem{
		{Type: "action", Action: &messaging_api.LocationAction{Label: "位置情報を送る"}},
	}
	for _, text := range []string{"大阪の天気", "明日の大阪", "大阪、傘いる？"} {
		items = append(items, messaging_api.QuickReplyItem{Type: "action", Action: &messaging_api.MessageAction{Label: text, Text: text}})
	}
	return &messaging_api.QuickReply{Items: items}
}
