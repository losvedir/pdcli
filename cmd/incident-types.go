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

// Incident Types — PagerDuty OpenAPI spec tag "Incident Types".

var incidentTypesCmd = &cobra.Command{
	Use:   "incident-types",
	Short: "Manage PagerDuty incident types and their custom fields.",
	Long: `Incident Types allow customers to categorize incidents — for example,
a security incident, a major incident, or a fraud incident — and extend each
type with its own custom fields and field options.

Scoped OAuth requires: incident_types.read, incident_types.write,
custom_fields.read, or custom_fields.write (depending on the subcommand).`,
}

func incidentTypesOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// GET /incidents/types — List incident types
// ---------------------------------------------------------------------------

var incidentTypesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List incident types",
	Long: `List the available incident types.

Scoped OAuth requires: incident_types.read

Examples:
  pdcli incident-types list
  pdcli incident-types list --filter all
  pdcli incident-types list --filter disabled`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("filter"); v != "" {
			q.Set("filter", v)
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types", q, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/types — Create an incident type
// ---------------------------------------------------------------------------

var incidentTypesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Incident Type",
	Long: `Create a new incident type.

The --name cannot be changed once the incident type has been created, and may
not use the "_default" suffix. The --display-name may not use the prefixes
"PD", "PagerDuty", or "Default". --parent-type accepts either the name or id
of the parent type.

Scoped OAuth requires: incident_types.write

Example:
  pdcli incident-types create \
    --name fraud_incident \
    --display-name "Fraud Incident" \
    --parent-type incident_default`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		name, _ := cmd.Flags().GetString("name")
		displayName, _ := cmd.Flags().GetString("display-name")
		parentType, _ := cmd.Flags().GetString("parent-type")

		incidentType := map[string]any{
			"name":         name,
			"display_name": displayName,
			"parent_type":  parentType,
		}
		if cmd.Flags().Changed("enabled") {
			v, _ := cmd.Flags().GetBool("enabled")
			incidentType["enabled"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			incidentType["description"] = v
		}

		payload, err := json.Marshal(map[string]any{"incident_type": incidentType})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/incidents/types", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/types/{type_id_or_name} — Get an incident type
// ---------------------------------------------------------------------------

var incidentTypesGetCmd = &cobra.Command{
	Use:   "get <type_id_or_name>",
	Short: "Get an Incident Type",
	Long: `Get detailed information about a single incident type. Accepts either
an incident type id or an incident type name.

Scoped OAuth requires: incident_types.read

Example:
  pdcli incident-types get P567890
  pdcli incident-types get security`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/types/{type_id_or_name} — Update an incident type
// ---------------------------------------------------------------------------

var incidentTypesUpdateCmd = &cobra.Command{
	Use:   "update <type_id_or_name>",
	Short: "Update an Incident Type",
	Long: `Update an incident type. Only provided flags are sent in the request body.

Scoped OAuth requires: incident_types.write

Example:
  pdcli incident-types update P567890 --display-name "Major Incident"
  pdcli incident-types update fraud_incident --enabled=false`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		incidentType := map[string]any{}
		if cmd.Flags().Changed("display-name") {
			v, _ := cmd.Flags().GetString("display-name")
			incidentType["display_name"] = v
		}
		if cmd.Flags().Changed("enabled") {
			v, _ := cmd.Flags().GetBool("enabled")
			incidentType["enabled"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			incidentType["description"] = v
		}

		payload, err := json.Marshal(map[string]any{"incident_type": incidentType})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/incidents/types/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/types/{type_id_or_name}/custom_fields — List custom fields
// ---------------------------------------------------------------------------

var incidentTypesListCustomFieldsCmd = &cobra.Command{
	Use:   "list-custom-fields <type_id_or_name>",
	Short: "List Incident Type Custom Fields",
	Long: `List the custom fields for an incident type.

Scoped OAuth requires: custom_fields.read

Examples:
  pdcli incident-types list-custom-fields P567890
  pdcli incident-types list-custom-fields security --include field_options`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types/"+args[0]+"/custom_fields", q, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/types/{type_id_or_name}/custom_fields — Create a custom field
// ---------------------------------------------------------------------------

var incidentTypesCreateCustomFieldCmd = &cobra.Command{
	Use:   "create-custom-field <type_id_or_name>",
	Short: "Create a Custom Field for an Incident Type",
	Long: `Create a custom field for an incident type.

For fixed-value fields (--field-type single_value_fixed or multi_value_fixed)
you must supply --field-options as a JSON array of field option objects, for
example:
  --field-options '[{"data":{"data_type":"string","value":"staging"}}]'

Scoped OAuth requires: custom_fields.write

Examples:
  pdcli incident-types create-custom-field P567890 \
    --name custom_field_1 \
    --display-name "Custom Field 1" \
    --data-type string \
    --field-type single_value

  pdcli incident-types create-custom-field P567890 \
    --name development_environment \
    --display-name "Development Environment" \
    --data-type string \
    --field-type single_value_fixed \
    --description "The environment that the issue occurred in" \
    --field-options '[{"data":{"data_type":"string","value":"staging"}},{"data":{"data_type":"string","value":"production"}}]'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		name, _ := cmd.Flags().GetString("name")
		displayName, _ := cmd.Flags().GetString("display-name")
		dataType, _ := cmd.Flags().GetString("data-type")
		fieldType, _ := cmd.Flags().GetString("field-type")

		field := map[string]any{
			"name":         name,
			"display_name": displayName,
			"data_type":    dataType,
			"field_type":   fieldType,
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			field["description"] = v
		}
		if cmd.Flags().Changed("enabled") {
			v, _ := cmd.Flags().GetBool("enabled")
			field["enabled"] = v
		}
		if cmd.Flags().Changed("default-value") {
			v, _ := cmd.Flags().GetString("default-value")
			field["default_value"] = v
		}
		if cmd.Flags().Changed("field-options") {
			v, _ := cmd.Flags().GetString("field-options")
			var opts []any
			if err := json.Unmarshal([]byte(v), &opts); err != nil {
				return fmt.Errorf("invalid --field-options JSON array: %w", err)
			}
			field["field_options"] = opts
		}

		payload, err := json.Marshal(map[string]any{"field": field})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/incidents/types/"+args[0]+"/custom_fields", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/types/{type_id_or_name}/custom_fields/{field_id} — Get a custom field
// ---------------------------------------------------------------------------

var incidentTypesGetCustomFieldCmd = &cobra.Command{
	Use:   "get-custom-field <type_id_or_name> <field_id>",
	Short: "Get an Incident Type Custom Field",
	Long: `Get a custom field for an incident type.

Scoped OAuth requires: custom_fields.read

Example:
  pdcli incident-types get-custom-field P567890 P123456
  pdcli incident-types get-custom-field P567890 P123456 --include field_options`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types/"+args[0]+"/custom_fields/"+args[1], q, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/types/{type_id_or_name}/custom_fields/{field_id} — Update a custom field
// ---------------------------------------------------------------------------

var incidentTypesUpdateCustomFieldCmd = &cobra.Command{
	Use:   "update-custom-field <type_id_or_name> <field_id>",
	Short: "Update a Custom Field for an Incident Type",
	Long: `Update a custom field for an incident type. Only provided flags are sent
in the request body. Field options may be upserted (by id) or added (no id)
via --field-options; any existing field options not included are deleted.

Scoped OAuth requires: custom_fields.write

Examples:
  pdcli incident-types update-custom-field P567890 P123456 \
    --display-name "New Name"

  pdcli incident-types update-custom-field P567890 P123456 \
    --field-options '[{"id":"PQ9K7I8","data":{"data_type":"string","value":"updated"}},{"data":{"data_type":"string","value":"new option"}}]'`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		field := map[string]any{}
		if cmd.Flags().Changed("display-name") {
			v, _ := cmd.Flags().GetString("display-name")
			field["display_name"] = v
		}
		if cmd.Flags().Changed("enabled") {
			v, _ := cmd.Flags().GetBool("enabled")
			field["enabled"] = v
		}
		if cmd.Flags().Changed("default-value") {
			v, _ := cmd.Flags().GetString("default-value")
			field["default_value"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			field["description"] = v
		}
		if cmd.Flags().Changed("field-options") {
			v, _ := cmd.Flags().GetString("field-options")
			var opts []any
			if err := json.Unmarshal([]byte(v), &opts); err != nil {
				return fmt.Errorf("invalid --field-options JSON array: %w", err)
			}
			field["field_options"] = opts
		}

		payload, err := json.Marshal(map[string]any{"field": field})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/incidents/types/"+args[0]+"/custom_fields/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incidents/types/{type_id_or_name}/custom_fields/{field_id} — Delete a custom field
// ---------------------------------------------------------------------------

var incidentTypesDeleteCustomFieldCmd = &cobra.Command{
	Use:   "delete-custom-field <type_id_or_name> <field_id>",
	Short: "Delete a Custom Field for an Incident Type",
	Long: `Delete a custom field from an incident type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-types delete-custom-field P567890 P123456`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incidents/types/"+args[0]+"/custom_fields/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/types/{type_id_or_name}/custom_fields/{field_id}/field_options — List field options
// ---------------------------------------------------------------------------

var incidentTypesListFieldOptionsCmd = &cobra.Command{
	Use:   "list-field-options <type_id_or_name> <field_id>",
	Short: "List Field Options on a Custom Field",
	Long: `List field options for a custom field on an incident type.

Scoped OAuth requires: custom_fields.read

Example:
  pdcli incident-types list-field-options P567890 P123456`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types/"+args[0]+"/custom_fields/"+args[1]+"/field_options", nil, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/types/{type_id_or_name}/custom_fields/{field_id}/field_options — Create a field option
// ---------------------------------------------------------------------------

var incidentTypesCreateFieldOptionCmd = &cobra.Command{
	Use:   "create-field-option <type_id_or_name> <field_id>",
	Short: "Create a Field Option for a Custom Field",
	Long: `Create a field option on a custom field for an incident type. Only fields
with a field_type of single_value_fixed or multi_value_fixed accept options.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-types create-field-option P567890 P123456 \
    --data-type string \
    --value option_1`,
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

		raw, err := client.DoRaw(context.Background(), "POST", "/incidents/types/"+args[0]+"/custom_fields/"+args[1]+"/field_options", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/types/{type_id_or_name}/custom_fields/{field_id}/field_options/{field_option_id} — Get a field option
// ---------------------------------------------------------------------------

var incidentTypesGetFieldOptionCmd = &cobra.Command{
	Use:   "get-field-option <type_id_or_name> <field_id> <field_option_id>",
	Short: "Get a Field Option on a Custom Field",
	Long: `Get a field option on a custom field for an incident type.

Scoped OAuth requires: custom_fields.read

Example:
  pdcli incident-types get-field-option P567890 P123456 PQ9K7I8`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types/"+args[0]+"/custom_fields/"+args[1]+"/field_options/"+args[2], nil, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/types/{type_id_or_name}/custom_fields/{field_id}/field_options/{field_option_id} — Update a field option
// ---------------------------------------------------------------------------

var incidentTypesUpdateFieldOptionCmd = &cobra.Command{
	Use:   "update-field-option <type_id_or_name> <field_id> <field_option_id>",
	Short: "Update a Field Option for a Custom Field",
	Long: `Update a field option for a custom field on an incident type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-types update-field-option P567890 P123456 PQ9K7I8 \
    --data-type string \
    --value option_1`,
	Args: cobra.ExactArgs(3),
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

		raw, err := client.DoRaw(context.Background(), "PUT", "/incidents/types/"+args[0]+"/custom_fields/"+args[1]+"/field_options/"+args[2], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incidents/types/{type_id_or_name}/custom_fields/{field_id}/field_options/{field_option_id} — Delete a field option
// ---------------------------------------------------------------------------

var incidentTypesDeleteFieldOptionCmd = &cobra.Command{
	Use:   "delete-field-option <type_id_or_name> <field_id> <field_option_id>",
	Short: "Delete a Field Option for a Custom Field",
	Long: `Delete a field option for a custom field on an incident type.

Scoped OAuth requires: custom_fields.write

Example:
  pdcli incident-types delete-field-option P567890 P123456 PQ9K7I8`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incidents/types/"+args[0]+"/custom_fields/"+args[1]+"/field_options/"+args[2], nil, nil)
		if err != nil {
			return err
		}
		incidentTypesOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := incidentTypesListCmd.Flags()
	lf.String("filter", "", "Filter by enabled state: enabled, disabled, all (default enabled)")

	// create flags
	cf := incidentTypesCreateCmd.Flags()
	cf.String("name", "", "Machine name of the Incident Type; immutable (required)")
	cf.String("display-name", "", "Human-readable label for the Incident Type (required)")
	cf.String("parent-type", "", "Name or ID of the parent incident type (required)")
	cf.Bool("enabled", true, "Whether the Incident Type is enabled")
	cf.String("description", "", "Description of the Incident Type")
	_ = incidentTypesCreateCmd.MarkFlagRequired("name")
	_ = incidentTypesCreateCmd.MarkFlagRequired("display-name")
	_ = incidentTypesCreateCmd.MarkFlagRequired("parent-type")

	// update flags
	uf := incidentTypesUpdateCmd.Flags()
	uf.String("display-name", "", "New human-readable label")
	uf.Bool("enabled", true, "Whether the Incident Type is enabled")
	uf.String("description", "", "New description")

	// list-custom-fields flags
	lcf := incidentTypesListCustomFieldsCmd.Flags()
	lcf.StringSlice("include", nil, "Additional details to include: field_options")

	// create-custom-field flags
	ccf := incidentTypesCreateCustomFieldCmd.Flags()
	ccf.String("name", "", "Machine name of the field (required)")
	ccf.String("display-name", "", "Human-readable label for the field (required)")
	ccf.String("data-type", "", "Data type (e.g. string) (required)")
	ccf.String("field-type", "", "Field type: single_value, single_value_fixed, multi_value, multi_value_fixed (required)")
	ccf.String("description", "", "Description of the field")
	ccf.Bool("enabled", true, "Whether the field is enabled")
	ccf.String("default-value", "", "Default value for the field")
	ccf.String("field-options", "", `JSON array of field options, e.g. '[{"data":{"data_type":"string","value":"staging"}}]' — required for *_fixed field types`)
	_ = incidentTypesCreateCustomFieldCmd.MarkFlagRequired("name")
	_ = incidentTypesCreateCustomFieldCmd.MarkFlagRequired("display-name")
	_ = incidentTypesCreateCustomFieldCmd.MarkFlagRequired("data-type")
	_ = incidentTypesCreateCustomFieldCmd.MarkFlagRequired("field-type")

	// get-custom-field flags
	gcf := incidentTypesGetCustomFieldCmd.Flags()
	gcf.StringSlice("include", nil, "Additional details to include: field_options")

	// update-custom-field flags
	ucf := incidentTypesUpdateCustomFieldCmd.Flags()
	ucf.String("display-name", "", "New human-readable label")
	ucf.Bool("enabled", true, "Whether the field is enabled")
	ucf.String("default-value", "", "New default value for the field")
	ucf.String("description", "", "New description for the field")
	ucf.String("field-options", "", `JSON array of field options to upsert; omit id to add, include id to update, omit existing options to delete them`)

	// create-field-option flags
	cfof := incidentTypesCreateFieldOptionCmd.Flags()
	cfof.String("data-type", "", "Data type of the option value; must match the field's data_type (required)")
	cfof.String("value", "", "The option value (required)")
	_ = incidentTypesCreateFieldOptionCmd.MarkFlagRequired("data-type")
	_ = incidentTypesCreateFieldOptionCmd.MarkFlagRequired("value")

	// update-field-option flags
	ufof := incidentTypesUpdateFieldOptionCmd.Flags()
	ufof.String("data-type", "", "Data type of the option value; must match the field's data_type (required)")
	ufof.String("value", "", "The new option value (required)")
	_ = incidentTypesUpdateFieldOptionCmd.MarkFlagRequired("data-type")
	_ = incidentTypesUpdateFieldOptionCmd.MarkFlagRequired("value")

	incidentTypesCmd.AddCommand(incidentTypesListCmd)
	incidentTypesCmd.AddCommand(incidentTypesCreateCmd)
	incidentTypesCmd.AddCommand(incidentTypesGetCmd)
	incidentTypesCmd.AddCommand(incidentTypesUpdateCmd)
	incidentTypesCmd.AddCommand(incidentTypesListCustomFieldsCmd)
	incidentTypesCmd.AddCommand(incidentTypesCreateCustomFieldCmd)
	incidentTypesCmd.AddCommand(incidentTypesGetCustomFieldCmd)
	incidentTypesCmd.AddCommand(incidentTypesUpdateCustomFieldCmd)
	incidentTypesCmd.AddCommand(incidentTypesDeleteCustomFieldCmd)
	incidentTypesCmd.AddCommand(incidentTypesListFieldOptionsCmd)
	incidentTypesCmd.AddCommand(incidentTypesCreateFieldOptionCmd)
	incidentTypesCmd.AddCommand(incidentTypesGetFieldOptionCmd)
	incidentTypesCmd.AddCommand(incidentTypesUpdateFieldOptionCmd)
	incidentTypesCmd.AddCommand(incidentTypesDeleteFieldOptionCmd)
	rootCmd.AddCommand(incidentTypesCmd)
}
