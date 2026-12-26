package main

import (
	"log"
	"net/http"
	"os"

	"github.com/yuta-yoshinaga/line-bot-weather/internal/infrastructure/web"
)

func main() {
	factoryMethod := web.NewFactoryMethod()
	http.HandleFunc("/", factoryMethod.GetWeatherController(os.Getenv("APPID"), os.Getenv("WEATHER_URL")).GetWeather)
	http.HandleFunc("/callback", factoryMethod.GetWeatherLineController(os.Getenv("APPID"), os.Getenv("WEATHER_URL"), os.Getenv("CHANNEL_SECRET"), os.Getenv("CHANNEL_TOKEN")).GetWeatherLine)
	http.HandleFunc("/healthz", web.Healthz)
	port := os.Getenv("PORT")
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	} else {
		log.Println("Listening...")
	}
}
