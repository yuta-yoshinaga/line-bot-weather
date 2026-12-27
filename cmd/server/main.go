package main

import (
	"log"
	"net/http"
	"os"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/infrastructure/web"
)

func main() {
	factoryMethod := web.NewFactoryMethod()
	weather := factoryMethod.GetWeatherController(os.Getenv("APPID"), os.Getenv("WEATHER_URL"))
	line := factoryMethod.GetWeatherLineController(os.Getenv("APPID"), os.Getenv("WEATHER_URL"), os.Getenv("CHANNEL_SECRET"), os.Getenv("CHANNEL_TOKEN"))
	port := os.Getenv("PORT")
	err := http.ListenAndServe(":"+port, web.NewRouter(weather, line))
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	} else {
		log.Println("Listening...")
	}
}
