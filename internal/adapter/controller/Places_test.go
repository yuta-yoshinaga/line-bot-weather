package controller

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceTables(t *testing.T) {
	rows := append(append([]place{}, prefectures...), cities...)
	require.Len(t, rows, 68)
	words, names := map[string]bool{}, map[string]bool{}
	for _, p := range rows {
		t.Run(p.word, func(t *testing.T) {
			got, ok := findPlace(p.word)
			require.True(t, ok)
			assert.Equal(t, p, got)
			lat, err := strconv.ParseFloat(p.lat, 64)
			require.NoError(t, err)
			lon, err := strconv.ParseFloat(p.lon, 64)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, lat, 24.0)
			assert.LessOrEqual(t, lat, 46.0)
			assert.GreaterOrEqual(t, lon, 122.0)
			assert.LessOrEqual(t, lon, 146.0)
		})
		assert.False(t, words[p.word], "duplicate word %s", p.word)
		words[p.word] = true
		assert.False(t, names[p.name], "duplicate name %s", p.name)
		names[p.name] = true
	}
}
