package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var itemCmd = &cobra.Command{
	Use:   "item [id]",
	Short: "Get details for a specific Mercari item",
	Long: `Fetch and display detailed information about a Mercari listing.

Examples:
  cari item m12345678
  cari item m12345678 --json`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		itemID := args[0]

		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()
		item, err := c.GetItem(ctx, itemID)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		isJSON, _ := cmd.Flags().GetBool("json")
		if isJSON {
			outputJSON(item)
			return
		}

		fmt.Printf("Name:        %s\n", item.Name)
		fmt.Printf("ID:          %s\n", item.ID)
		fmt.Printf("Price:       ¥%d\n", item.Price)
		fmt.Printf("Status:      %s\n", item.Status)
		if item.ItemCondition.Name != "" {
			fmt.Printf("Condition:   %s\n", item.ItemCondition.Name)
		}
		if item.ItemCategory.Name != "" {
			category := item.ItemCategory.Name
			if item.ItemCategory.RootCategoryName != "" && item.ItemCategory.RootCategoryName != item.ItemCategory.Name {
				category = item.ItemCategory.RootCategoryName + " > " + category
			}
			fmt.Printf("Category:    %s\n", category)
		}
		if item.Seller.Name != "" {
			fmt.Printf("Seller:      %s\n", item.Seller.Name)
		}
		if item.ShippingPayer.Name != "" {
			fmt.Printf("Shipping:    %s\n", item.ShippingPayer.Name)
		}
		fmt.Printf("Likes:       %d\n", item.NumLikes)
		if item.Created > 0 {
			fmt.Printf("Listed:      %s\n", time.Unix(item.Created, 0).Format("2006-01-02 15:04"))
		}
		if item.Description != "" {
			fmt.Printf("\nDescription:\n%s\n", item.Description)
		}
	},
}

func init() {
	itemCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(itemCmd)
}
