// Package main starts the HTTP server after validating its required environment variables.
package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/infrastructure/web"
)

func main() {
	missing := missingEnv(os.Getenv, "APPID", "WEATHER_URL", "PORT")
	if len(missing) != 0 {
		log.Fatal("missing required environment variables: " + strings.Join(missing, ", "))
	}
	if os.Getenv("CHANNEL_SECRET") == "" || os.Getenv("CHANNEL_TOKEN") == "" {
		log.Print("warning: CHANNEL_SECRET or CHANNEL_TOKEN is empty; LINE callbacks are disabled")
	}
	factoryMethod := web.NewFactoryMethod()
	weather := factoryMethod.GetWeatherController(os.Getenv("APPID"), os.Getenv("WEATHER_URL"))
	line := factoryMethod.GetWeatherLineController(os.Getenv("APPID"), os.Getenv("WEATHER_URL"), os.Getenv("CHANNEL_SECRET"), os.Getenv("CHANNEL_TOKEN"))
	port := os.Getenv("PORT")
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Listen: ", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := web.Serve(ctx, listener, web.NewRouter(weather, line), line.Wait); err != nil {
		log.Fatal("Server: ", err)
	}
}

func missingEnv(getenv func(string) string, names ...string) []string {
	var missing []string
	for _, name := range names {
		if getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	return missing
}
