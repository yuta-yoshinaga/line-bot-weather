package controller

import (
	"regexp"
	"strconv"
	"strings"
)

var daysAfterPattern = regexp.MustCompile(`([0-9０-９一二三四五六七八九十]+)日後`)

// findDay は受信文から予報日を読み取る。明日香村は日付として扱わない。
func findDay(text string) (day int, supported bool) {
	intentText := strings.ReplaceAll(text, "明日香", "")
	intentText = strings.ReplaceAll(intentText, "日傘", "")
	for _, word := range []string{"明々後日", "明明後日", "しあさって"} {
		if strings.Contains(intentText, word) {
			return 3, true
		}
	}
	for _, word := range []string{"明後日", "あさって"} {
		if strings.Contains(intentText, word) {
			return 2, true
		}
	}
	for _, word := range []string{"明日", "あした", "あすの"} {
		if strings.Contains(intentText, word) {
			return 1, true
		}
	}
	if match := daysAfterPattern.FindStringSubmatch(intentText); match != nil {
		n, ok := parseDayNumber(match[1])
		if !ok || n > 4 {
			return 0, false
		}
		return n, true
	}
	for _, word := range []string{"再来週", "来週", "週末", "来月"} {
		if strings.Contains(intentText, word) {
			return 0, false
		}
	}
	// 「今」だけでは今日と決めない。「今週の土曜」や「今治」にも含まれる。
	for _, word := range []string{"今日", "きょう"} {
		if strings.Contains(intentText, word) {
			return 0, true
		}
	}
	for _, word := range []string{"月曜", "火曜", "水曜", "木曜", "金曜", "土曜", "日曜"} {
		if strings.Contains(intentText, word) {
			return 0, false
		}
	}
	return 0, true
}

func parseDayNumber(value string) (int, bool) {
	if strings.ContainsAny(value, "一二三四五六七八九十") {
		if value == "十" {
			return 10, true
		}
		if strings.HasPrefix(value, "十") {
			if len([]rune(value)) == 2 {
				return 10 + kanjiDigit([]rune(value)[1]), true
			}
		}
		if strings.HasSuffix(value, "十") && len([]rune(value)) == 2 {
			return kanjiDigit([]rune(value)[0]) * 10, true
		}
		if len([]rune(value)) == 1 {
			return kanjiDigit([]rune(value)[0]), true
		}
		return 0, false
	}
	value = strings.NewReplacer("０", "0", "１", "1", "２", "2", "３", "3", "４", "4", "５", "5", "６", "6", "７", "7", "８", "8", "９", "9").Replace(value)
	n, err := strconv.Atoi(value)
	return n, err == nil
}

func kanjiDigit(r rune) int { return strings.IndexRune("一二三四五六七八九", r)/3 + 1 }
