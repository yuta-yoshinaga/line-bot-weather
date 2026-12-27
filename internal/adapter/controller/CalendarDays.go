package controller

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// lastForecastDay は、予報で答えられる最後の日 (今日から数えた日数)。
const lastForecastDay = 4

var calendarZone = time.FixedZone("JST", 9*60*60)

var (
	// 「今日」や「明日」があるときは、一緒に書かれた曜日や日付より優先する
	relativeDayPattern = regexp.MustCompile(`今日|きょう|本日|明日|あした|明後日|あさって|昨日|おととい|\b(?:today|kyou|tomorrow|ashita|asatte|yesterday)\b`)
	// ほかの月や週を指す文と、期間や繰り返しを指す文は、曜日や日付だけでは決められない
	otherCalendarPattern = regexp.MustCompile(`週間|日間|先月|来月|去年|昨年|来年|毎日|毎週|毎月|先週|再来週|来週(?:の)? *(?:週末|末|土日)|\b(?:next|last|every)\b`)

	slashDatePattern     = regexp.MustCompile(`(?:\b([0-9]{4})/)?\b([0-9]{1,2})/([0-9]{1,2})\b`)
	monthDayPattern      = regexp.MustCompile(`(?:([0-9]{4})年 *)?([0-9]{1,2}|[一二三四五六七八九十]{1,3})月 *([0-9]{1,2}|[一二三四五六七八九十]{1,3})日`)
	dateWeekdayPattern   = regexp.MustCompile(`^ *(?:\([月火水木金土日](?:曜日?)?\)|[月火水木金土日]曜日?)`)
	weekdayPattern       = regexp.MustCompile(`(?:(今週|来週)の? *)?([月火水木金土日])曜日?`)
	englishWeekday       = regexp.MustCompile(`\b(?:(this) +)?(mon|tues|wednes|thurs|fri|satur|sun)days?\b`)
	weekendPattern       = regexp.MustCompile(`今?週末|土日|\b(?:this +)?weekends?\b`)
	yearEndHolidays      = regexp.MustCompile(`年末年始`)
	yearEndPattern       = regexp.MustCompile(`年末`)
	newYearPattern       = regexp.MustCompile(`お?正月|年始|三が日`)
	calendarEventPattern = regexp.MustCompile(`クリスマスイ[ブヴ]|クリスマス|大晦日|おおみそか|元日|元旦`)
)

var calendarEvents = map[string][2]int{
	"クリスマスイブ": {12, 24}, "クリスマスイヴ": {12, 24}, "クリスマス": {12, 25}, "大晦日": {12, 31}, "おおみそか": {12, 31}, "元日": {1, 1}, "元旦": {1, 1},
}

var weekdayIndex = map[string]int{
	"月": 0, "火": 1, "水": 2, "木": 3, "金": 4, "土": 5, "日": 6,
	"mon": 0, "tues": 1, "wednes": 2, "thurs": 3, "fri": 4, "satur": 5, "sun": 6,
}

// resolveCalendarDays は、曜日・日付・行事の語を、findDay と weekIntent が読める「3日後」「5日間の天気」などに書き換える。
// 当てはまる語がなければ、文をそのまま返す。
func resolveCalendarDays(text string, now time.Time) string {
	message := removeNonDatePhrases(normalizeDayEnglish(text))
	if relativeDayPattern.MatchString(message) || asuPattern.MatchString(message) || validDaysAfterMatch(message) != nil || otherCalendarPattern.MatchString(message) {
		return text
	}
	now = now.In(calendarZone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, calendarZone)
	// 具体的な語から順に探す。「週末の土曜」は土曜と読む
	for _, find := range []func(string, time.Time) (from, to int, word string){findCalendarDate, findCalendarEvent, findCalendarWeekday, findCalendarPeriod} {
		if from, to, word := find(message, today); word != "" {
			return message[:from] + word + "、" + message[to:]
		}
	}
	return text
}

// relativeDayWord は、今日からの日数を、findDay が読める語にする。予報の範囲の外は「5日後」にまとめる。
func relativeDayWord(day int) string {
	switch {
	case day < 0 || day > lastForecastDay:
		return strconv.Itoa(lastForecastDay+1) + "日後"
	case day == 0:
		return "今日"
	case day == 1:
		return "明日"
	default:
		return strconv.Itoa(day) + "日後"
	}
}

// findCalendarDate は「12/30」「12月30日」「30日」を探す。ありえない日付は読まない。
func findCalendarDate(message string, today time.Time) (from, to int, word string) {
	for _, pattern := range []*regexp.Regexp{slashDatePattern, monthDayPattern} {
		loc := pattern.FindStringSubmatchIndex(message)
		if loc == nil {
			continue
		}
		year := 0
		if loc[2] >= 0 {
			year, _ = strconv.Atoi(message[loc[2]:loc[3]])
		}
		date, ok := nextDate(today, year, calendarNumber(message[loc[4]:loc[5]]), calendarNumber(message[loc[6]:loc[7]]))
		if !ok {
			return 0, 0, ""
		}
		return loc[0], endOfDate(message, loc[1]), relativeDayWord(daysBetween(today, date))
	}
	for _, loc := range unsupportedDayPattern.FindAllStringIndex(message, -1) {
		number := strings.TrimRight(strings.TrimSuffix(message[loc[0]:loc[1]], "日"), " ")
		// 「四日市」「15日先方」は日付ではなく、「一日」は一日中の意味にもなる
		if number == "一" || dayContinuationPattern.MatchString(strings.TrimLeft(message[loc[1]:], " ")) {
			continue
		}
		day := calendarNumber(number)
		for months := range 3 {
			month := today.AddDate(0, 0, 1-today.Day()).AddDate(0, months, 0)
			if date, ok := validDate(month.Year(), int(month.Month()), day); ok && !date.Before(today) {
				return loc[0], endOfDate(message, loc[1]), relativeDayWord(daysBetween(today, date))
			}
		}
	}
	return 0, 0, ""
}

// endOfDate は、日付のすぐ後の「（水）」や「水曜日」も日付に含める。
func endOfDate(message string, end int) int {
	return end + len(dateWeekdayPattern.FindString(message[end:]))
}

func findCalendarEvent(message string, today time.Time) (from, to int, word string) {
	loc := calendarEventPattern.FindStringIndex(message)
	if loc == nil {
		return 0, 0, ""
	}
	event := calendarEvents[message[loc[0]:loc[1]]]
	date, _ := nextDate(today, 0, event[0], event[1])
	return loc[0], loc[1], relativeDayWord(daysBetween(today, date))
}

// findCalendarWeekday は曜日を探す。週は月曜から始まり、「今週」「来週」がなければ、今日を含めて次に来る曜日とする。
func findCalendarWeekday(message string, today time.Time) (from, to int, word string) {
	loc := weekdayPattern.FindStringSubmatchIndex(message)
	if loc == nil {
		loc = englishWeekday.FindStringSubmatchIndex(message)
	}
	if loc == nil {
		return 0, 0, ""
	}
	day := weekdayIndex[message[loc[4]:loc[5]]] - (int(today.Weekday())+6)%7
	week := ""
	if loc[2] >= 0 {
		week = message[loc[2]:loc[3]]
	}
	switch {
	case week == "来週":
		day += 7
	case week == "" && day < 0:
		day += 7
	}
	return loc[0], loc[1], relativeDayWord(day)
}

// findCalendarPeriod は、週末や年末年始を探す。その中の日が予報の範囲に入るときは、5 日間の天気にする。
func findCalendarPeriod(message string, today time.Time) (from, to int, word string) {
	for _, period := range []struct {
		pattern  *regexp.Regexp
		contains func(time.Time) bool
	}{
		{weekendPattern, func(t time.Time) bool { return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday }},
		{yearEndHolidays, func(t time.Time) bool { return isYearEnd(t) || isNewYear(t) }},
		{yearEndPattern, isYearEnd},
		{newYearPattern, isNewYear},
	} {
		loc := period.pattern.FindStringIndex(message)
		if loc == nil {
			continue
		}
		for day := range lastForecastDay + 1 {
			if period.contains(today.AddDate(0, 0, day)) {
				return loc[0], loc[1], "5日間の天気"
			}
		}
		return loc[0], loc[1], relativeDayWord(lastForecastDay + 1)
	}
	return 0, 0, ""
}

func isYearEnd(t time.Time) bool { return t.Month() == time.December && t.Day() >= 28 }

func isNewYear(t time.Time) bool { return t.Month() == time.January && t.Day() <= 3 }

// nextDate は、年がないとき (0) は今日以降で最も近いその日を返す。
func nextDate(today time.Time, year, month, day int) (time.Time, bool) {
	if year != 0 {
		return validDate(year, month, day)
	}
	date, ok := validDate(today.Year(), month, day)
	if !ok || date.Before(today) {
		return validDate(today.Year()+1, month, day)
	}
	return date, true
}

// validDate は、2 月 30 日のように存在しない日付なら false を返す。
func validDate(year, month, day int) (time.Time, bool) {
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, calendarZone)
	return date, date.Year() == year && int(date.Month()) == month && date.Day() == day
}

// daysBetween は暦日の差を返す。日本には夏時間がないので、1 日は必ず 24 時間になる。
func daysBetween(from, to time.Time) int { return int(to.Sub(from) / (24 * time.Hour)) }

// calendarNumber は、日付の数字か「三十一」までの漢数字を読む。読めなければ 0 を返す。
func calendarNumber(value string) int {
	if n, err := strconv.Atoi(value); err == nil {
		return n
	}
	tens, ones, found := strings.Cut(value, "十")
	if !found {
		tens, ones = "", value
	}
	total := 0
	for i, digits := range []string{tens, ones} {
		n := 0
		if digits != "" {
			if utf8.RuneCountInString(digits) != 1 || !strings.Contains("一二三四五六七八九", digits) {
				return 0
			}
			n = strings.Index("一二三四五六七八九", digits)/len(digits) + 1
		} else if i == 0 && found {
			n = 1
		}
		if i == 0 {
			n *= 10
		}
		total += n
	}
	return total
}
