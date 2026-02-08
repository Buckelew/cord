package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var channelsCmd = &cobra.Command{
	Use:   "channels [guild id]",
	Short: "List Discord channels",
	Run: func(cmd *cobra.Command, args []string) {
		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()

		channels, err := c.GetChannels(ctx, args[0])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		isJsonOutput, _ := cmd.Flags().GetBool("json")

		if isJsonOutput {
			outputJSON(channels, nil)
		} else {
			for _, channel := range channels {
				fmt.Println("id:", channel.ID, "name:", channel.Name)
			}
		}

	},
}

func init() {
	channelsCmd.Flags().Bool("json", false, "output as json")
	rootCmd.AddCommand(channelsCmd)
}
