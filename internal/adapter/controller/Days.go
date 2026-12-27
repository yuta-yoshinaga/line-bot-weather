package controller

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var daysAfterPattern = regexp.MustCompile(`([0-9０-９一二三四五六七八九十百千]+)[ 　]*日[ 　]*(?:後|先)`)
var unsupportedDayPattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+[ 　]*日`)
var dayContinuationPattern = regexp.MustCompile(`^(?:後|先|間|市|町)`)

// 「あすか」のような語を明日と読まないよう、前後の文字を見る
var asuPattern = regexp.MustCompile(`あす(?:[のはも傘雨晴天、。？?! 　]|$)|(?:^|[、。 　])あす(?:[^かた]|$)`)
var tomorrowPlacePattern = regexp.MustCompile(`明日(香[川取美南芝])`)
var nonDateNames = strings.NewReplacer("千日前", "", "三日月", "", "一日中", "", "あすなろ", "", "べんきょう", "", "とうきょう", "", "きょうと", "")
var dayUmbrellaPattern = regexp.MustCompile(`([明今後本昨土平休祝毎曜0-9０-９一二三四五六七八九十])日傘`)
var unsupportedMonthDayPattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+月[ 　]*[0-9０-９一二三四五六七八九十百千]+日`)
var unsupportedSlashDatePattern = regexp.MustCompile(`[0-9０-９一二三四五六七八九十百千]+/[0-9０-９一二三四五六七八九十百千]+`)
var japaneseDayWords = []string{"明々後日", "明明後日", "しあさって", "明後日", "あさって", "明日", "あした", "あす", "本日", "今日", "きょう", "再来週", "来週", "週末", "土日", "昨日", "おととい", "一昨日", "来月", "来年", "月曜", "火曜", "水曜", "木曜", "金曜", "土曜", "日曜"}
var japaneseDayWordPattern = regexp.MustCompile(japaneseDayWordAlternation())
var sharedDayWordsPattern = regexp.MustCompile(`(?:` + japaneseDayWordPattern.String() + `|[0-9０-９一二三四五六七八九十百千]+[ 　]*日(?:後|先))`)
var englishDayPattern = regexp.MustCompile(`\b(?:day +after +tomorrow|asatte|tomorrow|ashita|today|kyou)\b`)
var englishUnsupportedDayPattern = regexp.MustCompile(`\b(?:yesterday|next +month|weekends?|next +week|(?:mon|tues|wednes|thurs|fri|satur|sun)days?)\b`)
var kyotoDateContinuationPattern = regexp.MustCompile(`^(?:明日|明後日|あした|あす|あさって|[月火水木金土日]曜(?:日)?|[0-9０-９一二三四五六七八九十百千]+(?:日|月))`)

func japaneseDayWordAlternation() string {
	words := make([]string, len(japaneseDayWords))
	for i, word := range japaneseDayWords {
		words[i] = regexp.QuoteMeta(word)
	}
	return strings.Join(words, "|")
}

// findDay は受信文から予報日を読み取る。明日香村は日付として扱わない。
func findDay(text string) (day int, supported bool) {
	text = normalizeDayEnglish(stripURLs(normalizeKyotoDay(text)))
	intentText := removeNonDatePhrases(text)
	englishIndex := -1
	if loc := englishDayPattern.FindStringIndex(text); loc != nil {
		englishIndex = loc[0]
	}
	unsupportedEnglishIndex := -1
	if loc := englishUnsupportedDayPattern.FindStringIndex(text); loc != nil {
		unsupportedEnglishIndex = loc[0]
	}
	if unsupportedEnglishIndex >= 0 && (englishIndex < 0 || unsupportedEnglishIndex < englishIndex) {
		englishIndex = unsupportedEnglishIndex
	}
	japaneseIndex := firstJapaneseDayIndex(removeNonDatePhrases(text))
	if englishIndex >= 0 && japaneseIndex < 0 {
		if englishUnsupportedDayPattern.FindStringIndex(text) != nil && unsupportedEnglishIndex == englishIndex {
			return 0, false
		}
		match := englishDayPattern.FindString(text)
		if strings.HasPrefix(match, "day") || match == "asatte" {
			return 2, true
		}
		if match == "tomorrow" || match == "ashita" {
			return 1, true
		}
		return 0, true
	}
	if match := validDaysAfterMatch(intentText); match != nil {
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

// validDaysAfterMatch は「3日後」「3日先」を返す。「15日先方と」「1日先に着く」のような別の言葉は除く。
func validDaysAfterMatch(text string) []string {
	for _, loc := range daysAfterPattern.FindAllStringSubmatchIndex(text, -1) {
		end := loc[1]
		if strings.HasSuffix(text[loc[0]:loc[1]], "先") && end < len(text) {
			next, _ := utf8.DecodeRuneInString(text[end:])
			if strings.ContainsRune("に方生輩着発勝", next) {
				continue
			}
		}
		return []string{text[loc[0]:loc[1]], text[loc[2]:loc[3]]}
	}
	return nil
}

func firstJapaneseDayIndex(text string) int {
	first := -1
	for _, word := range japaneseDayWords {
		at := strings.Index(text, word)
		if at >= 0 && (first < 0 || at < first) {
			first = at
		}
	}
	if at := daysAfterPattern.FindStringIndex(text); at != nil && (first < 0 || at[0] < first) {
		first = at[0]
	}
	return first
}

// removeNonDatePhrases は、日付や傘と読み違える「明日香」と「日傘」を消す。
// 「千日前」「きょうと」のような地名や「一日中」も消す。「明日香川」は明日の香川、「明日傘」は明日の傘と読む。
func removeNonDatePhrases(text string) string {
	text = normalizeKyotoDay(text)
	text = nonDateNames.Replace(text)
	text = tomorrowPlacePattern.ReplaceAllString(text, "明日、${1}")
	text = strings.ReplaceAll(text, "明日香", "")
	text = dayUmbrellaPattern.ReplaceAllString(text, "${1}日、傘")
	return strings.ReplaceAll(text, "日傘", "")
}

// normalizeKyotoDay は「きょうと明日」のように日の語が続く「きょうと」を、京都ではなく今日と読めるようにする。
func normalizeKyotoDay(text string) string {
	var result strings.Builder
	for {
		at := strings.Index(text, "きょうと")
		if at < 0 {
			result.WriteString(text)
			break
		}
		result.WriteString(text[:at])
		after := text[at+len("きょうと"):]
		if kyotoDateContinuationPattern.MatchString(after) {
			result.WriteString("きょう、")
		} else {
			result.WriteString("きょうと")
		}
		text = after
	}
	return result.String()
}

// normalizeDayEnglish は、英語の日や天気の語を読めるよう、全角の英数字と記号を半角の小文字にそろえる。
func normalizeDayEnglish(text string) string {
	text = strings.NewReplacer("ō", "o", "ū", "u", "Ō", "o", "Ū", "u", "　", " ").Replace(text)
	var b strings.Builder
	for _, r := range text {
		if r >= '！' && r <= '～' {
			r = r - '！' + '!'
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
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
