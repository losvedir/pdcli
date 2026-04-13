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

// Extensions — PagerDuty OpenAPI spec tag "Extensions".

var extensionsCmd = &cobra.Command{
	Use:   "extensions",
	Short: "Manage PagerDuty extensions.",
	Long: `Extensions are representations of Extension Schema objects that are attached
to Services.`,
}

func extensionsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// extensionsBuildBody constructs the {"extension": {...}} request body for
// create/update.
func extensionsBuildBody(cmd *cobra.Command) ([]byte, error) {
	name, _ := cmd.Flags().GetString("name")
	endpointURL, _ := cmd.Flags().GetString("endpoint-url")
	extensionSchemaID, _ := cmd.Flags().GetString("extension-schema-id")
	serviceIDs, _ := cmd.Flags().GetStringSlice("service-ids")

	extension := map[string]any{
		"type": "extension",
		"name": name,
		"extension_schema": map[string]any{
			"id":   extensionSchemaID,
			"type": "extension_schema_reference",
		},
	}

	if endpointURL != "" {
		extension["endpoint_url"] = endpointURL
	}

	extensionObjects := make([]map[string]string, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		extensionObjects = append(extensionObjects, map[string]string{
			"id":   id,
			"type": "service_reference",
		})
	}
	extension["extension_objects"] = extensionObjects

	if cmd.Flags().Changed("config") {
		configText, _ := cmd.Flags().GetString("config")
		var config map[string]any
		if err := json.Unmarshal([]byte(configText), &config); err != nil {
			return nil, fmt.Errorf("invalid --config JSON object: %w", err)
		}
		if config == nil {
			return nil, fmt.Errorf("invalid --config JSON object: expected object")
		}
		extension["config"] = config
	}

	return json.Marshal(map[string]any{"extension": extension})
}

func extensionsAddBodyFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("name", "", "The name of the extension (required)")
	f.String("endpoint-url", "", "The destination URL for the extension")
	f.String("extension-schema-id", "", "ID of the extension schema to attach (required)")
	f.StringSlice("service-ids", nil, "Service IDs the extension applies to (required)")
	f.String("config", "", "JSON object for extension configuration values")
}

// ---------------------------------------------------------------------------
// GET /extensions — List extensions
// ---------------------------------------------------------------------------

var extensionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List extensions",
	Long: `List existing extensions.

Scoped OAuth requires: extensions.read

Examples:
  pdcli extensions list
  pdcli extensions list --query webhook --extension-schema-id PJFWPEP
  pdcli extensions list --extension-object-id PIJ90N7 --include extension_objects,extension_schemas`,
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
		if v, _ := cmd.Flags().GetString("query"); v != "" {
			q.Set("query", v)
		}
		if v, _ := cmd.Flags().GetString("extension-object-id"); v != "" {
			q.Set("extension_object_id", v)
		}
		if v, _ := cmd.Flags().GetString("extension-schema-id"); v != "" {
			q.Set("extension_schema_id", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/extensions", q, nil)
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /extensions — Create an extension
// ---------------------------------------------------------------------------

var extensionsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an extension",
	Long: `Create a new extension.

Scoped OAuth requires: extensions.write

Examples:
  pdcli extensions create \
    --name "My Webhook" \
    --endpoint-url https://example.com/receive_a_pagerduty_webhook \
    --extension-schema-id PJFWPEP \
    --service-ids PIJ90N7

  pdcli extensions create \
    --name "My Webhook with headers" \
    --endpoint-url https://example.com/receive_a_pagerduty_webhook \
    --extension-schema-id PJFWPEP \
    --service-ids PIJ90N7 \
    --config '{"headers":[{"name":"Authorization","value":"Token token=super_secret_token_value"}]}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := extensionsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/extensions", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /extensions/{id} — Get an extension
// ---------------------------------------------------------------------------

var extensionsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an extension",
	Long: `Get details about an existing extension.

Scoped OAuth requires: extensions.read

Example:
  pdcli extensions get PPGPXHO --include extension_schemas,extension_objects,temporarily_disabled`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/extensions/"+args[0], q, nil)
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /extensions/{id} — Update an extension
// ---------------------------------------------------------------------------

var extensionsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an extension",
	Long: `Update an existing extension.

Scoped OAuth requires: extensions.write

Example:
  pdcli extensions update PPGPXHO \
    --name "Updated Webhook" \
    --endpoint-url https://example.com/updated_webhook \
    --extension-schema-id PJFWPEP \
    --service-ids PIJ90N7 \
    --config '{"headers":[{"name":"Authorization","value":"Token token=updated_secret"}]}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := extensionsBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/extensions/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /extensions/{id} — Delete an extension
// ---------------------------------------------------------------------------

var extensionsDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an extension",
	Long: `Delete an existing extension.

Scoped OAuth requires: extensions.write

Example:
  pdcli extensions delete PPGPXHO`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/extensions/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /extensions/{id}/enable — Enable an extension
// ---------------------------------------------------------------------------

var extensionsEnableCmd = &cobra.Command{
	Use:   "enable <id>",
	Short: "Enable an extension",
	Long: `Enable an extension that is temporarily disabled.

Scoped OAuth requires: extensions.write

Example:
  pdcli extensions enable PPGPXHO`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		path := "/extensions/" + args[0] + "/enable"
		raw, err := client.DoRaw(context.Background(), "POST", path, nil, nil)
		if err != nil {
			return err
		}
		extensionsOutput(raw)
		return nil
	},
}

func init() {
	lf := extensionsListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")
	lf.String("query", "", "Filter extensions whose names match the query")
	lf.String("extension-object-id", "", "Show only extensions attached to the given extension object ID")
	lf.String("extension-schema-id", "", "Show only extensions for the given extension schema ID")
	lf.StringSlice("include", nil, "Additional models to include in the response (extension_objects, extension_schemas)")

	gf := extensionsGetCmd.Flags()
	gf.StringSlice("include", nil, "Additional models to include in the response (extension_schemas, extension_objects, temporarily_disabled)")

	extensionsAddBodyFlags(extensionsCreateCmd)
	_ = extensionsCreateCmd.MarkFlagRequired("name")
	_ = extensionsCreateCmd.MarkFlagRequired("extension-schema-id")
	_ = extensionsCreateCmd.MarkFlagRequired("service-ids")

	extensionsAddBodyFlags(extensionsUpdateCmd)
	_ = extensionsUpdateCmd.MarkFlagRequired("name")
	_ = extensionsUpdateCmd.MarkFlagRequired("extension-schema-id")
	_ = extensionsUpdateCmd.MarkFlagRequired("service-ids")

	extensionsCmd.AddCommand(extensionsListCmd)
	extensionsCmd.AddCommand(extensionsCreateCmd)
	extensionsCmd.AddCommand(extensionsGetCmd)
	extensionsCmd.AddCommand(extensionsUpdateCmd)
	extensionsCmd.AddCommand(extensionsDeleteCmd)
	extensionsCmd.AddCommand(extensionsEnableCmd)
	rootCmd.AddCommand(extensionsCmd)
}
