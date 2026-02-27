package mercari

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"

	"github.com/sardanioss/httpcloak/client"
)

const baseURL = "https://api.mercari.jp"

type Client struct {
	client *client.Client
	key    *ecdsa.PrivateKey
	uuid   string
}

func NewClient() (*Client, error) {
	key, err := generateKey()
	if err != nil {
		return nil, fmt.Errorf("generating ECDSA key: %w", err)
	}

	uuid, err := randomHex(16)
	if err != nil {
		return nil, fmt.Errorf("generating UUID: %w", err)
	}

	return &Client{
		client: client.NewClient("chrome-144"),
		key:    key,
		uuid:   uuid,
	}, nil
}

func (c *Client) Close() {
	c.client.Close()
}

func (c *Client) headers(url, method string) (map[string][]string, error) {
	dpop, err := generateDPoP(url, method, c.key, c.uuid)
	if err != nil {
		return nil, fmt.Errorf("generating DPoP: %w", err)
	}

	return map[string][]string{
		"x-platform":   {"web"},
		"dpop":         {dpop},
		"content-type": {"application/json"},
	}, nil
}

func (c *Client) postJSON(ctx context.Context, url string, body any) (*client.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling request body: %w", err)
	}

	headers, err := c.headers(url, "POST")
	if err != nil {
		return nil, err
	}

	return c.client.Post(ctx, url, bytes.NewReader(data), headers)
}

func (c *Client) getJSON(ctx context.Context, url string) (*client.Response, error) {
	headers, err := c.headers(url, "GET")
	if err != nil {
		return nil, err
	}

	return c.client.Get(ctx, url, headers)
}
