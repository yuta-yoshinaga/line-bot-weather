package controller

import (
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
}

var placeReadingAliases = map[string][]string{
	"北海道": {"hokkaidou"}, "群馬": {"gumma"}, "東京": {"toukyou"}, "京都": {"kyouto"}, "大阪": {"oosaka", "ohsaka"}, "兵庫": {"hyougo"}, "高知": {"kouchi"}, "大分": {"ooita"}, "神戸": {"koube"},
}

// ambiguousKanaReadings は、普通の言葉と重なる読み。後ろに県や市、天気が続くときか、読みだけの文のときに地名とする
var ambiguousKanaReadings = map[string]bool{"あきた": true, "さが": true, "しが": true, "みえ": true, "ちば": true, "ぎふ": true, "おおいた": true, "さかい": true, "こうち": true, "なら": true}

const readingPunctuation = "、。,.「」()!?"

// findPlaceWithReadings は、漢字で見つからないときだけ、かなとローマ字で地名を探す。
func findPlaceWithReadings(text string) (place, bool) {
	if found, ok := findPlace(text); ok {
		return found, true
	}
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
			if form == reading.kana {
				matches = kanaMatches
			}
			for from := 0; ; {
				at := strings.Index(text[from:], form)
				if at < 0 {
					break
				}
				at += from
				from = at + len(form)
				if matches(text, at, form) {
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
	if !kanaStarts(before) {
		return false
	}
	if ambiguousKanaReadings[form] {
		return ambiguousKanaMatches(before, after, form)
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

func ambiguousKanaMatches(before, after, form string) bool {
	if strings.TrimFunc(before+after, isReadingSeparator) == "" {
		return true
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
	return ok && form != "さが" && form != "なら" && kanaEnds(rest)
}

// kanaStarts は、かなの地名が始まってよい位置かを、その前の文から決める。
func kanaStarts(before string) bool {
	last, _ := utf8.DecodeLastRuneInString(before)
	return before == "" || last == 'の' || last == 'は' || isReadingSeparator(last)
}

// kanaEnds は、かなの地名が終わってよい位置かを、その後ろの文から決める。
func kanaEnds(after string) bool {
	next, _ := utf8.DecodeRuneInString(after)
	return after == "" || strings.HasPrefix(after, "って") || strings.ContainsRune("のはにでも", next) || isReadingSeparator(next) || unicode.Is(unicode.Han, next)
}

func isReadingSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(readingPunctuation, r)
}
