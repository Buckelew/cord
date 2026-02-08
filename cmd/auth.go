package cmd

import (
	"cord/internal/config"
	"fmt"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth [token]",
	Short: "Saves authentication token",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		err := config.SaveToken(args[0])
		if err != nil {
			fmt.Printf("Error saving token: %v\n", err)
			return
		}

		fmt.Printf("Token saved")
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
}
