package discord

import (
	"context"
	"fmt"

	"github.com/sardanioss/httpcloak/client"
)

func (c *Client) GetMe(ctx context.Context) (*client.Response, error) {
	resp, err := c.client.Get(ctx, baseURL+"/users/@me", c.headers())
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return resp, err
}
