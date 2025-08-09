package handler

import (
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
	"regexp"
	"strings"
)

var twitterRegex = regexp.MustCompile(`https://(www.)?x.com/\w+/status/\d{5,}`)
var redditRegex = regexp.MustCompile(`https://(www.)?reddit.com/r/.+`)

func SocialRedirectHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	message := m.Content

	switch {
	case twitterRegex.MatchString(message):
		url := twitterRegex.FindString(message)
		link := strings.Replace(url, "x", "fixupx", 1)

		_, err := s.ChannelMessageSend(m.ChannelID, link)
		if err != nil {
			log.Error().Err(err).Msg("Error sending message")
		}

		//err = s.ChannelMessageDelete(m.ChannelID, m.ID)
		//if err != nil {
		//	log.Error().Err(err).Msg("Error Deleting message")
		//}
	case redditRegex.MatchString(message):
		url := redditRegex.FindString(message)
		link := strings.Replace(url, "reddit", "rxddit", 1)
		_, err := s.ChannelMessageSend(m.ChannelID, link)
		if err != nil {
			log.Error().Err(err).Msg("Error sending message")
		}
	}
}
