package discord

import (
	"context"

	"github.com/sardanioss/httpcloak/client"
)

func (c *Client) GetMe(ctx context.Context) (*client.Response, error) {
	resp, err := c.client.Get(ctx, baseURL+"/users/@me", c.headers())
	return resp, err
}
