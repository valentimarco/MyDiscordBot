package main

import (
	"discordBot/bot"
	"discordBot/utils"
	"github.com/joho/godotenv"
	"os"
)

func main() {
	utils.PanicIfErr(godotenv.Load())
	bot.BotToken = os.Getenv("DISCORD_TOKEN")
	bot.Run()
}
