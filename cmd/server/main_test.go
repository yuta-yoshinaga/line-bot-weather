package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMissingEnv(t *testing.T) {
	values := map[string]string{"APPID": "key", "PORT": "8080"}
	assert.Equal(t, []string{"WEATHER_URL"}, missingEnv(func(k string) string { return values[k] }, "APPID", "WEATHER_URL", "PORT"))
}
