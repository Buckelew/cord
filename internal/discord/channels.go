package discord

import (
	"context"
	"fmt"
)

type PermissionOverwrite struct {
	ID    string `json:"id"`
	Type  int    `json:"type"`
	Allow string `json:"allow"`
	Deny  string `json:"deny"`
}

type IconEmoji struct {
	ID   *string `json:"id"`
	Name string  `json:"name"`
}

type Channel struct {
	ID                   string                `json:"id"`
	Type                 int                   `json:"type"`
	Name                 string                `json:"name"`
	Position             int                   `json:"position"`
	ParentID             *string               `json:"parent_id"`
	Topic                *string               `json:"topic"`
	NSFW                 bool                  `json:"nsfw"`
	LastMessageID        *string               `json:"last_message_id"`
	LastPinTimestamp     *string               `json:"last_pin_timestamp"`
	GuildID              string                `json:"guild_id"`
	RateLimitPerUser     int                   `json:"rate_limit_per_user"`
	Flags                int                   `json:"flags"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites"`
	IconEmoji            *IconEmoji            `json:"icon_emoji"`
	ThemeColor           *int                  `json:"theme_color"`
}

func (c *Client) GetChannels(ctx context.Context, guildID string) (*[]Channel, error) {
	resp, err := c.client.Get(ctx, baseURL+"/guilds/"+guildID+"/channels", c.headers())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var channels []Channel
	err = resp.JSON(&channels)
	return &channels, err
}
