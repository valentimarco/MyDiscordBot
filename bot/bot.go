package bot

import (
	"discordBot/bot/commands"
	"discordBot/bot/handler"
	"discordBot/types"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
	"os"
	"os/signal"
	"syscall"
)

var BotToken string
var botCommands = []*types.Command{
	&commands.PingCommand,
}

var registeredCommands map[string]*types.Command

func registerCommands(s *discordgo.Session) {
	registeredCommands := make(map[string]*types.Command)
	for _, command := range botCommands {
		_, err := s.ApplicationCommandCreate(s.State.User.ID, "", command.Descriptor)
		if err != nil {
			log.Error().Str("command", command.Descriptor.Name).Err(err).Msg("Error creating command")
		}

		registeredCommands[command.Descriptor.Name] = command
		log.Info().Str("command", command.Descriptor.Name).Msg("Command registered")
	}

	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if cmd, ok := registeredCommands[i.ApplicationCommandData().Name]; ok {
			cmd.Handler(s, i)
		}
	})
}

func deRegisterCommands(s *discordgo.Session) {
	for _, command := range registeredCommands {
		err := s.ApplicationCommandDelete(s.State.User.ID, "", command.Descriptor.ID)
		if err != nil {
			log.Error().Str("command", command.Descriptor.Name).Err(err).Msg("Error deleting command")
		}
		log.Info().Str("command", command.Descriptor.Name).Msg("Command registered")
	}
}

func Run() {
	discord, err := discordgo.New("Bot " + BotToken)
	if err != nil {
		panic("Error: " + err.Error())
	}

	// Before discord enables bot
	discord.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as: %v#%v", s.State.User.Username, s.State.User.Discriminator)
	})

	discord.AddHandler(handler.SocialRedirectHandler)
	discord.AddHandler(handler.VideoHandler)
	discord.AddHandler(handler.TorrentHandler)

	err = discord.Open()
	if err != nil {
		panic("Error: " + err.Error())
	}
	defer discord.Close()

	// After discord enables bot
	registerCommands(discord)
	defer deRegisterCommands(discord)

	fmt.Println("Bot running....")
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-c
}
