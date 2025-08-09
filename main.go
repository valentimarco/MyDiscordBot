package main

import (
	"discordBot/bot"
	"discordBot/services"
	"github.com/joho/godotenv"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Error: " + err.Error())
	}

	bot.BotToken = os.Getenv("DISCORD_TOKEN")
	services.ApiKey = "Api-Key " + os.Getenv("COBALT_API_KEY")
	services.CobaltUrl = os.Getenv("COBALT_URL")
	bot.Run()
}
