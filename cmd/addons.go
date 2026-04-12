package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

// Add-ons — PagerDuty OpenAPI spec tag "Add-ons".

var addonsCmd = &cobra.Command{
	Use:   "addons",
	Short: "Manage PagerDuty Add-ons.",
	Long: `Add-ons are pieces of functionality that developers can write to insert new
functionality into PagerDuty's UI. Given a configuration containing a src
parameter, that URL will be embedded in an iframe on a page available to users
from a drop-down menu.`,
}

func addonsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// addonsBuildBody constructs the {"addon": {...}} request body for install/update.
func addonsBuildBody(cmd *cobra.Command) ([]byte, error) {
	addonType, _ := cmd.Flags().GetString("type")
	name, _ := cmd.Flags().GetString("name")
	src, _ := cmd.Flags().GetString("src")

	body := map[string]any{
		"addon": map[string]any{
			"type": addonType,
			"name": name,
			"src":  src,
		},
	}
	return json.Marshal(body)
}

// ---------------------------------------------------------------------------
// GET /addons — List installed Add-ons
// ---------------------------------------------------------------------------

var addonsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed Add-ons",
	Long: `List all of the Add-ons installed on your account.

Scoped OAuth requires: addons.read

Examples:
  pdcli addons list
  pdcli addons list --filter full_page_addon
  pdcli addons list --service-ids P393ZNQ,PXYZ123 --include services`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("offset"); v != "" {
			q.Set("offset", v)
		}
		if v, _ := cmd.Flags().GetBool("total"); v {
			q.Set("total", "true")
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("service-ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("service_ids[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("filter"); v != "" {
			q.Set("filter", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/addons", q, nil)
		if err != nil {
			return err
		}
		addonsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /addons — Install an Add-on
// ---------------------------------------------------------------------------

var addonsInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install an Add-on",
	Long: `Install an Add-on for your account.

Given a configuration containing a src parameter, that URL will be embedded in
an iframe on a page that's available to users from a drop-down menu.

Scoped OAuth requires: addons.write

Examples:
  pdcli addons install \
    --type full_page_addon \
    --name "Internal Status Page" \
    --src https://intranet.example.com/status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := addonsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/addons", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		addonsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /addons/{id} — Get an Add-on
// ---------------------------------------------------------------------------

var addonsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an Add-on",
	Long: `Get details about an existing Add-on.

Scoped OAuth requires: addons.read

Example:
  pdcli addons get PXYZ123`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/addons/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		addonsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /addons/{id} — Delete an Add-on
// ---------------------------------------------------------------------------

var addonsDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Add-on",
	Long: `Remove an existing Add-on.

Scoped OAuth requires: addons.write

Example:
  pdcli addons delete PXYZ123`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/addons/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		addonsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /addons/{id} — Update an Add-on
// ---------------------------------------------------------------------------

var addonsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Add-on",
	Long: `Update an existing Add-on.

Scoped OAuth requires: addons.write

Example:
  pdcli addons update PXYZ123 \
    --type full_page_addon \
    --name "Internal Status Page" \
    --src https://intranet.example.com/status`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := addonsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/addons/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		addonsOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := addonsListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")
	lf.StringSlice("include", nil, "Additional models to include in the response (services)")
	lf.StringSlice("service-ids", nil, "Show only Add-ons for the given service IDs")
	lf.String("filter", "", "Show only Add-ons of the given type: full_page_addon, incident_show_addon")

	// install flags
	inf := addonsInstallCmd.Flags()
	inf.String("type", "", "Add-on type: full_page_addon or incident_show_addon (required)")
	inf.String("name", "", "The name of the Add-on (required)")
	inf.String("src", "", "The source URL to display in a frame in the PagerDuty UI; HTTPS required (required)")
	_ = addonsInstallCmd.MarkFlagRequired("type")
	_ = addonsInstallCmd.MarkFlagRequired("name")
	_ = addonsInstallCmd.MarkFlagRequired("src")

	// update flags
	uf := addonsUpdateCmd.Flags()
	uf.String("type", "", "Add-on type: full_page_addon or incident_show_addon (required)")
	uf.String("name", "", "The name of the Add-on (required)")
	uf.String("src", "", "The source URL to display in a frame in the PagerDuty UI; HTTPS required (required)")
	_ = addonsUpdateCmd.MarkFlagRequired("type")
	_ = addonsUpdateCmd.MarkFlagRequired("name")
	_ = addonsUpdateCmd.MarkFlagRequired("src")

	addonsCmd.AddCommand(addonsListCmd)
	addonsCmd.AddCommand(addonsInstallCmd)
	addonsCmd.AddCommand(addonsGetCmd)
	addonsCmd.AddCommand(addonsDeleteCmd)
	addonsCmd.AddCommand(addonsUpdateCmd)
	rootCmd.AddCommand(addonsCmd)
}
