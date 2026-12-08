package ntfy

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

const requestTimeout = 5 * time.Second

var httpClient = &http.Client{Timeout: requestTimeout}

type Client struct {
	Url        string
	AuthHeader string
}

func NewClient(baseUrl string, topic string, token string) *Client {
	client := &Client{
		Url: fmt.Sprintf("%s/%s", strings.TrimSuffix(baseUrl, "/"), topic),
	}
	if token != "" {
		client.AuthHeader = fmt.Sprintf("Bearer %s", token)
	}

	return client
}

func (c Client) SendOccupationNotification(occupied bool) {
	var message string
	if occupied {
		message = "Bathroom is occupied 🚽"
	} else {
		message = "Bathroom is not occupied 😃"
	}

	req, err := http.NewRequest("POST", c.Url, strings.NewReader(message))
	if err != nil {
		log.Printf("ntfy: error building request for %s: %v\n", c.Url, err)
		return
	}
	if c.AuthHeader != "" {
		req.Header.Set("Authorization", c.AuthHeader)
	}

	log.Printf("ntfy: sending %q to %s\n", message, c.Url)

	start := time.Now()
	resp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("ntfy: error sending notification: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		log.Printf("ntfy: notification rejected: %s: %s\n", resp.Status, strings.TrimSpace(string(body)))
		return
	}

	log.Printf("ntfy: notification sent in %s\n", time.Since(start).Round(time.Millisecond))
}
