package cmd

import (
	"context"
	"net/url"
	"os"
	"strconv"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

var extensionSchemasCmd = &cobra.Command{
	Use:   "extension-schemas",
	Short: "Retrieve Extension Schemas (extension vendors).",
	Long: `Extension Schemas describe the capabilities of extension vendors — third-party
tools and services that can receive PagerDuty webhook events.

Scoped OAuth requires: extension_schemas.read`,
}

func extensionSchemasOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// GET /extension_schemas — List extension schemas
// ---------------------------------------------------------------------------

var extensionSchemasListCmd = &cobra.Command{
	Use:   "list",
	Short: "List extension schemas",
	Long: `List all extension schemas (extension vendors) available in your account.

Scoped OAuth requires: extension_schemas.read

Examples:
  pdcli extension-schemas list
  pdcli extension-schemas list --limit 25 --offset 50
  pdcli extension-schemas list --total`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetInt("limit"); cmd.Flags().Changed("limit") {
			q.Set("limit", strconv.Itoa(v))
		}
		if v, _ := cmd.Flags().GetInt("offset"); cmd.Flags().Changed("offset") {
			q.Set("offset", strconv.Itoa(v))
		}
		if v, _ := cmd.Flags().GetBool("total"); v {
			q.Set("total", "true")
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/extension_schemas", q, nil)
		if err != nil {
			return err
		}
		extensionSchemasOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /extension_schemas/{id} — Get an extension vendor
// ---------------------------------------------------------------------------

var extensionSchemasGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an extension vendor",
	Long: `Get details about a specific extension schema (extension vendor) by ID.

Scoped OAuth requires: extension_schemas.read

Example:
  pdcli extension-schemas get PGP60AV`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/extension_schemas/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		extensionSchemasOutput(raw)
		return nil
	},
}

func init() {
	lf := extensionSchemasListCmd.Flags()
	lf.Int("limit", 0, "The number of results per page")
	lf.Int("offset", 0, "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")

	extensionSchemasCmd.AddCommand(extensionSchemasListCmd)
	extensionSchemasCmd.AddCommand(extensionSchemasGetCmd)
	rootCmd.AddCommand(extensionSchemasCmd)
}
