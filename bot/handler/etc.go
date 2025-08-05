package handler

import "github.com/bwmarrin/discordgo"

func VideoHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

}
