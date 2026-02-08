package cmd

import (
	"cord/internal/config"
	"cord/internal/discord"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"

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

func jsonFieldNames[T any]() []string {
	t := reflect.TypeFor[T]()
	var names []string
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		if tag != "" && tag != "-" {
			names = append(names, strings.Split(tag, ",")[0])
		}
	}
	return names
}

func outputJSON(v any, fields []string) {
	if len(fields) == 0 {
		data, err := json.Marshal(v)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(string(data))
		return
	}

	data, err := json.Marshal(v)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	var maps []map[string]any
	err = json.Unmarshal(data, &maps)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	filtered := make([]map[string]any, len(maps))
	for i, obj := range maps {
		m := make(map[string]any)
		for _, f := range fields {
			if val, ok := obj[f]; ok {
				m[f] = val
			}
		}
		filtered[i] = m
	}

	out, err := json.Marshal(filtered)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(out))
}
