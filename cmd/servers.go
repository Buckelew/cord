package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var serversCmd = &cobra.Command{
	Use:   "servers",
	Short: "List Discord servers (guilds)",
	Run: func(cmd *cobra.Command, args []string) {
		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()

		guilds, err := c.GetGuilds(ctx)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		isJsonOutput, _ := cmd.Flags().GetBool("json")

		if isJsonOutput {
			guildsJson, err := json.Marshal(guilds)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			fmt.Println(string(guildsJson))
		} else {
			for _, g := range *guilds {
				fmt.Println("id:", g.Id, "name:", g.Name)
			}
		}

	},
}

func init() {
	serversCmd.Flags().Bool("json", false, "output as json")
	rootCmd.AddCommand(serversCmd)
}
