package handler

import (
	"discordBot/services"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
	"regexp"
)

var videoRegex = regexp.MustCompile(`https://www.(facebook|tiktok).\w+/.*`)

func VideoHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if !videoRegex.MatchString(m.Content) {
		return
	}

	//Assuming that the message is the link and nothing else
	url := videoRegex.FindString(m.Content)
	log.Info().Str("handler", "videoHandler").Msgf("Processing URL: %s", url)

	res, err := services.DownloadVideo(services.CobaltRequest{Url: url})
	if err != nil {
		log.Error().Err(err).Msg("Error when retriving the video")
		return
	}

	_, err = s.ChannelMessageSendComplex(
		m.ChannelID,
		&discordgo.MessageSend{
			Flags: discordgo.MessageFlagsIsComponentsV2,
			Components: []discordgo.MessageComponent{
				discordgo.Container{
					Components: []discordgo.MessageComponent{
						discordgo.TextDisplay{
							Content: fmt.Sprintf("[Original URL](%s)", url),
						},
						discordgo.MediaGallery{
							Items: []discordgo.MediaGalleryItem{
								{
									Media: discordgo.UnfurledMediaItem{
										URL: res.Url,
									},
								},
							},
						},
					},
				},
			},
		},
	)

	if err != nil {
		log.Error().Err(err).Str("Handler", "VideoHandler").Msg("Error sending message")
		return
	}
	//err = s.ChannelMessageDelete(m.ChannelID, m.ID)
	//if err != nil {
	//	log.Error().Err(err).Msg("Error Deleting message")
	//	return
	//}

}
