package mercari

import (
	"context"
	"fmt"
)

type SearchSort string

const (
	SortScore       SearchSort = "SORT_SCORE"
	SortCreatedTime SearchSort = "SORT_CREATED_TIME"
	SortPrice       SearchSort = "SORT_PRICE"
	SortNumLikes    SearchSort = "SORT_NUM_LIKES"
)

type SearchOrder string

const (
	OrderDesc SearchOrder = "ORDER_DESC"
	OrderAsc  SearchOrder = "ORDER_ASC"
)

type SearchStatus string

const (
	StatusOnSale  SearchStatus = "STATUS_ON_SALE"
	StatusSoldOut SearchStatus = "STATUS_SOLD_OUT"
	StatusTrading SearchStatus = "STATUS_TRADING"
)

type SearchParams struct {
	Keyword        string
	Sort           SearchSort
	Order          SearchOrder
	Status         []SearchStatus
	CategoryIDs    []int
	PriceMin       int
	PriceMax       int
	ItemConditions []int
	PageToken      string
	ExcludeKeyword string
}

type searchRequest struct {
	UserID          string          `json:"userId"`
	PageSize        int             `json:"pageSize"`
	PageToken       string          `json:"pageToken"`
	SearchSessionID string          `json:"searchSessionId"`
	IndexRouting    string          `json:"indexRouting"`
	ThumbnailTypes  []any           `json:"thumbnailTypes"`
	SearchCondition searchCondition `json:"searchCondition"`
	DefaultDatasets []any           `json:"defaultDatasets"`
	ServiceFrom     string          `json:"serviceFrom"`
}

type searchCondition struct {
	Keyword          string   `json:"keyword"`
	Sort             string   `json:"sort"`
	Order            string   `json:"order"`
	Status           []string `json:"status"`
	SizeID           []int    `json:"sizeId"`
	CategoryID       []int    `json:"categoryId"`
	BrandID          []int    `json:"brandId"`
	SellerID         []any    `json:"sellerId"`
	PriceMin         int      `json:"priceMin"`
	PriceMax         int      `json:"priceMax"`
	ItemConditionID  []int    `json:"itemConditionId"`
	ShippingPayerID  []int    `json:"shippingPayerId"`
	ShippingFromArea []any    `json:"shippingFromArea"`
	ShippingMethod   []any    `json:"shippingMethod"`
	ColorID          []int    `json:"colorId"`
	HasCoupon        bool     `json:"hasCoupon"`
	Attributes       []any    `json:"attributes"`
	ItemTypes        []any    `json:"itemTypes"`
	SkuIDs           []any    `json:"skuIds"`
	ExcludeKeyword   string   `json:"excludeKeyword"`
}

type SearchResponse struct {
	Items []SearchItem `json:"items"`
	Meta  SearchMeta   `json:"meta"`
}

type SearchItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Price            int    `json:"price"`
	SellerID         string `json:"sellerId"`
	Status           string `json:"status"`
	Created          int64  `json:"created"`
	Updated          int64  `json:"updated"`
	Thumbnails       []string `json:"thumbnails"`
	ItemType         string `json:"itemType"`
	ItemConditionID  int    `json:"itemConditionId"`
	ShippingPayerID  int    `json:"shippingPayerId"`
	ShippingMethodID int    `json:"shippingMethodId"`
	CategoryID       int    `json:"categoryId"`
	IsNoPrice        bool   `json:"isNoPrice"`
}

type SearchMeta struct {
	NextPageToken string `json:"nextPageToken"`
	PrevPageToken string `json:"previousPageToken"`
	NumFound      int    `json:"numFound"`
}

func (c *Client) Search(ctx context.Context, params SearchParams) (*SearchResponse, error) {
	sessionID, err := randomHex(16)
	if err != nil {
		return nil, fmt.Errorf("generating session ID: %w", err)
	}

	statuses := make([]string, 0, len(params.Status))
	for _, s := range params.Status {
		statuses = append(statuses, string(s))
	}

	// If sold out is requested, also include trading (matches web behavior)
	for _, s := range params.Status {
		if s == StatusSoldOut {
			statuses = append(statuses, string(StatusTrading))
			break
		}
	}

	sort := params.Sort
	if sort == "" {
		sort = SortCreatedTime
	}
	order := params.Order
	if order == "" {
		order = OrderDesc
	}

	categories := params.CategoryIDs
	if categories == nil {
		categories = []int{}
	}
	conditions := params.ItemConditions
	if conditions == nil {
		conditions = []int{}
	}

	req := searchRequest{
		UserID:          "",
		PageSize:        30,
		PageToken:       params.PageToken,
		SearchSessionID: sessionID,
		IndexRouting:    "INDEX_ROUTING_UNSPECIFIED",
		ThumbnailTypes:  []any{},
		SearchCondition: searchCondition{
			Keyword:          params.Keyword,
			Sort:             string(sort),
			Order:            string(order),
			Status:           statuses,
			SizeID:           []int{},
			CategoryID:       categories,
			BrandID:          []int{},
			SellerID:         []any{},
			PriceMin:         params.PriceMin,
			PriceMax:         params.PriceMax,
			ItemConditionID:  conditions,
			ShippingPayerID:  []int{},
			ShippingFromArea: []any{},
			ShippingMethod:   []any{},
			ColorID:          []int{},
			HasCoupon:        false,
			Attributes:       []any{},
			ItemTypes:        []any{},
			SkuIDs:           []any{},
			ExcludeKeyword:   params.ExcludeKeyword,
		},
		DefaultDatasets: []any{},
		ServiceFrom:     "suruga",
	}

	url := baseURL + "/v2/entities:search"
	resp, err := c.postJSON(ctx, url, req)
	if err != nil {
		return nil, fmt.Errorf("search request: %w", err)
	}
	if resp.StatusCode != 200 {
		text, _ := resp.Text()
		return nil, fmt.Errorf("search returned status %d: %s", resp.StatusCode, text)
	}

	var result SearchResponse
	if err := resp.JSON(&result); err != nil {
		return nil, fmt.Errorf("parsing search response: %w", err)
	}

	return &result, nil
}
