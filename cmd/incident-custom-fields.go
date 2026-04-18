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

// Incident Custom Fields — PagerDuty OpenAPI spec tag "Incident Custom Fields".
// Note: all endpoints in this tag are deprecated in favor of the Incident Types
// endpoints (/incidents/types/{type_id_or_name}/custom_fields/...).

var incidentCustomFieldsCmd = &cobra.Command{
	Use:   "incident-custom-fields",
	Short: "Manage custom fields on PagerDuty incidents.",
	Long: `Manage Custom Fields on the Base Incident Type.

Note: these endpoints are deprecated. For more flexibility, use the
incident-types subcommands instead.

Scoped OAuth requires: custom_fields.read or custom_fields.write`,
}

func incidentCustomFieldsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// GET /incidents/custom_fields — List Fields
// ---------------------------------------------------------------------------

var incidentCustomFieldsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Fields",
	Long: `List Custom Fields on the Base Incident Type.

Scoped OAuth requires: custom_fields.read

Examples:
  pdcli incident-custom-fields list
  pdcli incident-custom-fields list --include field_options`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/custom_fields", q, nil)
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/custom_fields — Create a Field
// ---------------------------------------------------------------------------

var incidentCustomFieldsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a Field",
	Long: `Create a new Custom Field on the Base Incident Type.

An account may have up to 10 Fields. Optionally supply field_options via
--body to provide the full JSON request body (the "field" wrapper is added
automatically if you pass a bare object).

Scoped OAuth requires: custom_fields.write

Examples:
  pdcli incident-custom-fields create \
    --data-type string \
    --name environment \
    --display-name Environment \
    --field-type single_value

  pdcli incident-custom-fields create \
    --data-type string \
    --name environment \
    --display-name Environment \
    --field-type single_value_fixed \
    --description "The environment the issue occurred in" \
    --default-value production`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		dataType, _ := cmd.Flags().GetString("data-type")
		name, _ := cmd.Flags().GetString("name")
		displayName, _ := cmd.Flags().GetString("display-name")
		fieldType, _ := cmd.Flags().GetString("field-type")
		description, _ := cmd.Flags().GetString("description")
		defaultValue, _ := cmd.Flags().GetString("default-value")

		field := map[string]any{
			"data_type":    dataType,
			"name":         name,
			"display_name": displayName,
			"field_type":   fieldType,
		}
		if description != "" {
			field["description"] = description
		}
		if defaultValue != "" {
			field["default_value"] = defaultValue
		}

		payload, err := json.Marshal(map[string]any{"field": field})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/incidents/custom_fields", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/custom_fields/{field_id} — Get a Field
// ---------------------------------------------------------------------------

var incidentCustomFieldsGetCmd = &cobra.Command{
	Use:   "get <field_id>",
	Short: "Get a Field",
	Long: `Show detailed information about a Custom Field on the Base Incident Type.

Scoped OAuth requires: custom_fields.read

Examples:
  pdcli incident-custom-fields get P5IYCNZ
  pdcli incident-custom-fields get P5IYCNZ --include field_options`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/custom_fields/"+args[0], q, nil)
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/custom_fields/{field_id} — Update a Field
// ---------------------------------------------------------------------------

var incidentCustomFieldsUpdateCmd = &cobra.Command{
	Use:   "update <field_id>",
	Short: "Update a Field",
	Long: `Update a Custom Field on the Base Incident Type.

Only provided flags are sent in the request body.

Scoped OAuth requires: custom_fields.write

Examples:
  pdcli incident-custom-fields update P5IYCNZ --display-name "New Name"
  pdcli incident-custom-fields update P5IYCNZ --description "New description" --enabled=false`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		field := map[string]any{}
		if cmd.Flags().Changed("display-name") {
			v, _ := cmd.Flags().GetString("display-name")
			field["display_name"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			field["description"] = v
		}
		if cmd.Flags().Changed("default-value") {
			v, _ := cmd.Flags().GetString("default-value")
			field["default_value"] = v
		}
		if cmd.Flags().Changed("enabled") {
			v, _ := cmd.Flags().GetBool("enabled")
			field["enabled"] = v
		}

		payload, err := json.Marshal(map[string]any{"field": field})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/incidents/custom_fields/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incidents/custom_fields/{field_id} — Delete a Field
// ---------------------------------------------------------------------------

var incidentCustomFieldsDeleteCmd = &cobra.Command{
	Use:   "delete <field_id>",
	Short: "Delete a Field",
	Long: `Delete a Custom Field from the Base Incident Type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-custom-fields delete P5IYCNZ`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incidents/custom_fields/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/custom_fields/{field_id}/field_options — List Field Options
// ---------------------------------------------------------------------------

var incidentCustomFieldsListOptionsCmd = &cobra.Command{
	Use:   "list-options <field_id>",
	Short: "List Field Options",
	Long: `List all enabled Field Options for a Custom Field on the Base Incident Type.

Scoped OAuth requires: custom_fields.read

Example:
  pdcli incident-custom-fields list-options P5IYCNZ`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/custom_fields/"+args[0]+"/field_options", nil, nil)
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/custom_fields/{field_id}/field_options — Create a Field Option
// ---------------------------------------------------------------------------

var incidentCustomFieldsCreateOptionCmd = &cobra.Command{
	Use:   "create-option <field_id>",
	Short: "Create a Field Option",
	Long: `Create a new Field Option for a Custom Field on the Base Incident Type.

Field Options may only be created for Fields that have field_options.
A Field may have no more than 10 enabled options.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-custom-fields create-option P5IYCNZ \
    --data-type string \
    --value production`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		dataType, _ := cmd.Flags().GetString("data-type")
		value, _ := cmd.Flags().GetString("value")

		payload, err := json.Marshal(map[string]any{
			"field_option": map[string]any{
				"data": map[string]any{
					"data_type": dataType,
					"value":     value,
				},
			},
		})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/incidents/custom_fields/"+args[0]+"/field_options", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/custom_fields/{field_id}/field_options/{field_option_id} — Update a Field Option
// ---------------------------------------------------------------------------

var incidentCustomFieldsUpdateOptionCmd = &cobra.Command{
	Use:   "update-option <field_id> <field_option_id>",
	Short: "Update a Field Option",
	Long: `Update a Field Option for a Custom Field on the Base Incident Type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-custom-fields update-option P5IYCNZ PQ9K7I8 \
    --data-type string \
    --value prod`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		dataType, _ := cmd.Flags().GetString("data-type")
		value, _ := cmd.Flags().GetString("value")

		payload, err := json.Marshal(map[string]any{
			"field_option": map[string]any{
				"data": map[string]any{
					"data_type": dataType,
					"value":     value,
				},
			},
		})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/incidents/custom_fields/"+args[0]+"/field_options/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incidents/custom_fields/{field_id}/field_options/{field_option_id} — Delete a Field Option
// ---------------------------------------------------------------------------

var incidentCustomFieldsDeleteOptionCmd = &cobra.Command{
	Use:   "delete-option <field_id> <field_option_id>",
	Short: "Delete a Field Option",
	Long: `Delete a Field Option for a Custom Field on the Base Incident Type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-custom-fields delete-option P5IYCNZ PQ9K7I8`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incidents/custom_fields/"+args[0]+"/field_options/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		incidentCustomFieldsOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := incidentCustomFieldsListCmd.Flags()
	lf.StringSlice("include", nil, "Additional details to include: field_options")

	// create flags
	cf := incidentCustomFieldsCreateCmd.Flags()
	cf.String("data-type", "", "Data type of the field (e.g. string) (required)")
	cf.String("name", "", "Machine name of the field; lowercase letters, digits, underscores; immutable after creation (required)")
	cf.String("display-name", "", "Human-readable label for the field (required)")
	cf.String("field-type", "", "Field type: single_value, single_value_fixed, multi_value, multi_value_fixed (required)")
	cf.String("description", "", "Description of the field")
	cf.String("default-value", "", "Default value for the field")
	_ = incidentCustomFieldsCreateCmd.MarkFlagRequired("data-type")
	_ = incidentCustomFieldsCreateCmd.MarkFlagRequired("name")
	_ = incidentCustomFieldsCreateCmd.MarkFlagRequired("display-name")
	_ = incidentCustomFieldsCreateCmd.MarkFlagRequired("field-type")

	// get flags
	gf := incidentCustomFieldsGetCmd.Flags()
	gf.StringSlice("include", nil, "Additional details to include: field_options")

	// update flags
	uf := incidentCustomFieldsUpdateCmd.Flags()
	uf.String("display-name", "", "New human-readable label for the field")
	uf.String("description", "", "New description for the field")
	uf.String("default-value", "", "New default value for the field")
	uf.Bool("enabled", true, "Whether the field is enabled")

	// create-option flags
	cof := incidentCustomFieldsCreateOptionCmd.Flags()
	cof.String("data-type", "", "Data type of the option value; must match the field's data_type (e.g. string) (required)")
	cof.String("value", "", "The option value (required)")
	_ = incidentCustomFieldsCreateOptionCmd.MarkFlagRequired("data-type")
	_ = incidentCustomFieldsCreateOptionCmd.MarkFlagRequired("value")

	// update-option flags
	uof := incidentCustomFieldsUpdateOptionCmd.Flags()
	uof.String("data-type", "", "Data type of the option value; must match the field's data_type (e.g. string) (required)")
	uof.String("value", "", "The new option value (required)")
	_ = incidentCustomFieldsUpdateOptionCmd.MarkFlagRequired("data-type")
	_ = incidentCustomFieldsUpdateOptionCmd.MarkFlagRequired("value")

	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsListCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsCreateCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsGetCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsUpdateCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsDeleteCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsListOptionsCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsCreateOptionCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsUpdateOptionCmd)
	incidentCustomFieldsCmd.AddCommand(incidentCustomFieldsDeleteOptionCmd)
	rootCmd.AddCommand(incidentCustomFieldsCmd)
}
