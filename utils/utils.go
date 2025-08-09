package utils

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
)

var client = &http.Client{}

func PanicIfErr(e error) {
	if e != nil {
		panic("Error: " + e.Error())
	}
}

func GetRequest(url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func PostRequest(url string, headers map[string]string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return res, nil
}

type ServiceStatus struct {
	Name   string
	Status bool
}

func FormatServiceStatusTable(services []ServiceStatus) string {
	if len(services) == 0 {
		return "No services to display."
	}

	var table strings.Builder

	// Table header
	table.WriteString(fmt.Sprintf("| %-20s | %-5s |\n", "Service", "Status"))
	table.WriteString(fmt.Sprintf("| %-20s | %-5s |\n", strings.Repeat("-", 20), strings.Repeat("-", 6)))

	// Table rows
	for _, service := range services {
		status := "❌ Down"
		if service.Status {
			status = "✅ Up"
		}
		table.WriteString(fmt.Sprintf("| %-20s | %-5s |\n", service.Name, status))
	}

	return table.String()
}
