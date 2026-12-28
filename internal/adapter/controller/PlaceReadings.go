package controller

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type placeReading struct {
	word   string
	kana   string
	romaji string
}

// placeReadings は都道府県と主要都市の読みを表す。並びは地名表と同じ。
var placeReadings = []placeReading{
	{"北海道", "ほっかいどう", "hokkaido"}, {"青森", "あおもり", "aomori"}, {"岩手", "いわて", "iwate"}, {"宮城", "みやぎ", "miyagi"}, {"秋田", "あきた", "akita"}, {"山形", "やまがた", "yamagata"}, {"福島", "ふくしま", "fukushima"}, {"茨城", "いばらき", "ibaraki"}, {"栃木", "とちぎ", "tochigi"}, {"群馬", "ぐんま", "gunma"}, {"埼玉", "さいたま", "saitama"}, {"千葉", "ちば", "chiba"}, {"東京", "とうきょう", "tokyo"}, {"神奈川", "かながわ", "kanagawa"}, {"新潟", "にいがた", "niigata"}, {"富山", "とやま", "toyama"}, {"石川", "いしかわ", "ishikawa"}, {"福井", "ふくい", "fukui"}, {"山梨", "やまなし", "yamanashi"}, {"長野", "ながの", "nagano"}, {"岐阜", "ぎふ", "gifu"}, {"静岡", "しずおか", "shizuoka"}, {"愛知", "あいち", "aichi"}, {"三重", "みえ", "mie"}, {"滋賀", "しが", "shiga"}, {"京都", "きょうと", "kyoto"}, {"大阪", "おおさか", "osaka"}, {"兵庫", "ひょうご", "hyogo"}, {"奈良", "なら", "nara"}, {"和歌山", "わかやま", "wakayama"}, {"鳥取", "とっとり", "tottori"}, {"島根", "しまね", "shimane"}, {"岡山", "おかやま", "okayama"}, {"広島", "ひろしま", "hiroshima"}, {"山口", "やまぐち", "yamaguchi"}, {"徳島", "とくしま", "tokushima"}, {"香川", "かがわ", "kagawa"}, {"愛媛", "えひめ", "ehime"}, {"高知", "こうち", "kochi"}, {"福岡", "ふくおか", "fukuoka"}, {"佐賀", "さが", "saga"}, {"長崎", "ながさき", "nagasaki"}, {"熊本", "くまもと", "kumamoto"}, {"大分", "おおいた", "oita"}, {"宮崎", "みやざき", "miyazaki"}, {"鹿児島", "かごしま", "kagoshima"}, {"沖縄", "おきなわ", "okinawa"},
	{"札幌", "さっぽろ", "sapporo"}, {"盛岡", "もりおか", "morioka"}, {"仙台", "せんだい", "sendai"}, {"水戸", "みと", "mito"}, {"宇都宮", "うつのみや", "utsunomiya"}, {"前橋", "まえばし", "maebashi"}, {"さいたま", "さいたま", "saitama"}, {"横浜", "よこはま", "yokohama"}, {"川崎", "かわさき", "kawasaki"}, {"相模原", "さがみはら", "sagamihara"}, {"金沢", "かなざわ", "kanazawa"}, {"甲府", "こうふ", "kofu"}, {"浜松", "はままつ", "hamamatsu"}, {"名古屋", "なごや", "nagoya"}, {"堺", "さかい", "sakai"}, {"神戸", "こうべ", "kobe"}, {"松江", "まつえ", "matsue"}, {"高松", "たかまつ", "takamatsu"}, {"松山", "まつやま", "matsuyama"}, {"北九州", "きたきゅうしゅう", "kitakyushu"}, {"那覇", "なは", "naha"},
	{"函館", "はこだて", "hakodate"},
	{"旭川", "あさひかわ", "asahikawa"},
	{"釧路", "くしろ", "kushiro"},
	{"帯広", "おびひろ", "obihiro"},
	{"小樽", "おたる", "otaru"},
	{"苫小牧", "とまこまい", "tomakomai"},
	{"北見", "きたみ", "kitami"},
	{"稚内", "わっかない", "wakkanai"},
	{"八戸", "はちのへ", "hachinohe"},
	{"弘前", "ひろさき", "hirosaki"},
	{"郡山", "こおりやま", "koriyama"},
	{"いわき", "いわき", "iwaki"},
	{"会津若松", "あいづわかまつ", "aizuwakamatsu"},
	{"つくば", "つくば", "tsukuba"},
	{"高崎", "たかさき", "takasaki"},
	{"川越", "かわごえ", "kawagoe"},
	{"川口", "かわぐち", "kawaguchi"},
	{"越谷", "こしがや", "koshigaya"},
	{"所沢", "ところざわ", "tokorozawa"},
	{"船橋", "ふなばし", "funabashi"},
	{"成田", "なりた", "narita"},
	{"渋谷", "しぶや", "shibuya"},
	{"新宿", "しんじゅく", "shinjuku"},
	{"池袋", "いけぶくろ", "ikebukuro"},
	{"品川", "しながわ", "shinagawa"},
	{"八王子", "はちおうじ", "hachioji"},
	{"立川", "たちかわ", "tachikawa"},
	{"町田", "まちだ", "machida"},
	{"伊豆大島", "いずおおしま", "izuoshima"},
	{"横須賀", "よこすか", "yokosuka"},
	{"鎌倉", "かまくら", "kamakura"},
	{"箱根", "はこね", "hakone"},
	{"長岡", "ながおか", "nagaoka"},
	{"松本", "まつもと", "matsumoto"},
	{"軽井沢", "かるいざわ", "karuizawa"},
	{"高山", "たかやま", "takayama"},
	{"沼津", "ぬまづ", "numazu"},
	{"熱海", "あたみ", "atami"},
	{"豊橋", "とよはし", "toyohashi"},
	{"岡崎", "おかざき", "okazaki"},
	{"豊田", "とよた", "toyota"},
	{"四日市", "よっかいち", "yokkaichi"},
	{"大津", "おおつ", "otsu"},
	{"東大阪", "ひがしおおさか", "higashiosaka"},
	{"豊中", "とよなか", "toyonaka"},
	{"吹田", "すいた", "suita"},
	{"高槻", "たかつき", "takatsuki"},
	{"枚方", "ひらかた", "hirakata"},
	{"八尾", "やお", "yao"},
	{"寝屋川", "ねやがわ", "neyagawa"},
	{"姫路", "ひめじ", "himeji"},
	{"尼崎", "あまがさき", "amagasaki"},
	{"明石", "あかし", "akashi"},
	{"西宮", "にしのみや", "nishinomiya"},
	{"淡路島", "あわじしま", "awajishima"},
	{"倉敷", "くらしき", "kurashiki"},
	{"福山", "ふくやま", "fukuyama"},
	{"東広島", "ひがしひろしま", "higashihiroshima"},
	{"下関", "しものせき", "shimonoseki"},
	{"久留米", "くるめ", "kurume"},
	{"佐世保", "させぼ", "sasebo"},
	{"別府", "べっぷ", "beppu"},
	{"宮古島", "みやこじま", "miyakojima"},
	{"石垣島", "いしがきじま", "ishigakijima"},
}

var placeReadingAliases = map[string][]string{
	"北海道": {"hokkaidou"}, "群馬": {"gumma"}, "東京": {"toukyou"}, "京都": {"kyouto"}, "大阪": {"oosaka", "ohsaka"}, "兵庫": {"hyougo"}, "高知": {"kouchi"}, "大分": {"ooita"}, "神戸": {"koube"}, "東大阪": {"higashi osaka", "higashi-osaka"}, "東広島": {"higashi hiroshima", "higashi-hiroshima"},
}

// ambiguousKanaReadings は、普通の言葉と重なる読み。後ろに県や市、天気が続くときか、読みだけの文のときに地名とする
var ambiguousKanaReadings = map[string]bool{"あきた": true, "さが": true, "しが": true, "みえ": true, "ちば": true, "ぎふ": true, "おおいた": true, "さかい": true, "こうち": true, "なら": true, "みと": true, "なは": true, "あかし": true, "なりた": true, "とよた": true, "やお": true}
var allowedReadingRemainder = regexp.MustCompile(`^(?:(?:[、。,.「」()!?\s]+)|(?:` + japaneseDayWordPattern.String() + `|[0-9０-９一二三四五六七八九十百千]+[ 　]*日(?:後|先)|今週|[月火水木金土日]曜)|天気|てんき|お天気|予報|よほう|気温|雨|あめ|雪|ゆき|晴れ|はれ|降る|ふる|降水確率|寒い|さむい|暑い|あつい|何度|傘(?:は|が|を|って)?(?:いる|要る|いります|必要|ひつよう)?|かさ(?:は|が|を|って)?(?:いる|要る|いります|必要|ひつよう)?|どう|教えて|おしえて|知りたい|です|ですか|ください|の|は|が|に|で|も|を|って|だ|だと|だけど|だって)*$`)
var romajiAllowedWord = map[string]bool{"weather": true, "forecast": true, "in": true, "at": true, "for": true, "the": true, "is": true, "it": true, "what": true, "how": true, "today": true, "tomorrow": true, "day": true, "after": true, "umbrella": true, "rain": true, "tenki": true, "no": true, "wa": true, "ashita": true, "kyou": true, "asatte": true, "kasa": true, "ken": true, "shi": true, "city": true, "prefecture": true}
var urlPattern = regexp.MustCompile(`https?://[!-~]+`)
var romajiWordsPattern = regexp.MustCompile(`[a-z]+`)
var dayAtEndPattern = regexp.MustCompile(sharedDayWordsPattern.String() + `$`)
var kanaTodayStartsPattern = regexp.MustCompile(`(?:明日|あした|あす|明後日|あさって|今日|きょう)は$`)
var kanaEndsDaPattern = regexp.MustCompile(`^だ(?:と|けど|って|よ|ね)`)
var kanaStartsWeekPattern = regexp.MustCompile(`(?:再来週|来週|今週|週末|土日|[月火水木金土日]曜(?:日)?)$`)
var forbiddenRomajiContextPattern = regexp.MustCompile(`\b(?:ame +nara|mie +goreng|the +saga)\b`)

const readingPunctuation = "、。,.「」()!?"

func stripURLs(text string) string { return urlPattern.ReplaceAllString(text, " ") }

// findPlaceWithReadings は、漢字で見つからないときだけ、かなとローマ字で地名を探す。
func findPlaceWithReadings(text string) (place, bool) {
	readingText := normalizeKyotoDay(stripURLs(text))
	if found, ok := findPlace(text); ok {
		return found, true
	}
	text = readingText
	text = normalizeDayEnglish(text)
	return searchPlaces(normalizePlaceReading(text), indexReading)
}

// indexReading は、かなかローマ字の地名が最も前に現れる位置を返す。
func indexReading(text string, candidate place) (int, int) {
	first, length := -1, 0
	for _, reading := range placeReadings {
		if reading.word != candidate.word {
			continue
		}
		for _, form := range append([]string{reading.kana, reading.romaji}, placeReadingAliases[reading.word]...) {
			matches := romajiMatches
			isKana := form == reading.kana
			if isKana {
				matches = kanaMatches
			}
			for from := 0; ; {
				at := strings.Index(text[from:], form)
				if at < 0 {
					break
				}
				at += from
				from = at + len(form)
				if matches(text, at, form) && (isKana || (reading.word != "松山" || !strings.HasSuffix(text[:at], "higashi ") && !strings.HasSuffix(text[:at], "higashi-")) && (!restrictedRomajiReading(form) || romajiContextAllowed(text, at, len(form)))) {
					if first < 0 || at < first || at == first && len(form) > length {
						first, length = at, len(form)
					}
					break
				}
			}
		}
	}
	return first, length
}

func restrictedRomajiReading(form string) bool {
	switch form {
	case "mie", "nara", "saga", "mito", "sakai", "naha", "yao":
		return true
	}
	return false
}

func romajiContextAllowed(text string, at, length int) bool {
	if forbiddenRomajiContextPattern.MatchString(text) {
		return false
	}
	before, after := text[:at], text[at+length:]
	if strings.HasSuffix(before, "in ") || romajiWeatherContext.MatchString(text) {
		return true
	}
	for _, word := range romajiWordsPattern.FindAllString(before+" "+after, -1) {
		if !romajiAllowedWord[word] {
			return false
		}
	}
	return true
}

var romajiWeatherContext = regexp.MustCompile(`\b(?:weather|forecast|rain|raining|rainy|snow|sunny|umbrella|tenki|temperature|today|tomorrow|monday|tuesday|wednesday|thursday|friday|saturday|sunday|weekends?|next week)\b`)

// normalizePlaceReading は、全角の英字と記号を半角に、カタカナをひらがなに、大文字を小文字にそろえる。
func normalizePlaceReading(text string) string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == '　':
			b.WriteByte(' ')
		case r >= 0xFF01 && r <= 0xFF5E:
			b.WriteRune(r - 0xFEE0)
		case r >= 0x30A1 && r <= 0x30F6:
			b.WriteRune(r - 0x60)
		default:
			b.WriteRune(r)
		}
	}
	return strings.ToLower(b.String())
}
func romajiMatches(text string, at int, form string) bool {
	end := at + len(form)
	return (at == 0 || !asciiWord(text[at-1])) && (end == len(text) || !asciiWord(text[end]))
}

func asciiWord(b byte) bool { return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' }

func kanaMatches(text string, at int, form string) bool {
	before, after := text[:at], text[at+len(form):]
	if form == "みと" && strings.HasSuffix(before, "の") {
		prefix := strings.TrimSuffix(before, "の")
		if !onlyDayPhrase(prefix) || strings.HasPrefix(after, "との") || strings.HasPrefix(after, "の予報") {
			return false
		}
	}
	if !kanaStarts(before) {
		return false
	}
	if ambiguousKanaReadings[form] {
		return ambiguousKanaMatches(before, after, form)
	}
	if strings.HasPrefix(after, "町") || strings.HasPrefix(after, "ちょう") {
		return false
	}
	if allowedReadingRemainder.MatchString(after) {
		return true
	}
	if kanaEnds(after) {
		return true
	}
	for _, suffix := range []string{"けん", "ふ", "し", "と"} {
		if rest, ok := strings.CutPrefix(after, suffix); ok && kanaEnds(rest) {
			return true
		}
	}
	return false
}

func onlyDayPhrase(text string) bool {
	for _, word := range []string{"明日", "あした", "あす", "今日", "きょう", "明後日", "あさって"} {
		if text == word {
			return true
		}
	}
	return false
}

func ambiguousKanaMatches(before, after, form string) bool {
	if strings.HasPrefix(after, "町") || strings.HasPrefix(after, "ちょう") {
		return false
	}
	if strings.TrimFunc(before+after, isReadingSeparator) == "" {
		return true
	}
	if strings.HasPrefix(after, "市場") {
		return false
	}
	if form == "なら" && dayAtEndPattern.MatchString(before) {
		return false
	}
	for _, prefix := range []string{"県", "市", "の天気", "のてんき"} {
		if strings.HasPrefix(after, prefix) {
			return true
		}
	}
	if rest, ok := strings.CutPrefix(after, "けん"); ok && kanaEnds(rest) {
		return true
	}
	// 「さがし物」「ならし運転」を市と読まない
	rest, ok := strings.CutPrefix(after, "し")
	if ok && form != "さが" && form != "なら" && kanaEnds(rest) {
		return true
	}
	left, right := strings.TrimSpace(before), strings.TrimSpace(after)
	if left != "" && !strings.HasSuffix(left, "の") && !sharedDayWordsPattern.MatchString(left) && !strings.HasSuffix(left, "、") {
		return false
	}
	return allowedReadingRemainder.MatchString(left) && allowedReadingRemainder.MatchString(right)
}

// kanaStarts は、かなの地名が始まってよい位置かを、その前の文から決める。
func kanaStarts(before string) bool {
	last, _ := utf8.DecodeLastRuneInString(before)
	if before == "" || last == 'の' || isReadingSeparator(last) {
		return true
	}
	if dayAtEndPattern.MatchString(before) {
		return true
	}
	return kanaTodayStartsPattern.MatchString(before) || kanaStartsWeekPattern.MatchString(before)
}

// kanaEnds は、かなの地名が終わってよい位置かを、その後ろの文から決める。
func kanaEnds(after string) bool {
	next, _ := utf8.DecodeRuneInString(after)
	return after == "" || strings.HasPrefix(after, "って") || strings.HasPrefix(after, "から") || strings.HasPrefix(after, "まで") || strings.ContainsRune("のはにでもがへ", next) || next == 'だ' && (len([]rune(after)) == 1 || kanaEndsDaPattern.MatchString(after)) || isReadingSeparator(next) || unicode.Is(unicode.Han, next)
}

func isReadingSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(readingPunctuation, r)
}
