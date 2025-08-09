package handler

import (
	"discordBot/utils"
	"github.com/bwmarrin/discordgo"
	"github.com/gocolly/colly/v2"
	"github.com/rs/zerolog/log"
	"io"
	"regexp"
	"strings"
)

var torrentRegex = regexp.MustCompile(`nyaa.si/view/\d+`)

func TorrentHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if !torrentRegex.MatchString(m.Content) {
		log.Info().Msgf("wa")
		return
	}

	torrent, magnet := crawler(m.Content)

	res, err := utils.PostRequest("https://redirect.valentimarco.it/shorturl", map[string]string{
		"Content-Type": "text/plain",
	}, []byte(magnet))
	if err != nil {
		log.Error().Err(err).Msg("Error when retriving shorturl")
		return
	}
	buf := new(strings.Builder)
	_, err = io.Copy(buf, res.Body)
	if err != nil {
		log.Error().Err(err).Msg("Error when retriving shorturl")
		return
	}
	shorturl := buf.String()

	_, err = s.ChannelMessageSendComplex(
		m.ChannelID,
		&discordgo.MessageSend{
			Flags: discordgo.MessageFlagsIsComponentsV2,
			Components: []discordgo.MessageComponent{
				discordgo.Container{
					Components: []discordgo.MessageComponent{
						discordgo.TextDisplay{Content: "Torrento"},
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.Button{
									Style: discordgo.LinkButton,
									Label: "Torrent Link",
									URL:   torrent,
								},
								discordgo.Button{
									Style: discordgo.LinkButton,
									Label: "Magnet Link",
									URL:   shorturl,
								},
							}},
					},
				},
			},
		},
	)

	if err != nil {
		log.Error().Err(err).Str("Handler", "VideoHandler").Msg("Error sending message")
		return
	}

}

func crawler(url string) (torrent, magnet string) {
	c := colly.NewCollector()

	c.OnHTML("div.panel-footer", func(e *colly.HTMLElement) {
		torrent = "https://nyaa.si" + e.ChildAttr("a", "href")
		magnet = e.ChildAttr("a.card-footer-item", "href")
	})

	c.OnError(func(_ *colly.Response, err error) {
		log.Error().Err(err).Str("torrentHandler", url).Msg("Error crawling torrent")
	})

	err := c.Visit(url)
	if err != nil {
		log.Error().Err(err).Str("torrentHandler", url).Msg("Error visiting torrent")
		return "", ""
	}

	return
}
