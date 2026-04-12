package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pdcli",
	Short: "pdcli is a command line tool for the PagerDuty API",
	Long: `pdcli is a CLI for interacting with the PagerDuty API.

Authentication is read from the PAGERDUTY_TOKEN environment variable.
Create a personal REST API key at https://app.pagerduty.com/api_keys.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// requireToken returns the PagerDuty API token from the environment
// or exits with an error if it is not set.
func requireToken() string {
	token := os.Getenv("PAGERDUTY_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "error: PAGERDUTY_TOKEN environment variable is not set")
		os.Exit(1)
	}
	return token
}
