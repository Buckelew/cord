package mercari

import (
	"context"
	"fmt"
	"net/url"
)

type ItemDetail struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Seller      struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"seller"`
	ItemCondition struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"item_condition"`
	ItemCategory struct {
		ID                 int    `json:"id"`
		Name               string `json:"name"`
		ParentCategoryName string `json:"parent_category_name"`
		RootCategoryName   string `json:"root_category_name"`
	} `json:"item_category"`
	ShippingPayer struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"shipping_payer"`
	Photos     []string `json:"photos"`
	Thumbnails []string `json:"thumbnails"`
	NumLikes   int      `json:"num_likes"`
	Created    int64    `json:"created"`
	Updated    int64    `json:"updated"`
}

type itemResponse struct {
	Result string     `json:"result"`
	Data   ItemDetail `json:"data"`
}

func (c *Client) GetItem(ctx context.Context, itemID string) (*ItemDetail, error) {
	reqURL := baseURL + "/items/get?id=" + url.QueryEscape(itemID)
	resp, err := c.getJSON(ctx, reqURL)
	if err != nil {
		return nil, fmt.Errorf("item request: %w", err)
	}
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("item %s not found", itemID)
	}
	if resp.StatusCode != 200 {
		text, _ := resp.Text()
		return nil, fmt.Errorf("item request returned status %d: %s", resp.StatusCode, text)
	}

	var result itemResponse
	if err := resp.JSON(&result); err != nil {
		return nil, fmt.Errorf("parsing item response: %w", err)
	}

	return &result.Data, nil
}
