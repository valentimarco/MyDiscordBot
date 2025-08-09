package commands

import (
	"discordBot/services"
	"discordBot/types"
	"discordBot/utils"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
	"net/http"
)

var (
	PingCommand = types.Command{
		Descriptor: &discordgo.ApplicationCommand{
			Name:        "ping",
			Description: "ping",
		},
		Handler: Ping,
	}
)

func redirectHeathCheck() bool {
	res, err := http.Get("https://redirect.valentimarco.it/")
	if err != nil || res.StatusCode != 405 {
		log.Error().Err(err).Msg("Health check failed")
		return false
	}
	return true
}

func Ping(s *discordgo.Session, i *discordgo.InteractionCreate) {
	//redirectHealth := redirectHeathCheck()
	servicesStatus := []utils.ServiceStatus{
		{
			Name:   "Cobalt",
			Status: services.HealthCheck(),
		},
		{
			Name:   "RedirectWorker",
			Status: redirectHeathCheck(),
		},
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "```" + utils.FormatServiceStatusTable(servicesStatus) + "```",
		},
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to interact with Interaction")
	}
}
