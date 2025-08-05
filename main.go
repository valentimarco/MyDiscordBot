package main

import (
	"discordBot/bot"
	"discordBot/services"
	"discordBot/utils"
	"github.com/joho/godotenv"
	"os"
)

func main() {
	utils.PanicIfErr(godotenv.Load())
	bot.BotToken = os.Getenv("DISCORD_TOKEN")
	services.ApiKey = "Api-Key " + os.Getenv("COBALT_API_KEY")
	services.CobaltUrl = os.Getenv("COBALT_URL")
	bot.Run()
}
