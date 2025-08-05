package commands

import (
	"discordBot/types"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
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

func Ping(s *discordgo.Session, i *discordgo.InteractionCreate) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Pong!",
		},
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to interact with Interaction")
	}
}
