package cmd

import (
	"context"
	"cord/internal/discord"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var messagesCmd = &cobra.Command{
	Use:   "messages [channel id]",
	Short: "List Discord messages (newest first)",
	Long: fmt.Sprintf("List Discord messages\n\nAvailable fields: %s",
		strings.Join(jsonFieldNames[discord.Message](), ", ")),
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()

		count, _ := cmd.Flags().GetInt("count")
		allMessages := []discord.Message{}
		before := ""

		for len(allMessages) < count {
			messages, err := c.GetMessages(ctx, args[0], before)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			// By default discord returns 30 messages per request
			allMessages = append(allMessages, messages...)
			if len(messages) < 30 {
				break
			}
			before = messages[len(messages)-1].ID
		}

		if len(allMessages) > count {
			allMessages = allMessages[:count]
		}

		isJsonOutput, _ := cmd.Flags().GetBool("json")

		if isJsonOutput {
			fields, _ := cmd.Flags().GetStringSlice("fields")
			outputJSON(allMessages, fields)
		} else {
			for _, message := range allMessages {
				fmt.Printf("[%s] %s: %s\n", message.Timestamp, message.Author.Username, message.Content)
			}
		}

	},
}

func init() {
	messagesCmd.Flags().Bool("json", false, "output as json")
	messagesCmd.Flags().StringSlice("fields", nil, "comma separated list of fields to include in JSON response")
	messagesCmd.Flags().Int("count", 30, "amount of messages to retrieve")
	rootCmd.AddCommand(messagesCmd)
}
