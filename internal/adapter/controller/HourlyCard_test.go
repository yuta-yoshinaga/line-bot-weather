package controller

import (
	"encoding/json"
	"testing"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/usecase/presenter"
)

// columnTexts は、横並びの箱から、列ごとの文字を取り出す。
func columnTexts(t *testing.T, component messaging_api.FlexComponentInterface) [][]string {
	t.Helper()
	box, ok := component.(*messaging_api.FlexBox)
	if !ok || box.Layout != "horizontal" {
		return nil
	}
	var columns [][]string
	for _, content := range box.Contents {
		column, ok := content.(*messaging_api.FlexBox)
		if !ok {
			return nil
		}
		var texts []string
		for _, item := range column.Contents {
			text, ok := item.(*messaging_api.FlexText)
			require.True(t, ok)
			texts = append(texts, text.Text)
		}
		columns = append(columns, texts)
	}
	return columns
}

func TestWeatherCardShowsHoursAndNote(t *testing.T) {
	card := &presenter.WeatherCard{
		Title: "今の天気", Place: "大阪", Kind: presenter.Sunny, Condition: "晴れ", Temp: "9°", Note: "18時ごろから雨の見込みです。",
		Forecast: []presenter.CardItem{{Label: "最高", Value: "9°"}},
		Hours:    []presenter.HourForecast{{Time: "15時", Kind: presenter.Sunny, Temp: "9°", Pop: "0%"}, {Time: "18時", Kind: presenter.Rain, Temp: "7°", Pop: "60%"}, {Time: "21時", Temp: "-1°", Pop: "100%"}},
	}
	message := weatherFlexMessage(&presenter.WeatherReport{Text: "返信", Card: card})
	encoded, err := json.Marshal(message)
	require.NoError(t, err)
	var raw map[string]any
	require.NoError(t, json.Unmarshal(encoded, &raw))
	validateFlexJSON(t, raw)

	bubble, ok := message.Contents.(*messaging_api.FlexBubble)
	require.True(t, ok)
	assert.Equal(t, messaging_api.FlexBubbleSIZE_MEGA, bubble.Size)
	noteAt, hoursAt := -1, -1
	for i, component := range bubble.Body.Contents {
		if text, ok := component.(*messaging_api.FlexText); ok && text.Text == card.Note {
			noteAt = i
		}
		if columns := columnTexts(t, component); len(columns) == 3 {
			hoursAt = i
			assert.Equal(t, [][]string{{"15時", "☀️", "9°", "0%"}, {"18時", "🌧️", "7°", "60%"}, {"21時", "－", "-1°", "100%"}}, columns)
		}
	}
	require.GreaterOrEqual(t, noteAt, 0, "雨の時刻がカードにない")
	assert.Greater(t, hoursAt, noteAt, "時間帯の表は、雨の時刻の後に置く")
}

func TestWeatherCardWithoutHoursKeepsItsSize(t *testing.T) {
	message := weatherFlexMessage(&presenter.WeatherReport{Text: "返信", Card: &presenter.WeatherCard{Title: "今の天気", Place: "大阪", Condition: "晴れ"}})
	bubble, ok := message.Contents.(*messaging_api.FlexBubble)
	require.True(t, ok)
	assert.Equal(t, messaging_api.FlexBubbleSIZE_KILO, bubble.Size)
}
