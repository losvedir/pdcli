package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

var abilitiesCmd = &cobra.Command{
	Use:   "abilities",
	Short: `Describes your account's abilities by feature name.`,
	Long: `Describes your account's abilities by feature name. For example "teams".

An ability may be available to your account based on things like your pricing
plan or account state.

Scoped OAuth requires: abilities.read`,
}

var abilitiesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List abilities",
	Long:  `List all of your account's abilities, by name.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/abilities", nil, nil)
		if err != nil {
			return err
		}
		os.Stdout.Write(raw)
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			os.Stdout.Write([]byte("\n"))
		}
		return nil
	},
}

var abilitiesTestCmd = &cobra.Command{
	Use:   "test <ability>",
	Short: "Test an ability",
	Long: `Test whether your account has a given ability.

Exits 0 if the account has the ability, 1 if it does not.

Example:
  pdcli abilities test teams`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		_, err := client.DoRaw(context.Background(), "GET", "/abilities/"+args[0], nil, nil)
		if err == nil {
			fmt.Printf("yes: account has ability %q\n", args[0])
			return nil
		}
		var apiErr *pd.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			fmt.Printf("no: account does not have ability %q\n", args[0])
			os.Exit(1)
		}
		return err
	},
}

func init() {
	abilitiesCmd.AddCommand(abilitiesListCmd)
	abilitiesCmd.AddCommand(abilitiesTestCmd)
	rootCmd.AddCommand(abilitiesCmd)
}
