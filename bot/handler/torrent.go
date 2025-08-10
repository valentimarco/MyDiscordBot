package handler

import (
	"discordBot/utils"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/gocolly/colly/v2"
	"github.com/rs/zerolog/log"
	"io"
	"regexp"
	"strings"
)

var torrentRegex = regexp.MustCompile(`https://(\w+.)*nyaa.si/view/\d+`)
var RoleRegex = regexp.MustCompile(`<@&\d+>`)

func TorrentHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	if !torrentRegex.MatchString(m.Content) {
		log.Info().Str("handler", "TorrentHandler").Msg("Message doesn't contain nyaa link")
		return
	}

	for _, message := range torrentRegex.FindAllString(m.Content, -1) {

		log.Info().Str("handler", "TorrentHandler").Msg(message)

		title, torrent, magnet := crawler(message)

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

		log.Info().Msgf("Torrent short url: %s", shorturl)
		log.Info().Msgf("Torrent Title: %s", title)

		_, err = s.ChannelMessageSendComplex(
			m.ChannelID,
			&discordgo.MessageSend{
				Flags: discordgo.MessageFlagsIsComponentsV2,
				Components: []discordgo.MessageComponent{
					discordgo.Container{
						Components: []discordgo.MessageComponent{
							discordgo.TextDisplay{Content: fmt.Sprintf("[%s](%s)", title, message)},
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
			log.Error().Err(err).Str("Handler", "TorrentHandler").Msg("Error sending message")
			return
		}
	}

	var role string
	if RoleRegex.MatchString(m.Content) {
		role = RoleRegex.FindString(m.Content)
		_, err := s.ChannelMessageSend(m.ChannelID, role)
		if err != nil {
			log.Error().Err(err).Str("handler", "TorrentHandler").Msg("Failed to send message")
			return
		}
	}
}

func crawler(url string) (title, torrent, magnet string) {
	c := colly.NewCollector()

	c.OnHTML("div.panel-footer", func(e *colly.HTMLElement) {
		torrent = "https://nyaa.si" + e.ChildAttr("a", "href")
		magnet = e.ChildAttr("a.card-footer-item", "href")
	})

	c.OnHTML("html", func(e *colly.HTMLElement) {
		successDiv := e.DOM.Find("div.panel.panel-success")
		defaultDiv := e.DOM.Find("div.panel.panel-default")
		dangerDiv := e.DOM.Find("div.panel.panel-danger")
		switch {
		case successDiv.Length() > 0:
			title = e.ChildText("h3")
			break

		case defaultDiv.Length() > 0:
			title = e.ChildText("h3.panel-title")
			break
		case dangerDiv.Length() > 0:
			title = e.ChildText("h3")
		}

	})

	c.OnError(func(_ *colly.Response, err error) {
		log.Error().Err(err).Str("torrentHandler", url).Msg("Error crawling torrent")
	})

	err := c.Visit(url)
	if err != nil {
		log.Error().Err(err).Str("torrentHandler", url).Msg("Error visiting torrent")
		return "", "", ""
	}

	title = strings.Split(title, "\n\t")[0]
	return
}
