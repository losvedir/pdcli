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

// Alert Grouping Settings — PagerDuty OpenAPI spec tag "Alert Grouping Settings".

var alertGroupingSettingsCmd = &cobra.Command{
	Use:   "alert-grouping-settings",
	Short: "Manage Alert Grouping Settings.",
	Long: `Alert Grouping Settings allow you to configure how alerts in services are
grouped together into incidents.`,
}

func alertGroupingSettingsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// alertGroupingSettingsBuildBody constructs the {"alert_grouping_setting": {...}}
// request body for create/update.
func alertGroupingSettingsBuildBody(cmd *cobra.Command) ([]byte, error) {
	typ, _ := cmd.Flags().GetString("type")
	setting := map[string]any{
		"type": typ,
	}
	if v, _ := cmd.Flags().GetString("name"); v != "" {
		setting["name"] = v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		setting["description"] = v
	}
	if v, _ := cmd.Flags().GetStringSlice("service-ids"); len(v) > 0 {
		services := make([]map[string]string, 0, len(v))
		for _, id := range v {
			services = append(services, map[string]string{"id": id})
		}
		setting["services"] = services
	}

	config := map[string]any{}
	if cmd.Flags().Changed("time-window") {
		v, _ := cmd.Flags().GetInt("time-window")
		config["time_window"] = v
	}
	if cmd.Flags().Changed("timeout") {
		v, _ := cmd.Flags().GetInt("timeout")
		config["timeout"] = v
	}
	if cmd.Flags().Changed("aggregate") {
		v, _ := cmd.Flags().GetString("aggregate")
		config["aggregate"] = v
	}
	if cmd.Flags().Changed("fields") {
		v, _ := cmd.Flags().GetStringSlice("fields")
		config["fields"] = v
	}
	if cmd.Flags().Changed("iag-fields") {
		v, _ := cmd.Flags().GetStringSlice("iag-fields")
		config["iag_fields"] = v
	}
	if len(config) > 0 {
		setting["config"] = config
	}

	body := map[string]any{"alert_grouping_setting": setting}
	return json.Marshal(body)
}

// alertGroupingSettingsAddBodyFlags registers the shared flag set used by
// create and update.
func alertGroupingSettingsAddBodyFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("type", "", "Grouping type: content_based, content_based_intelligent, intelligent, time (required)")
	f.String("name", "", "Short name for the setting")
	f.String("description", "", "Longer description of the setting")
	f.StringSlice("service-ids", nil, "IDs of services the setting applies to (content_based_intelligent allows only one)")
	f.Int("time-window", 0, "Rolling window in seconds between alerts (content_based, content_based_intelligent, intelligent)")
	f.Int("timeout", 0, "Grouping duration in minutes; 0 to group until resolved (time type only)")
	f.String("aggregate", "", "Match 'all' or 'any' of the specified fields (content_based types)")
	f.StringSlice("fields", nil, "Alert fields to group on (content_based types)")
	f.StringSlice("iag-fields", nil, "Fields to intelligently group on (intelligent type)")
}

// ---------------------------------------------------------------------------
// GET /alert_grouping_settings — List alert grouping settings
// ---------------------------------------------------------------------------

var alertGroupingSettingsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List alert grouping settings",
	Long: `List all of your alert grouping settings including both single service
settings and global content based settings.

Scoped OAuth requires: services.read

Examples:
  pdcli alert-grouping-settings list
  pdcli alert-grouping-settings list --service-ids P0KJZ0A,PA15YRT
  pdcli alert-grouping-settings list --limit 50 --total`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("after"); v != "" {
			q.Set("after", v)
		}
		if v, _ := cmd.Flags().GetString("before"); v != "" {
			q.Set("before", v)
		}
		if v, _ := cmd.Flags().GetBool("total"); v {
			q.Set("total", "true")
		}
		if v, _ := cmd.Flags().GetStringSlice("service-ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("service_ids[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/alert_grouping_settings", q, nil)
		if err != nil {
			return err
		}
		alertGroupingSettingsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /alert_grouping_settings — Create an Alert Grouping Setting
// ---------------------------------------------------------------------------

var alertGroupingSettingsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Alert Grouping Setting",
	Long: `Create a new Alert Grouping Setting.

Configuration flags depend on --type:
  content_based, content_based_intelligent — --aggregate, --fields, --time-window
  intelligent                                — --time-window, --iag-fields
  time                                       — --timeout

Scoped OAuth requires: services.write

Examples:
  # Content-based grouping over a 15 minute window
  pdcli alert-grouping-settings create \
    --type content_based \
    --name "Payments content grouping" \
    --service-ids P0KJZ0A \
    --aggregate all \
    --fields summary,component,custom_details.host \
    --time-window 900

  # Time-based grouping on a single service
  pdcli alert-grouping-settings create \
    --type time \
    --name "Checkout time grouping" \
    --service-ids PA15YRT \
    --timeout 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := alertGroupingSettingsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/alert_grouping_settings", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		alertGroupingSettingsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /alert_grouping_settings/{id} — Get an Alert Grouping Setting
// ---------------------------------------------------------------------------

var alertGroupingSettingsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an Alert Grouping Setting",
	Long: `Get an existing Alert Grouping Setting.

Scoped OAuth requires: services.read

Example:
  pdcli alert-grouping-settings get PJWA06X`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/alert_grouping_settings/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		alertGroupingSettingsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /alert_grouping_settings/{id} — Update an Alert Grouping Setting
// ---------------------------------------------------------------------------

var alertGroupingSettingsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Alert Grouping Setting",
	Long: `Update an existing Alert Grouping Setting.

If --service-ids is not provided, the existing services on the setting will
not be removed.

Scoped OAuth requires: services.write

Example:
  pdcli alert-grouping-settings update PJWA06X \
    --type content_based \
    --name "Renamed setting" \
    --aggregate any \
    --fields summary,component \
    --time-window 1800`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := alertGroupingSettingsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/alert_grouping_settings/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		alertGroupingSettingsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /alert_grouping_settings/{id} — Delete an Alert Grouping Setting
// ---------------------------------------------------------------------------

var alertGroupingSettingsDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Alert Grouping Setting",
	Long: `Delete an existing Alert Grouping Setting.

Scoped OAuth requires: services.write

Example:
  pdcli alert-grouping-settings delete PJWA06X`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/alert_grouping_settings/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		alertGroupingSettingsOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := alertGroupingSettingsListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("after", "", "Cursor to retrieve the next page")
	lf.String("before", "", "Cursor to retrieve the previous page")
	lf.Bool("total", false, "Populate the total field in pagination responses")
	lf.StringSlice("service-ids", nil, "Filter to settings for the given service IDs")

	// create flags
	alertGroupingSettingsAddBodyFlags(alertGroupingSettingsCreateCmd)
	_ = alertGroupingSettingsCreateCmd.MarkFlagRequired("type")

	// update flags
	alertGroupingSettingsAddBodyFlags(alertGroupingSettingsUpdateCmd)
	_ = alertGroupingSettingsUpdateCmd.MarkFlagRequired("type")

	alertGroupingSettingsCmd.AddCommand(alertGroupingSettingsListCmd)
	alertGroupingSettingsCmd.AddCommand(alertGroupingSettingsCreateCmd)
	alertGroupingSettingsCmd.AddCommand(alertGroupingSettingsGetCmd)
	alertGroupingSettingsCmd.AddCommand(alertGroupingSettingsUpdateCmd)
	alertGroupingSettingsCmd.AddCommand(alertGroupingSettingsDeleteCmd)
	rootCmd.AddCommand(alertGroupingSettingsCmd)
}
