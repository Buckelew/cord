package discord

import (
	"context"
	"fmt"
	"net/url"
)

type Guild struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Icon        string   `json:"icon"`
	Banner      string   `json:"banner"`
	Owner       bool     `json:"owner"`
	Permissions string   `json:"permissions"`
	Features    []string `json:"features"`
}

type GuildMessage struct {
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
	Pinned          bool     `json:"pinned"`
	MentionEveryone bool     `json:"mention_everyone"`
	TTS             bool     `json:"tts"`
	Hit             bool     `json:"hit"`
}

type SearchGuildMessagesResponse struct {
	AnalyticsID              string           `json:"analytics_id"`
	Messages                 [][]GuildMessage `json:"messages"`
	DoingDeepHistoricalIndex bool             `json:"doing_deep_historical_index"`
	TotalResults             int              `json:"total_results"`
}

func (c *Client) GetGuilds(ctx context.Context) ([]Guild, error) {
	resp, err := c.client.Get(ctx, baseURL+"/users/@me/guilds", c.headers())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var guilds []Guild
	err = resp.JSON(&guilds)
	return guilds, err
}

func (c *Client) GetSearchGuildMessages(ctx context.Context, guildID string, query string) ([]GuildMessage, error) {
	resp, err := c.client.Get(ctx, baseURL+"/guilds/"+guildID+"/messages/search?content="+url.QueryEscape(query), c.headers())
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var parsedResponse SearchGuildMessagesResponse
	err = resp.JSON(&parsedResponse)
	if err != nil {
		return nil, err
	}

	var messages []GuildMessage
	for _, group := range parsedResponse.Messages {
		messages = append(messages, group...)
	}
	return messages, nil
}
