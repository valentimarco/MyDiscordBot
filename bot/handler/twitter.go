package handler

import (
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
	"regexp"
	"strings"
)

var twitterRegex = regexp.MustCompile(`x.com/\w+/status/\d{5,}`)

func TwitterHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if twitterRegex.MatchString(m.Content) && !strings.Contains(m.Content, "fixup") {

		split := strings.SplitAfter(m.Content, "https://")
		if len(split) == 1 {
			log.Error().Str("handler", "twitterHandler").Msgf("URL is not HTTS: %s", m.Content)
			return
		}

		link := split[0] + "fixup" + split[1]

		_, err := s.ChannelMessageSend(m.ChannelID, link)
		if err != nil {
			log.Error().Err(err).Msg("Error sending message")
		}

		err = s.ChannelMessageDelete(m.ChannelID, m.ID)
		if err != nil {
			log.Error().Err(err).Msg("Error Deleting message")
		}

	}
}
