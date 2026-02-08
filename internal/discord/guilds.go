package discord

import (
	"context"
	"fmt"
)

type Guild struct {
	Id          string   `json:"id"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon"`
	Banner      string   `json:"banner"`
	Owner       bool     `json:"owner"`
	Permissions string   `json:"permissions"`
	Features    []string `json:"features"`
}

func (c *Client) GetGuilds(ctx context.Context) (*[]Guild, error) {
	resp, err := c.client.Get(ctx, baseURL+"/users/@me/guilds", c.headers())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var guilds []Guild
	err = resp.JSON(&guilds)
	return &guilds, err
}
