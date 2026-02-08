package discord

import (
	"github.com/sardanioss/httpcloak/client"
)

const baseURL = "https://discord.com/api/v9"

type Client struct {
	client *client.Client
	token  string
}

func NewClient(token string) *Client {
	return &Client{
		client: client.NewClient("chrome-144"),
		token:  token,
	}
}

func (c *Client) Close() {
	c.client.Close()
}

func (c *Client) headers() map[string][]string {
	return map[string][]string{
		"authorization": {c.token},
	}
}
