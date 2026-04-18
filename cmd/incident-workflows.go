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

var incidentWorkflowsCmd = &cobra.Command{
	Use:   "incident-workflows",
	Short: "Manage PagerDuty incident workflows, triggers, and actions.",
	Long: `Incident Workflows are sequences of configurable steps and associated triggers
that execute automated actions for a given incident.

Scoped OAuth requires: incident_workflows.read or incident_workflows.write
(depending on the subcommand).`,
}

func incidentWorkflowsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// GET /incident_workflows — List Incident Workflows
// ---------------------------------------------------------------------------

var incidentWorkflowsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Incident Workflows",
	Long: `List existing Incident Workflows.

Scoped OAuth requires: incident_workflows.read

Examples:
  pdcli incident-workflows list
  pdcli incident-workflows list --query "On-call"
  pdcli incident-workflows list --include steps --include team`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetInt("limit"); cmd.Flags().Changed("limit") {
			q.Set("limit", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetInt("offset"); cmd.Flags().Changed("offset") {
			q.Set("offset", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetBool("total"); cmd.Flags().Changed("total") {
			q.Set("total", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetString("query"); v != "" {
			q.Set("query", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows", q, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incident_workflows — Create an Incident Workflow
// ---------------------------------------------------------------------------

var incidentWorkflowsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Incident Workflow",
	Long: `Create a new Incident Workflow.

Use --steps to supply the ordered list of steps as a JSON array. Each step
requires an action_configuration.action_id and may include inputs and inline
steps. See the PagerDuty API docs for the full step schema.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows create --name "Notify On-Call" \
    --description "Pages the on-call engineer"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		name, _ := cmd.Flags().GetString("name")
		wf := map[string]any{
			"name": name,
			"type": "incident_workflow",
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			wf["description"] = v
		}
		if cmd.Flags().Changed("team-id") {
			v, _ := cmd.Flags().GetString("team-id")
			wf["team"] = map[string]any{"id": v, "type": "team_reference"}
		}
		if cmd.Flags().Changed("is-enabled") {
			v, _ := cmd.Flags().GetBool("is-enabled")
			wf["is_enabled"] = v
		}
		if cmd.Flags().Changed("steps") {
			v, _ := cmd.Flags().GetString("steps")
			var steps []any
			if err := json.Unmarshal([]byte(v), &steps); err != nil {
				return fmt.Errorf("invalid --steps JSON array: %w", err)
			}
			wf["steps"] = steps
		}

		payload, err := json.Marshal(map[string]any{"incident_workflow": wf})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/incident_workflows", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incident_workflows/{id} — Get an Incident Workflow
// ---------------------------------------------------------------------------

var incidentWorkflowsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an Incident Workflow",
	Long: `Get detailed information about a single Incident Workflow.

Scoped OAuth requires: incident_workflows.read

Example:
  pdcli incident-workflows get P123456`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incident_workflows/{id} — Update an Incident Workflow
// ---------------------------------------------------------------------------

var incidentWorkflowsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Incident Workflow",
	Long: `Update an existing Incident Workflow. Only provided flags are sent.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows update P123456 --name "Updated Workflow"
  pdcli incident-workflows update P123456 --is-enabled=false`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		wf := map[string]any{}
		if cmd.Flags().Changed("name") {
			v, _ := cmd.Flags().GetString("name")
			wf["name"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			wf["description"] = v
		}
		if cmd.Flags().Changed("team-id") {
			v, _ := cmd.Flags().GetString("team-id")
			wf["team"] = map[string]any{"id": v, "type": "team_reference"}
		}
		if cmd.Flags().Changed("is-enabled") {
			v, _ := cmd.Flags().GetBool("is-enabled")
			wf["is_enabled"] = v
		}
		if cmd.Flags().Changed("steps") {
			v, _ := cmd.Flags().GetString("steps")
			var steps []any
			if err := json.Unmarshal([]byte(v), &steps); err != nil {
				return fmt.Errorf("invalid --steps JSON array: %w", err)
			}
			wf["steps"] = steps
		}

		payload, err := json.Marshal(map[string]any{"incident_workflow": wf})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/incident_workflows/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incident_workflows/{id} — Delete an Incident Workflow
// ---------------------------------------------------------------------------

var incidentWorkflowsDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Incident Workflow",
	Long: `Delete an existing Incident Workflow.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows delete P123456`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incident_workflows/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incident_workflows/{id}/instances — Start an Incident Workflow Instance
// ---------------------------------------------------------------------------

var incidentWorkflowsStartInstanceCmd = &cobra.Command{
	Use:   "start-instance <workflow_id>",
	Short: "Start an Incident Workflow Instance",
	Long: `Start an instance of an Incident Workflow for a specific incident.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows start-instance P123456 --incident-id Q1R2DLCB21K7NP`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		incidentID, _ := cmd.Flags().GetString("incident-id")
		inst := map[string]any{
			"incident": map[string]any{
				"id":   incidentID,
				"type": "incident_reference",
			},
		}
		if cmd.Flags().Changed("instance-id") {
			v, _ := cmd.Flags().GetString("instance-id")
			inst["id"] = v
		}

		payload, err := json.Marshal(map[string]any{"incident_workflow_instance": inst})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/incident_workflows/"+args[0]+"/instances", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incident_workflows/actions — List Actions
// ---------------------------------------------------------------------------

var incidentWorkflowsListActionsCmd = &cobra.Command{
	Use:   "list-actions",
	Short: "List available workflow Actions",
	Long: `List the available Actions that can be used as steps in an Incident Workflow.

Scoped OAuth requires: incident_workflows.read

Examples:
  pdcli incident-workflows list-actions
  pdcli incident-workflows list-actions --keyword slack`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetInt("limit"); cmd.Flags().Changed("limit") {
			q.Set("limit", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetString("cursor"); v != "" {
			q.Set("cursor", v)
		}
		if v, _ := cmd.Flags().GetString("keyword"); v != "" {
			q.Set("keyword", v)
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/actions", q, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incident_workflows/actions/{id} — Get an Action
// ---------------------------------------------------------------------------

var incidentWorkflowsGetActionCmd = &cobra.Command{
	Use:   "get-action <id>",
	Short: "Get a workflow Action",
	Long: `Get details about a specific workflow Action.

Scoped OAuth requires: incident_workflows.read

Example:
  pdcli incident-workflows get-action PA1ZZVV`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/actions/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incident_workflows/triggers — List Triggers
// ---------------------------------------------------------------------------

var incidentWorkflowsListTriggersCmd = &cobra.Command{
	Use:   "list-triggers",
	Short: "List Incident Workflow Triggers",
	Long: `List existing Incident Workflow Triggers.

Scoped OAuth requires: incident_workflows.read

Examples:
  pdcli incident-workflows list-triggers
  pdcli incident-workflows list-triggers --workflow-id P123456
  pdcli incident-workflows list-triggers --trigger-type manual`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("workflow-id"); v != "" {
			q.Set("workflow_id", v)
		}
		if v, _ := cmd.Flags().GetString("incident-id"); v != "" {
			q.Set("incident_id", v)
		}
		if v, _ := cmd.Flags().GetString("service-id"); v != "" {
			q.Set("service_id", v)
		}
		if v, _ := cmd.Flags().GetString("trigger-type"); v != "" {
			q.Set("trigger_type", v)
		}
		if v, _ := cmd.Flags().GetString("workflow-name-contains"); v != "" {
			q.Set("workflow_name_contains", v)
		}
		if cmd.Flags().Changed("is-disabled") {
			v, _ := cmd.Flags().GetBool("is-disabled")
			q.Set("is_disabled", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetString("sort-by"); v != "" {
			q.Set("sort_by", v)
		}
		if v, _ := cmd.Flags().GetInt("limit"); cmd.Flags().Changed("limit") {
			q.Set("limit", fmt.Sprint(v))
		}
		if v, _ := cmd.Flags().GetString("cursor"); v != "" {
			q.Set("cursor", v)
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/triggers", q, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incident_workflows/triggers — Create a Trigger
// ---------------------------------------------------------------------------

var incidentWorkflowsCreateTriggerCmd = &cobra.Command{
	Use:   "create-trigger",
	Short: "Create an Incident Workflow Trigger",
	Long: `Create a new Incident Workflow Trigger.

Trigger types:
  manual      — Started manually by a user
  conditional — Started automatically when --condition (a PCL string) is met
  incident_type — Started for incidents of specific types (use --incident-types)

To restrict who can start a manual trigger, use --permissions-restricted and
optionally --permissions-team-id.

Scoped OAuth requires: incident_workflows.write

Examples:
  pdcli incident-workflows create-trigger \
    --trigger-type manual \
    --workflow-id P123456

  pdcli incident-workflows create-trigger \
    --trigger-type conditional \
    --workflow-id P123456 \
    --condition "incident.priority matches 'P1'"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		triggerType, _ := cmd.Flags().GetString("trigger-type")
		workflowID, _ := cmd.Flags().GetString("workflow-id")

		trigger := map[string]any{
			"trigger_type": triggerType,
			"workflow":     map[string]any{"id": workflowID},
		}
		if cmd.Flags().Changed("condition") {
			v, _ := cmd.Flags().GetString("condition")
			trigger["condition"] = v
		}
		if cmd.Flags().Changed("service-ids") {
			ids, _ := cmd.Flags().GetStringSlice("service-ids")
			services := make([]any, len(ids))
			for i, id := range ids {
				services[i] = map[string]any{"id": id}
			}
			trigger["services"] = services
		}
		if cmd.Flags().Changed("is-subscribed-to-all-services") {
			v, _ := cmd.Flags().GetBool("is-subscribed-to-all-services")
			trigger["is_subscribed_to_all_services"] = v
		}
		if cmd.Flags().Changed("incident-types") {
			v, _ := cmd.Flags().GetStringSlice("incident-types")
			trigger["incident_types"] = v
		}
		if cmd.Flags().Changed("permissions-restricted") || cmd.Flags().Changed("permissions-team-id") {
			perms := map[string]any{}
			if cmd.Flags().Changed("permissions-restricted") {
				v, _ := cmd.Flags().GetBool("permissions-restricted")
				perms["restricted"] = v
			}
			if cmd.Flags().Changed("permissions-team-id") {
				v, _ := cmd.Flags().GetString("permissions-team-id")
				perms["team_id"] = v
			}
			trigger["permissions"] = perms
		}

		payload, err := json.Marshal(map[string]any{"trigger": trigger})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/incident_workflows/triggers", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incident_workflows/triggers/{id} — Get a Trigger
// ---------------------------------------------------------------------------

var incidentWorkflowsGetTriggerCmd = &cobra.Command{
	Use:   "get-trigger <id>",
	Short: "Get an Incident Workflow Trigger",
	Long: `Get details about a specific Incident Workflow Trigger.

Scoped OAuth requires: incident_workflows.read

Example:
  pdcli incident-workflows get-trigger P789012`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/triggers/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incident_workflows/triggers/{id} — Update a Trigger
// ---------------------------------------------------------------------------

var incidentWorkflowsUpdateTriggerCmd = &cobra.Command{
	Use:   "update-trigger <id>",
	Short: "Update an Incident Workflow Trigger",
	Long: `Update an existing Incident Workflow Trigger. Only provided flags are sent.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows update-trigger P789012 \
    --condition "incident.priority matches 'P2'"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		trigger := map[string]any{}
		if cmd.Flags().Changed("condition") {
			v, _ := cmd.Flags().GetString("condition")
			trigger["condition"] = v
		}
		if cmd.Flags().Changed("service-ids") {
			ids, _ := cmd.Flags().GetStringSlice("service-ids")
			services := make([]any, len(ids))
			for i, id := range ids {
				services[i] = map[string]any{"id": id}
			}
			trigger["services"] = services
		}
		if cmd.Flags().Changed("is-subscribed-to-all-services") {
			v, _ := cmd.Flags().GetBool("is-subscribed-to-all-services")
			trigger["is_subscribed_to_all_services"] = v
		}
		if cmd.Flags().Changed("permissions-restricted") || cmd.Flags().Changed("permissions-team-id") {
			perms := map[string]any{}
			if cmd.Flags().Changed("permissions-restricted") {
				v, _ := cmd.Flags().GetBool("permissions-restricted")
				perms["restricted"] = v
			}
			if cmd.Flags().Changed("permissions-team-id") {
				v, _ := cmd.Flags().GetString("permissions-team-id")
				perms["team_id"] = v
			}
			trigger["permissions"] = perms
		}

		payload, err := json.Marshal(map[string]any{"trigger": trigger})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/incident_workflows/triggers/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incident_workflows/triggers/{id} — Delete a Trigger
// ---------------------------------------------------------------------------

var incidentWorkflowsDeleteTriggerCmd = &cobra.Command{
	Use:   "delete-trigger <id>",
	Short: "Delete an Incident Workflow Trigger",
	Long: `Delete an existing Incident Workflow Trigger.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows delete-trigger P789012`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incident_workflows/triggers/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incident_workflows/triggers/{id}/services — Associate a Trigger and Service
// ---------------------------------------------------------------------------

var incidentWorkflowsAddTriggerServiceCmd = &cobra.Command{
	Use:   "add-trigger-service <trigger_id>",
	Short: "Associate a Trigger with a Service",
	Long: `Associate an Incident Workflow Trigger with a Service so that incidents
in that Service are eligible to fire the Trigger.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows add-trigger-service P789012 --service-id PXYZ123`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		serviceID, _ := cmd.Flags().GetString("service-id")
		payload, err := json.Marshal(map[string]any{
			"service": map[string]any{"id": serviceID},
		})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/incident_workflows/triggers/"+args[0]+"/services", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incident_workflows/triggers/{trigger_id}/services/{service_id}
// ---------------------------------------------------------------------------

var incidentWorkflowsRemoveTriggerServiceCmd = &cobra.Command{
	Use:   "remove-trigger-service <trigger_id> <service_id>",
	Short: "Dissociate a Trigger from a Service",
	Long: `Remove the association between an Incident Workflow Trigger and a Service.

Scoped OAuth requires: incident_workflows.write

Example:
  pdcli incident-workflows remove-trigger-service P789012 PXYZ123`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/incident_workflows/triggers/"+args[0]+"/services/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		incidentWorkflowsOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := incidentWorkflowsListCmd.Flags()
	lf.Int("limit", 0, "Maximum number of results to return")
	lf.Int("offset", 0, "Offset to start pagination search results")
	lf.Bool("total", false, "Include total count of results")
	lf.String("query", "", "Filter results by name substring")
	lf.StringSlice("include", nil, "Additional details to include: steps, team")

	// create flags
	cf := incidentWorkflowsCreateCmd.Flags()
	cf.String("name", "", "Descriptive name for the Incident Workflow (required)")
	cf.String("description", "", "Description of what the workflow does")
	cf.String("team-id", "", "Team ID to scope workflow edit permissions")
	cf.Bool("is-enabled", true, "Whether the workflow is enabled")
	cf.String("steps", "", `JSON array of workflow steps`)
	_ = incidentWorkflowsCreateCmd.MarkFlagRequired("name")

	// update flags
	uf := incidentWorkflowsUpdateCmd.Flags()
	uf.String("name", "", "New name for the Incident Workflow")
	uf.String("description", "", "New description")
	uf.String("team-id", "", "Team ID to scope workflow edit permissions")
	uf.Bool("is-enabled", true, "Whether the workflow is enabled")
	uf.String("steps", "", `JSON array of workflow steps`)

	// start-instance flags
	sif := incidentWorkflowsStartInstanceCmd.Flags()
	sif.String("incident-id", "", "ID of the incident to run the workflow against (required)")
	sif.String("instance-id", "", "Optional identifier to differentiate between workflow executions")
	_ = incidentWorkflowsStartInstanceCmd.MarkFlagRequired("incident-id")

	// list-actions flags
	laf := incidentWorkflowsListActionsCmd.Flags()
	laf.Int("limit", 0, "Maximum number of results to return")
	laf.String("cursor", "", "Cursor token for pagination")
	laf.String("keyword", "", "Filter actions by keyword")

	// list-triggers flags
	ltf := incidentWorkflowsListTriggersCmd.Flags()
	ltf.String("workflow-id", "", "Filter triggers by workflow ID")
	ltf.String("incident-id", "", "Filter triggers by incident ID")
	ltf.String("service-id", "", "Filter triggers by service ID")
	ltf.String("trigger-type", "", "Filter by type: manual, conditional, incident_type")
	ltf.String("workflow-name-contains", "", "Filter by workflow name substring")
	ltf.Bool("is-disabled", false, "Filter to disabled triggers only")
	ltf.String("sort-by", "", "Sort order: workflow_id, workflow_name (with optional asc/desc suffix)")
	ltf.Int("limit", 0, "Maximum number of results to return")
	ltf.String("cursor", "", "Cursor token for pagination")

	// create-trigger flags
	ctf := incidentWorkflowsCreateTriggerCmd.Flags()
	ctf.String("trigger-type", "", "Trigger type: conditional, manual, or incident_type (required)")
	ctf.String("workflow-id", "", "ID of the workflow to start when this trigger fires (required)")
	ctf.String("condition", "", "PCL condition string (required for conditional triggers)")
	ctf.StringSlice("service-ids", nil, "Service IDs whose incidents may fire this trigger")
	ctf.Bool("is-subscribed-to-all-services", false, "Associate trigger with all services")
	ctf.StringSlice("incident-types", nil, "Incident type names/IDs (for incident_type triggers)")
	ctf.Bool("permissions-restricted", false, "Restrict manual trigger to authorized users only")
	ctf.String("permissions-team-id", "", "Team ID whose members may start a restricted manual trigger")
	_ = incidentWorkflowsCreateTriggerCmd.MarkFlagRequired("trigger-type")
	_ = incidentWorkflowsCreateTriggerCmd.MarkFlagRequired("workflow-id")

	// update-trigger flags
	utf := incidentWorkflowsUpdateTriggerCmd.Flags()
	utf.String("condition", "", "New PCL condition string")
	utf.StringSlice("service-ids", nil, "Replacement list of service IDs for this trigger")
	utf.Bool("is-subscribed-to-all-services", false, "Associate trigger with all services")
	utf.Bool("permissions-restricted", false, "Restrict manual trigger to authorized users only")
	utf.String("permissions-team-id", "", "Team ID whose members may start a restricted manual trigger")

	// add-trigger-service flags
	atsf := incidentWorkflowsAddTriggerServiceCmd.Flags()
	atsf.String("service-id", "", "ID of the service to associate with the trigger (required)")
	_ = incidentWorkflowsAddTriggerServiceCmd.MarkFlagRequired("service-id")

	incidentWorkflowsCmd.AddCommand(incidentWorkflowsListCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsCreateCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsGetCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsUpdateCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsDeleteCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsStartInstanceCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsListActionsCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsGetActionCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsListTriggersCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsCreateTriggerCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsGetTriggerCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsUpdateTriggerCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsDeleteTriggerCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsAddTriggerServiceCmd)
	incidentWorkflowsCmd.AddCommand(incidentWorkflowsRemoveTriggerServiceCmd)
	rootCmd.AddCommand(incidentWorkflowsCmd)
}
