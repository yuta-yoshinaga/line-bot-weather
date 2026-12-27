package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestForecast_Unmarshal(t *testing.T) {
	var forecast Forecast
	require.NoError(t, json.Unmarshal([]byte(`{"list":[{"main":{"temp":6.5},"pop":0.355,"unexpected":{"nested":true}}]}`), &forecast))
	require.Len(t, forecast.List, 1)
	require.Equal(t, 6.5, forecast.List[0].Main.Temp)
	require.Equal(t, 0.355, forecast.List[0].Pop)
}
