package controller

import (
	"regexp"
	"strings"
)

// placeConnector は、2 か所を並べる書き方。「大阪と東京」「大阪、東京」「大阪の天気と東京の天気」など。
var placeConnector = regexp.MustCompile(`^(?:の天気)?(?:[\s　]*[とや、・,，&＆][\s　]*|[\s　]+)$`)

// findPlacePair は、並べて書かれた 2 か所の漢字の地名を、文の順に返す。2 か所でなければ nil を返す。
// 「大阪、堺」のように片方がもう片方の県の都市なら、1 か所を詳しく書いたものとみなす。
func findPlacePair(text string) []place {
	text = otherPlaces.Replace(text)
	first, _, end, found := nextPlace(text, 0)
	for found {
		second, start, secondEnd, ok := nextPlace(text, end)
		if !ok {
			return nil
		}
		sameArea := first.name == second.name || first.pref == second.word || second.pref == first.word
		if !sameArea && placeConnector.MatchString(text[end:start]) {
			return []place{first, second}
		}
		first, end = second, secondEnd
	}
	return nil
}

// nextPlace は、from より後で最初の地名と、その範囲を返す。「大阪府堺市」は堺市までを 1 つとする。
func nextPlace(text string, from int) (found place, start, end int, ok bool) {
	rest := text[from:]
	start, length := -1, 0
	for _, table := range [][]place{prefectures, cities} {
		for _, candidate := range table {
			at, size := indexPlace(rest, candidate)
			if at >= 0 && (start < 0 || at < start || at == start && size > length) {
				found, start, length = candidate, at, size
			}
		}
	}
	if start < 0 {
		return place{}, 0, 0, false
	}
	end = start + length
	if found.pref == "" {
		end = skipSuffix(rest, end, "都", "府", "県")
		cityAt := end + len(rest[end:]) - len(strings.TrimLeft(rest[end:], " 　"))
		for _, city := range cities {
			if at, size := indexPlace(rest[cityAt:], city); city.pref == found.word && at == 0 {
				found, end = city, cityAt+size
				break
			}
		}
	}
	return found, from + start, from + skipSuffix(rest, end, "市", "区", "町"), true
}

// skipSuffix は、at の位置に suffixes のどれかがあれば、その後ろの位置を返す。
func skipSuffix(text string, at int, suffixes ...string) int {
	for _, suffix := range suffixes {
		if strings.HasPrefix(text[at:], suffix) {
			return at + len(suffix)
		}
	}
	return at
}
