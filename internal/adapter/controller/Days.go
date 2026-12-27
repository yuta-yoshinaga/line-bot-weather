package controller

import (
	"regexp"
	"strconv"
	"strings"
)

var daysAfterPattern = regexp.MustCompile(`([0-9０-９一二三四五六七八九十百千]+)[ 　]*日[ 　]*(?:後|先)`)
var unsupportedDayPattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+[ 　]*日`)
var dayContinuationPattern = regexp.MustCompile(`^(?:後|先|間|市|町)`)

// 「あすか」のような語を明日と読まないよう、前後の文字を見る
var asuPattern = regexp.MustCompile(`あす(?:[のはも傘雨晴天、。？?! 　]|$)|(?:^|[、。 　])あす(?:[^かた]|$)`)
var tomorrowPlacePattern = regexp.MustCompile(`明日(香[川取美南芝])`)
var nonDateNames = strings.NewReplacer("千日前", "", "三日月", "", "一日中", "", "とうきょう", "", "きょうと", "")
var dayUmbrellaPattern = regexp.MustCompile(`([明今後本昨土平休祝毎曜0-9０-９一二三四五六七八九十])日傘`)
var unsupportedMonthDayPattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+月[ 　]*[0-9０-９一二三四五六七八九十百千]+日`)
var unsupportedSlashDatePattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+/[0-9０-９一二三四五六七八九十百千]+`)

// findDay は受信文から予報日を読み取る。明日香村は日付として扱わない。
func findDay(text string) (day int, supported bool) {
	intentText := removeNonDatePhrases(text)
	if match := daysAfterPattern.FindStringSubmatch(intentText); match != nil {
		n, ok := parseDayNumber(match[1])
		if !ok || n > 4 {
			return 0, false
		}
		return n, true
	}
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
	if strings.Contains(intentText, "明日") || strings.Contains(intentText, "あした") || asuPattern.MatchString(intentText) {
		return 1, true
	}
	for _, word := range []string{"再来週", "来週", "週末", "来月", "来年", "週間", "土日"} {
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
	if unsupportedMonthDayPattern.MatchString(intentText) || unsupportedSlashDatePattern.MatchString(intentText) || containsUnsupportedDay(intentText) {
		return 0, false
	}
	for _, word := range []string{"昨日", "おととい", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜", "日曜"} {
		if strings.Contains(intentText, word) {
			return 0, false
		}
	}
	return 0, true
}

// removeNonDatePhrases は、日付や傘と読み違える「明日香」と「日傘」を消す。
// 「千日前」「きょうと」のような地名や「一日中」も消す。「明日香川」は明日の香川、「明日傘」は明日の傘と読む。
func removeNonDatePhrases(text string) string {
	text = nonDateNames.Replace(text)
	text = tomorrowPlacePattern.ReplaceAllString(text, "明日、${1}")
	text = strings.ReplaceAll(text, "明日香", "")
	text = dayUmbrellaPattern.ReplaceAllString(text, "${1}日、傘")
	return strings.ReplaceAll(text, "日傘", "")
}

// containsUnsupportedDay は「30日」のような日付があるかを返す。「四日市」「十日町」のような地名は数えない。
func containsUnsupportedDay(text string) bool {
	for _, match := range unsupportedDayPattern.FindAllStringIndex(text, -1) {
		remainder := strings.TrimLeft(text[match[1]:], " 　")
		if !dayContinuationPattern.MatchString(remainder) {
			return true
		}
	}
	return false
}

func parseDayNumber(value string) (int, bool) {
	if strings.ContainsAny(value, "一二三四五六七八九十百千") {
		if strings.ContainsAny(value, "百千") {
			return 100, true
		}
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
