package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Checks the status of your authentication token",
	Run: func(_ *cobra.Command, _ []string) {
		c, err := newClient()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer c.Close()

		ctx := context.Background()

		resp, err := c.GetMe(ctx)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if resp.StatusCode != 200 {
			fmt.Println("Error:", resp.StatusCode)
			return
		}

		fmt.Println("Check successful")
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
