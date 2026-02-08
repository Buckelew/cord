package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [guild id] [query]",
	Short: "Search messages in a server",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()

		messages, err := c.GetSearchGuildMessages(ctx, args[0], args[1])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		isJsonOutput, _ := cmd.Flags().GetBool("json")

		if isJsonOutput {
			outputJSON(messages, nil)
		} else {
			for _, message := range messages {
				fmt.Println("id:", message.ID, "content:", message.Content)
			}
		}

	},
}

func init() {
	searchCmd.Flags().Bool("json", false, "output as json")
	rootCmd.AddCommand(searchCmd)
}
