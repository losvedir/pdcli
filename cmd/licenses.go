package cmd

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

var licensesCmd = &cobra.Command{
	Use:   "licenses",
	Short: "Manage licenses and license allocations.",
	Long: `Manage licenses and license allocations for your PagerDuty account.

Scoped OAuth requires: licenses.read`,
}

var licensesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List licenses",
	Long: `List the licenses associated with your account.

Scoped OAuth requires: licenses.read`,
	Example: `  pdcli licenses list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/licenses", nil, nil)
		if err != nil {
			return err
		}
		os.Stdout.Write(raw)
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
		return nil
	},
}

var licensesListAllocationsCmd = &cobra.Command{
	Use:   "list-allocations",
	Short: "List license allocations",
	Long: `List the licenses allocated to users within your account.

Scoped OAuth requires: licenses.read`,
	Example: `  pdcli licenses list-allocations
  pdcli licenses list-allocations --limit 25 --offset 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if cmd.Flags().Changed("limit") {
			limit, _ := cmd.Flags().GetInt("limit")
			q.Set("limit", fmt.Sprintf("%d", limit))
		}
		if cmd.Flags().Changed("offset") {
			offset, _ := cmd.Flags().GetInt("offset")
			q.Set("offset", fmt.Sprintf("%d", offset))
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/license_allocations", q, nil)
		if err != nil {
			return err
		}
		os.Stdout.Write(raw)
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
		return nil
	},
}

func init() {
	licensesListAllocationsCmd.Flags().Int("limit", 0, "Number of results per page")
	licensesListAllocationsCmd.Flags().Int("offset", 0, "Offset to start pagination search results")

	licensesCmd.AddCommand(licensesListCmd)
	licensesCmd.AddCommand(licensesListAllocationsCmd)
	rootCmd.AddCommand(licensesCmd)
}
