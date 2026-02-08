package cmd

import (
	"cord/internal/config"
	"cord/internal/discord"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cord",
	Short: "A CLI tool for interacting with Discord",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func newClient() (*discord.Client, error) {
	token, err := config.GetToken()
	if err != nil {
		return nil, fmt.Errorf("retrieving auth token: %w", err)
	}
	return discord.NewClient(token), nil
}

func printJSON(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(data))
}
