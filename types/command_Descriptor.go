package types

import "github.com/bwmarrin/discordgo"

type DiscordCommandHandler func(s *discordgo.Session, i *discordgo.InteractionCreate)
type Command struct {
	Descriptor *discordgo.ApplicationCommand
	Handler    DiscordCommandHandler
}

func NewCommand(descriptor *discordgo.ApplicationCommand, handler DiscordCommandHandler) (*Command, error) {
	return &Command{
		descriptor,
		handler,
	}, nil
}
