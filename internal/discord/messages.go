package discord

import (
	"context"
	"fmt"
)

type Author struct {
	ID                   string  `json:"id"`
	Username             string  `json:"username"`
	Avatar               *string `json:"avatar"`
	Discriminator        string  `json:"discriminator"`
	PublicFlags          int     `json:"public_flags"`
	Flags                int     `json:"flags"`
	Banner               *string `json:"banner"`
	AccentColor          *int    `json:"accent_color"`
	GlobalName           *string `json:"global_name"`
	AvatarDecorationData *any    `json:"avatar_decoration_data"`
	Collectibles         *any    `json:"collectibles"`
	DisplayNameStyles    *any    `json:"display_name_styles"`
	BannerColor          *string `json:"banner_color"`
	Clan                 *any    `json:"clan"`
	PrimaryGuild         *any    `json:"primary_guild"`
}

type Message struct {
	ID              string   `json:"id"`
	Type            int      `json:"type"`
	Content         string   `json:"content"`
	ChannelID       string   `json:"channel_id"`
	Timestamp       string   `json:"timestamp"`
	EditedTimestamp *string  `json:"edited_timestamp"`
	Flags           int      `json:"flags"`
	Author          Author   `json:"author"`
	Mentions        []Author `json:"mentions"`
	MentionRoles    []string `json:"mention_roles"`
	Attachments     []any    `json:"attachments"`
	Embeds          []any    `json:"embeds"`
	Components      []any    `json:"components"`
}

func (c *Client) GetMessages(ctx context.Context, channelID string, before string) ([]Message, error) {
	beforeQueryParam := ""
	if before != "" {
		beforeQueryParam = fmt.Sprintf("?before=%s", before)
	}
	resp, err := c.client.Get(ctx, baseURL+"/channels/"+channelID+"/messages"+beforeQueryParam, c.headers())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	var messages []Message
	err = resp.JSON(&messages)
	return messages, err
}
