package cmd

import (
	"context"
	"cord/internal/mercari"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search for items on Mercari",
	Long: `Search for items on Mercari by keyword.

Examples:
  cari search "one piece"
  cari search "nintendo switch" --min-price 100 --max-price 300
  cari search "jordan 1" --status on_sale --sort price_asc
  cari search "pokemon cards" --condition 1 --sort newest`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.Join(args, " ")

		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		params := mercari.SearchParams{
			Keyword: query,
		}

		// Sort
		sortFlag, _ := cmd.Flags().GetString("sort")
		switch sortFlag {
		case "newest", "new", "":
			params.Sort = mercari.SortCreatedTime
			params.Order = mercari.OrderDesc
		case "oldest":
			params.Sort = mercari.SortCreatedTime
			params.Order = mercari.OrderAsc
		case "price_asc", "price-asc", "cheapest":
			params.Sort = mercari.SortPrice
			params.Order = mercari.OrderAsc
		case "price_desc", "price-desc", "expensive":
			params.Sort = mercari.SortPrice
			params.Order = mercari.OrderDesc
		case "likes", "popular":
			params.Sort = mercari.SortNumLikes
			params.Order = mercari.OrderDesc
		case "relevant", "relevance":
			params.Sort = mercari.SortScore
			params.Order = mercari.OrderDesc
		default:
			fmt.Printf("Unknown sort: %s (options: newest, oldest, price_asc, price_desc, likes, relevant)\n", sortFlag)
			return
		}

		// Status
		statusFlag, _ := cmd.Flags().GetString("status")
		switch statusFlag {
		case "on_sale", "sale", "available":
			params.Status = []mercari.SearchStatus{mercari.StatusOnSale}
		case "sold", "sold_out":
			params.Status = []mercari.SearchStatus{mercari.StatusSoldOut}
		case "all", "":
			// no filter
		default:
			fmt.Printf("Unknown status: %s (options: on_sale, sold, all)\n", statusFlag)
			return
		}

		// Price
		params.PriceMin, _ = cmd.Flags().GetInt("min-price")
		params.PriceMax, _ = cmd.Flags().GetInt("max-price")

		// Category
		categoryIDs, _ := cmd.Flags().GetIntSlice("category")
		if len(categoryIDs) > 0 {
			params.CategoryIDs = categoryIDs
		}

		// Condition
		conditionIDs, _ := cmd.Flags().GetIntSlice("condition")
		if len(conditionIDs) > 0 {
			params.ItemConditions = conditionIDs
		}

		// Exclude
		exclude, _ := cmd.Flags().GetString("exclude")
		params.ExcludeKeyword = exclude

		// Page token for pagination
		params.PageToken, _ = cmd.Flags().GetString("page")

		ctx := context.Background()
		result, err := c.Search(ctx, params)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		isJSON, _ := cmd.Flags().GetBool("json")
		if isJSON {
			outputJSON(result)
			return
		}

		fmt.Printf("Found %d results\n\n", result.Meta.NumFound)

		for i, item := range result.Items {
			printItem(i+1, item)
		}

		if result.Meta.NextPageToken != "" {
			fmt.Printf("\nMore results available. Use --page %q to see next page.\n", result.Meta.NextPageToken)
		}
	},
}

func printItem(n int, item mercari.SearchItem) {
	price := fmt.Sprintf("¥%d", item.Price)
	if item.IsNoPrice {
		price = "No price"
	}

	status := item.Status
	switch status {
	case "ITEM_STATUS_ON_SALE":
		status = "On Sale"
	case "ITEM_STATUS_SOLD_OUT":
		status = "Sold"
	case "ITEM_STATUS_TRADING":
		status = "Trading"
	}

	condition := conditionName(item.ItemConditionID)

	created := ""
	if item.Created > 0 {
		created = time.Unix(item.Created, 0).Format("2006-01-02")
	}

	fmt.Printf("%d. %s\n", n, item.Name)
	fmt.Printf("   ID: %s  Price: %s  Status: %s\n", item.ID, price, status)
	if condition != "" {
		fmt.Printf("   Condition: %s", condition)
	}
	if created != "" {
		if condition != "" {
			fmt.Printf("  Listed: %s", created)
		} else {
			fmt.Printf("   Listed: %s", created)
		}
	}
	if condition != "" || created != "" {
		fmt.Println()
	}
	fmt.Println()
}

func conditionName(id int) string {
	switch id {
	case 1:
		return "New"
	case 2:
		return "Like New"
	case 3:
		return "Good"
	case 4:
		return "Fair"
	case 5:
		return "Poor"
	case 6:
		return "Very Poor"
	default:
		return ""
	}
}

func init() {
	searchCmd.Flags().String("sort", "newest", "Sort order: newest, oldest, price_asc, price_desc, likes, relevant")
	searchCmd.Flags().String("status", "", "Filter by status: on_sale, sold, all (default: all)")
	searchCmd.Flags().Int("min-price", 0, "Minimum price filter")
	searchCmd.Flags().Int("max-price", 0, "Maximum price filter")
	searchCmd.Flags().IntSlice("category", nil, "Category IDs to filter by")
	searchCmd.Flags().IntSlice("condition", nil, "Item condition IDs (1=New, 2=Like New, 3=Good, 4=Fair, 5=Poor)")
	searchCmd.Flags().String("exclude", "", "Keywords to exclude from results")
	searchCmd.Flags().String("page", "", "Page token for pagination")
	searchCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(searchCmd)
}
