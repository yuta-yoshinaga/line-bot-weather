package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindDay(t *testing.T) {
	for _, tc := range []struct {
		text      string
		day       int
		supported bool
	}{
		{"明々後日", 3, true}, {"明明後日", 3, true}, {"しあさって", 3, true},
		{"明後日", 2, true}, {"あさって", 2, true},
		{"明日", 1, true}, {"あした", 1, true}, {"あすの", 1, true},
		{"4日後", 4, true}, {"３日後", 3, true}, {"三日後", 3, true},
		{"1日後", 1, true}, {"二日後", 2, true},
		{"10日後", 0, false}, {"十日後", 0, false}, {"5日後", 0, false},
		{"0日後", 0, true}, {"今日は土曜だね、大阪", 0, true},
		{"再来週", 0, false}, {"来週", 0, false}, {"週末", 0, false}, {"来月", 0, false},
		{"月曜の大阪", 0, false}, {"火曜の大阪", 0, false}, {"水曜の大阪", 0, false},
		{"木曜の大阪", 0, false}, {"金曜の大阪", 0, false}, {"土曜の大阪", 0, false}, {"日曜の大阪", 0, false},
		{"今日", 0, true}, {"今の大阪", 0, true}, {"今週の土曜の大阪", 0, false}, {"土曜の愛媛県今治市", 0, false}, {"今週末の大阪", 0, false}, {"きょう", 0, true}, {"奈良県明日香村", 0, true},
		{"明日香村の明後日", 2, true}, {"", 0, true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			day, supported := findDay(tc.text)
			assert.Equal(t, tc.day, day)
			assert.Equal(t, tc.supported, supported)
		})
	}
}
