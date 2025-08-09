package services

import (
	"discordBot/utils"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/rs/zerolog/log"
	"net/http"
)

const (
	Tunnel          string = "tunnel"
	LocalProcessing        = "local-processing"
	Redirect               = "redirect"
	Picker                 = "picker"
	Error                  = "error"
)

var CobaltUrl string
var ApiKey string

type CobaltResponse struct {
	Status   string `json:"status"`
	Url      string `json:"url"`
	FileName string `json:"filename"`
}

type CobaltRequest struct {
	Url string `json:"url"`
}

func HealthCheck() bool {
	res, err := http.Get(CobaltUrl)
	if err != nil || res.StatusCode != 200 {
		log.Error().Err(err).Msg("Health check failed")
		return false
	}
	return true
}

func DownloadVideo(data CobaltRequest) (*CobaltResponse, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	log.Info().Str("service", "cobalt").Msgf("Downloading video from %s", data.Url)

	res, err := utils.PostRequest(CobaltUrl, map[string]string{
		"Content-Type":  "application/json",
		"Accept":        "application/json",
		"Authorization": ApiKey,
	}, jsonData)

	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		errmsg := fmt.Sprintf("Error when downloading video: %s", res.Status)
		log.Error().Str("service", "cobalt").Msg(errmsg)
		return nil, errors.New(errmsg)
	}

	var response CobaltResponse
	err = json.NewDecoder(res.Body).Decode(&response)
	defer res.Body.Close()
	if err != nil {
		return nil, err
	}

	return &response, nil

}
