package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Incidents — PagerDuty OpenAPI spec tag "Incidents".

var incidentsCmd = &cobra.Command{
	Use:   "incidents",
	Short: "Manage PagerDuty incidents.",
	Long: `An incident represents a problem or an issue that needs to be addressed and
resolved. Incidents trigger on a service, which prompts notifications to go out
to on-call responders per the service's escalation policy.`,
}

// ---------------------------------------------------------------------------
// Helpers local to this file
// ---------------------------------------------------------------------------

// incidentOutput writes raw API response to stdout with a trailing newline.
func incidentOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// incidentReadBody reads JSON from --body flag or stdin.
func incidentReadBody(cmd *cobra.Command) (io.Reader, error) {
	if b, _ := cmd.Flags().GetString("body"); b != "" {
		return strings.NewReader(b), nil
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("request body required: pass --body '{...}' or pipe JSON to stdin")
	}
	return os.Stdin, nil
}

// incidentListQuery builds url.Values for common list endpoint flags.
func incidentListQuery(cmd *cobra.Command) url.Values {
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
	return q
}

// ---------------------------------------------------------------------------
// GET /incidents — List incidents
// ---------------------------------------------------------------------------

var incidentsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List incidents",
	Long: `List existing incidents.

Scoped OAuth requires: incidents.read`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := incidentListQuery(cmd)

		if v, _ := cmd.Flags().GetString("date-range"); v != "" {
			q.Set("date_range", v)
		}
		if v, _ := cmd.Flags().GetString("incident-key"); v != "" {
			q.Set("incident_key", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("service-ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("service_ids[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("team-ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("team_ids[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("user-ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("user_ids[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("urgencies"); len(v) > 0 {
			for _, s := range v {
				q.Add("urgencies[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("time-zone"); v != "" {
			q.Set("time_zone", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("statuses"); len(v) > 0 {
			for _, s := range v {
				q.Add("statuses[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("sort-by"); v != "" {
			q.Set("sort_by", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("since"); v != "" {
			q.Set("since", v)
		}
		if v, _ := cmd.Flags().GetString("until"); v != "" {
			q.Set("until", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET","/incidents", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents — Create an incident
// ---------------------------------------------------------------------------

var incidentsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an incident",
	Long: `Create an incident synchronously without a corresponding event from a
monitoring service.

Scoped OAuth requires: incidents.write

Examples:
  # Minimal
  pdcli incidents create --title "The server is on fire" --service-id PWIXJZS

  # With priority and urgency
  pdcli incidents create \
    --title "The server is on fire" \
    --service-id PWIXJZS \
    --urgency high \
    --priority-id P53ZZH5 \
    --escalation-policy-id PT20YPA

  # With conference bridge
  pdcli incidents create \
    --title "DB failover in progress" \
    --service-id PWIXJZS \
    --conference-bridge-number "+1 415-555-1212,,,,1234#" \
    --conference-bridge-url "https://example.zoom.us/j/123456"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		title, _ := cmd.Flags().GetString("title")
		serviceID, _ := cmd.Flags().GetString("service-id")
		urgency, _ := cmd.Flags().GetString("urgency")
		priorityID, _ := cmd.Flags().GetString("priority-id")
		escalationPolicyID, _ := cmd.Flags().GetString("escalation-policy-id")
		assigneeIDs, _ := cmd.Flags().GetStringSlice("assignee-ids")
		incidentKey, _ := cmd.Flags().GetString("incident-key")
		incidentTypeName, _ := cmd.Flags().GetString("incident-type-name")
		bodyDetails, _ := cmd.Flags().GetString("body-details")
		bridgeNumber, _ := cmd.Flags().GetString("conference-bridge-number")
		bridgeURL, _ := cmd.Flags().GetString("conference-bridge-url")

		incident := map[string]any{
			"type":  "incident",
			"title": title,
			"service": map[string]any{
				"id":   serviceID,
				"type": "service_reference",
			},
		}

		if urgency != "" {
			incident["urgency"] = urgency
		}
		if priorityID != "" {
			incident["priority"] = map[string]any{
				"id":   priorityID,
				"type": "priority_reference",
			}
		}
		if escalationPolicyID != "" {
			incident["escalation_policy"] = map[string]any{
				"id":   escalationPolicyID,
				"type": "escalation_policy_reference",
			}
		}
		if len(assigneeIDs) > 0 {
			assignments := make([]map[string]any, len(assigneeIDs))
			for i, id := range assigneeIDs {
				assignments[i] = map[string]any{
					"assignee": map[string]any{
						"id":   id,
						"type": "user_reference",
					},
				}
			}
			incident["assignments"] = assignments
		}
		if incidentKey != "" {
			incident["incident_key"] = incidentKey
		}
		if incidentTypeName != "" {
			incident["incident_type"] = map[string]any{"name": incidentTypeName}
		}
		if bodyDetails != "" {
			incident["body"] = map[string]any{
				"type":    "incident_body",
				"details": bodyDetails,
			}
		}
		if bridgeNumber != "" || bridgeURL != "" {
			bridge := map[string]any{}
			if bridgeNumber != "" {
				bridge["conference_number"] = bridgeNumber
			}
			if bridgeURL != "" {
				bridge["conference_url"] = bridgeURL
			}
			incident["conference_bridge"] = bridge
		}

		payload, _ := json.Marshal(map[string]any{"incident": incident})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id} — Get an incident
// ---------------------------------------------------------------------------

var incidentsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an incident",
	Long:  `Get an incident by ID.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0], q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id} — Update an incident
// ---------------------------------------------------------------------------

var incidentsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an incident",
	Long: `Update an incident.

Scoped OAuth requires: incidents.write

Examples:
  # Acknowledge
  pdcli incidents update PT4KHLK --status acknowledged

  # Resolve with a resolution note
  pdcli incidents update PT4KHLK --status resolved --resolution "Root cause was a full disk"

  # Change title and urgency
  pdcli incidents update PT4KHLK --title "Updated title" --urgency low`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		status, _ := cmd.Flags().GetString("status")
		title, _ := cmd.Flags().GetString("title")
		urgency, _ := cmd.Flags().GetString("urgency")
		resolution, _ := cmd.Flags().GetString("resolution")
		escalationLevel, _ := cmd.Flags().GetInt("escalation-level")
		priorityID, _ := cmd.Flags().GetString("priority-id")
		escalationPolicyID, _ := cmd.Flags().GetString("escalation-policy-id")
		assigneeIDs, _ := cmd.Flags().GetStringSlice("assignee-ids")
		incidentTypeName, _ := cmd.Flags().GetString("incident-type-name")
		bridgeNumber, _ := cmd.Flags().GetString("conference-bridge-number")
		bridgeURL, _ := cmd.Flags().GetString("conference-bridge-url")

		incident := map[string]any{
			"type": "incident_reference",
		}

		if status != "" {
			incident["status"] = status
		}
		if title != "" {
			incident["title"] = title
		}
		if urgency != "" {
			incident["urgency"] = urgency
		}
		if resolution != "" {
			incident["resolution"] = resolution
		}
		if escalationLevel > 0 {
			incident["escalation_level"] = escalationLevel
		}
		if priorityID != "" {
			incident["priority"] = map[string]any{
				"id":   priorityID,
				"type": "priority_reference",
			}
		}
		if escalationPolicyID != "" {
			incident["escalation_policy"] = map[string]any{
				"id":   escalationPolicyID,
				"type": "escalation_policy_reference",
			}
		}
		if len(assigneeIDs) > 0 {
			assignments := make([]map[string]any, len(assigneeIDs))
			for i, id := range assigneeIDs {
				assignments[i] = map[string]any{
					"assignee": map[string]any{
						"id":   id,
						"type": "user_reference",
					},
				}
			}
			incident["assignments"] = assignments
		}
		if incidentTypeName != "" {
			incident["incident_type"] = map[string]any{"name": incidentTypeName}
		}
		if bridgeNumber != "" || bridgeURL != "" {
			bridge := map[string]any{}
			if bridgeNumber != "" {
				bridge["conference_number"] = bridgeNumber
			}
			if bridgeURL != "" {
				bridge["conference_url"] = bridgeURL
			}
			incident["conference_bridge"] = bridge
		}

		payload, _ := json.Marshal(map[string]any{"incident": incident})
		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents — Manage (bulk update) incidents
// ---------------------------------------------------------------------------

var incidentsManageCmd = &cobra.Command{
	Use:   "manage",
	Short: "Manage (bulk update) incidents",
	Long: `Acknowledge, resolve, or otherwise bulk-update multiple incidents.

Takes a JSON body with an array of incident objects to update.

Scoped OAuth requires: incidents.write

Example:
  pdcli incidents manage --body '[
    {"id": "PT4KHLK", "type": "incident_reference", "status": "acknowledged"},
    {"id": "PQMF62U", "type": "incident_reference", "status": "resolved"}
  ]'

The --body value should be the JSON array directly (the "incidents" wrapper is
added automatically).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		r, err := incidentReadBody(cmd)
		if err != nil {
			return err
		}
		bodyBytes, err := io.ReadAll(r)
		if err != nil {
			return err
		}

		// Wrap in {"incidents": ...} if the user passed a bare array.
		trimmed := strings.TrimSpace(string(bodyBytes))
		var payload string
		if strings.HasPrefix(trimmed, "[") {
			payload = `{"incidents":` + trimmed + `}`
		} else {
			payload = trimmed
		}

		raw, err := client.DoRaw(context.Background(), "PUT","/incidents", nil, strings.NewReader(payload))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/merge — Merge incidents
// ---------------------------------------------------------------------------

var incidentsMergeCmd = &cobra.Command{
	Use:   "merge <target_id>",
	Short: "Merge incidents into a target",
	Long: `Merge one or more source incidents into a target incident.

After the merge, the target incident will contain the source incidents' alerts,
and the source incidents will be resolved. An incident cannot have more than
1000 alerts.

Scoped OAuth requires: incidents.write

Examples:
  pdcli incidents merge PT4KHLK --source-ids P8JOGX7,PPVZH9X`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		sourceIDs, _ := cmd.Flags().GetStringSlice("source-ids")

		sources := make([]map[string]any, len(sourceIDs))
		for i, id := range sourceIDs {
			sources[i] = map[string]any{
				"id":   id,
				"type": "incident_reference",
			}
		}
		payload, _ := json.Marshal(map[string]any{"source_incidents": sources})
		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/merge", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/snooze — Snooze an incident
// ---------------------------------------------------------------------------

var incidentsSnoozeCmd = &cobra.Command{
	Use:   "snooze <id>",
	Short: "Snooze an incident",
	Long: `Snooze an incident for a given duration.

Scoped OAuth requires: incidents.write

Examples:
  # Snooze for 1 hour
  pdcli incidents snooze PT4KHLK --duration 3600

  # Snooze for 30 minutes
  pdcli incidents snooze PT4KHLK --duration 1800`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		duration, _ := cmd.Flags().GetInt("duration")

		payload, _ := json.Marshal(map[string]any{"duration": duration})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/snooze", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/alerts — List alerts
// ---------------------------------------------------------------------------

var incidentsListAlertsCmd = &cobra.Command{
	Use:   "list-alerts <id>",
	Short: "List alerts for an incident",
	Long:  `List alerts for an incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := incidentListQuery(cmd)
		if v, _ := cmd.Flags().GetString("alert-key"); v != "" {
			q.Set("alert_key", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("statuses"); len(v) > 0 {
			for _, s := range v {
				q.Add("statuses[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("sort-by"); v != "" {
			q.Set("sort_by", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/alerts", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/alerts — Manage (bulk update) alerts
// ---------------------------------------------------------------------------

var incidentsManageAlertsCmd = &cobra.Command{
	Use:   "manage-alerts <id>",
	Short: "Manage (bulk update) alerts for an incident",
	Long: `Bulk update alerts for an incident. Takes a JSON body.

Example:
  pdcli incidents manage-alerts PT4KHLK --body '[
    {"id": "PPVZH9X", "type": "alert", "status": "resolved"},
    {"id": "P8JOGX7", "type": "alert", "status": "resolved"}
  ]'

The --body value should be the JSON array directly (the "alerts" wrapper is
added automatically).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		r, err := incidentReadBody(cmd)
		if err != nil {
			return err
		}
		bodyBytes, err := io.ReadAll(r)
		if err != nil {
			return err
		}

		trimmed := strings.TrimSpace(string(bodyBytes))
		var payload string
		if strings.HasPrefix(trimmed, "[") {
			payload = `{"alerts":` + trimmed + `}`
		} else {
			payload = trimmed
		}

		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/alerts", nil, strings.NewReader(payload))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/alerts/{alert_id} — Get an alert
// ---------------------------------------------------------------------------

var incidentsGetAlertCmd = &cobra.Command{
	Use:   "get-alert <incident_id> <alert_id>",
	Short: "Get an alert",
	Long:  `Get an alert on an incident.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/alerts/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/alerts/{alert_id} — Update an alert
// ---------------------------------------------------------------------------

var incidentsUpdateAlertCmd = &cobra.Command{
	Use:   "update-alert <incident_id> <alert_id>",
	Short: "Update an alert",
	Long: `Update an alert on an incident.

Examples:
  # Resolve an alert
  pdcli incidents update-alert PT4KHLK PPVZH9X --status resolved`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		status, _ := cmd.Flags().GetString("status")
		incidentID, _ := cmd.Flags().GetString("incident-id")

		alert := map[string]any{
			"type": "alert",
		}
		if status != "" {
			alert["status"] = status
		}
		if incidentID != "" {
			alert["incident"] = map[string]any{
				"id":   incidentID,
				"type": "incident_reference",
			}
		}

		payload, _ := json.Marshal(map[string]any{"alert": alert})
		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/alerts/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/notes — List notes
// ---------------------------------------------------------------------------

var incidentsListNotesCmd = &cobra.Command{
	Use:   "list-notes <id>",
	Short: "List notes for an incident",
	Long:  `List notes for an incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/notes", nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/notes — Create a note
// ---------------------------------------------------------------------------

var incidentsCreateNoteCmd = &cobra.Command{
	Use:   "create-note <id>",
	Short: "Create a note on an incident",
	Long: `Create a note on an incident.

Examples:
  pdcli incidents create-note PT4KHLK --content "Firefighters are on the scene."`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		content, _ := cmd.Flags().GetString("content")

		payload, _ := json.Marshal(map[string]any{
			"note": map[string]any{"content": content},
		})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/notes", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/notes/{note_id} — Update a note
// ---------------------------------------------------------------------------

var incidentsUpdateNoteCmd = &cobra.Command{
	Use:   "update-note <incident_id> <note_id>",
	Short: "Update a note on an incident",
	Long: `Update a note on an incident.

Examples:
  pdcli incidents update-note PT4KHLK P1234AB --content "Updated note content."`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		content, _ := cmd.Flags().GetString("content")

		payload, _ := json.Marshal(map[string]any{
			"note": map[string]any{"content": content},
		})
		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/notes/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /incidents/{id}/notes/{note_id} — Delete a note
// ---------------------------------------------------------------------------

var incidentsDeleteNoteCmd = &cobra.Command{
	Use:   "delete-note <incident_id> <note_id>",
	Short: "Delete a note on an incident",
	Long: `Delete a note on an incident.

Examples:
  pdcli incidents delete-note PT4KHLK P1234AB`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE","/incidents/"+args[0]+"/notes/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/log_entries — List log entries
// ---------------------------------------------------------------------------

var incidentsListLogEntriesCmd = &cobra.Command{
	Use:   "list-log-entries <id>",
	Short: "List log entries for an incident",
	Long:  `List log entries for an incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := incidentListQuery(cmd)
		if v, _ := cmd.Flags().GetString("time-zone"); v != "" {
			q.Set("time_zone", v)
		}
		if v, _ := cmd.Flags().GetString("since"); v != "" {
			q.Set("since", v)
		}
		if v, _ := cmd.Flags().GetString("until"); v != "" {
			q.Set("until", v)
		}
		if v, _ := cmd.Flags().GetBool("is-overview"); v {
			q.Set("is_overview", "true")
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/log_entries", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/custom_fields/values — Get custom field values
// ---------------------------------------------------------------------------

var incidentsGetCustomFieldValuesCmd = &cobra.Command{
	Use:   "get-custom-field-values <id>",
	Short: "Get custom field values",
	Long:  `Get custom field values for an incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/custom_fields/values", nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/custom_fields/values — Update custom field values
// ---------------------------------------------------------------------------

var incidentsUpdateCustomFieldValuesCmd = &cobra.Command{
	Use:   "update-custom-field-values <id>",
	Short: "Update custom field values",
	Long: `Update custom field values for an incident. Takes a JSON body.

Example:
  pdcli incidents update-custom-field-values PT4KHLK --body '[
    {"name": "environment", "value": "production"}
  ]'

The --body value should be the JSON array directly (the "custom_fields" wrapper
is added automatically).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		r, err := incidentReadBody(cmd)
		if err != nil {
			return err
		}
		bodyBytes, err := io.ReadAll(r)
		if err != nil {
			return err
		}

		trimmed := strings.TrimSpace(string(bodyBytes))
		var payload string
		if strings.HasPrefix(trimmed, "[") {
			payload = `{"custom_fields":` + trimmed + `}`
		} else {
			payload = trimmed
		}

		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/custom_fields/values", nil, strings.NewReader(payload))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/business_services/impacts — List business service impacts
// ---------------------------------------------------------------------------

var incidentsListBusinessServiceImpactsCmd = &cobra.Command{
	Use:   "list-business-service-impacts <id>",
	Short: "List impacted business services",
	Long:  `List business services impacted by the given incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/business_services/impacts", nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/business_services/{business_service_id}/impacts
// ---------------------------------------------------------------------------

var incidentsSetBusinessServiceImpactCmd = &cobra.Command{
	Use:   "set-business-service-impact <incident_id> <business_service_id>",
	Short: "Set incident impact on a business service",
	Long: `Manually change an incident's impact on a business service.

Examples:
  pdcli incidents set-business-service-impact PT4KHLK PABC123 --relation impacted
  pdcli incidents set-business-service-impact PT4KHLK PABC123 --relation not_impacted`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		relation, _ := cmd.Flags().GetString("relation")

		payload, _ := json.Marshal(map[string]any{"relation": relation})
		path := "/incidents/" + args[0] + "/business_services/" + args[1] + "/impacts"
		raw, err := client.DoRaw(context.Background(), "PUT",path, nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/outlier_incident — Get outlier incident
// ---------------------------------------------------------------------------

var incidentsGetOutlierCmd = &cobra.Command{
	Use:   "get-outlier <id>",
	Short: "Get outlier incident",
	Long:  `Get outlier incident.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("since"); v != "" {
			q.Set("since", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("additional-details"); len(v) > 0 {
			for _, s := range v {
				q.Add("additional_details[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/outlier_incident", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/past_incidents — Get past incidents
// ---------------------------------------------------------------------------

var incidentsGetPastCmd = &cobra.Command{
	Use:   "get-past <id>",
	Short: "Get past incidents",
	Long:  `Get past incidents.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetBool("total"); v {
			q.Set("total", "true")
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/past_incidents", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/related_incidents — Get related incidents
// ---------------------------------------------------------------------------

var incidentsGetRelatedCmd = &cobra.Command{
	Use:   "get-related <id>",
	Short: "Get related incidents",
	Long:  `Get related incidents.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("additional-details"); len(v) > 0 {
			for _, s := range v {
				q.Add("additional_details[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/related_incidents", q, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/responder_requests — Create a responder request
// ---------------------------------------------------------------------------

var incidentsCreateResponderRequestCmd = &cobra.Command{
	Use:   "create-responder-request <id>",
	Short: "Create a responder request",
	Long: `Create a responder request for an incident.

Target IDs can be user IDs or escalation policy IDs. Use --target-type to
specify what kind (default: user_reference).

Examples:
  # Request a user
  pdcli incidents create-responder-request PT4KHLK \
    --requester-id PL1JMK5 \
    --message "Please help with this issue" \
    --target-ids PJ25ZYX

  # Request a user and an escalation policy
  pdcli incidents create-responder-request PT4KHLK \
    --requester-id PL1JMK5 \
    --message "Need help" \
    --target-ids PJ25ZYX,PEP12AB \
    --target-types user_reference,escalation_policy_reference`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		requesterID, _ := cmd.Flags().GetString("requester-id")
		message, _ := cmd.Flags().GetString("message")
		targetIDs, _ := cmd.Flags().GetStringSlice("target-ids")
		targetTypes, _ := cmd.Flags().GetStringSlice("target-types")

		targets := make([]map[string]any, len(targetIDs))
		for i, id := range targetIDs {
			typ := "user_reference"
			if i < len(targetTypes) {
				typ = targetTypes[i]
			}
			targets[i] = map[string]any{
				"responder_request_target": map[string]any{
					"id":   id,
					"type": typ,
				},
			}
		}

		payload, _ := json.Marshal(map[string]any{
			"requester_id":              requesterID,
			"message":                   message,
			"responder_request_targets": targets,
		})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/responder_requests", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /incidents/{id}/responder_requests/cancel — Cancel responder requests
// ---------------------------------------------------------------------------

var incidentsCancelResponderRequestsCmd = &cobra.Command{
	Use:   "cancel-responder-requests <id>",
	Short: "Cancel responder requests",
	Long: `Cancel responder requests for an incident.

Examples:
  pdcli incidents cancel-responder-requests PT4KHLK \
    --requester-id PL1JMK5 \
    --target-ids PJ25ZYX,PEP12AB \
    --target-types user_reference,escalation_policy_reference`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		requesterID, _ := cmd.Flags().GetString("requester-id")
		targetIDs, _ := cmd.Flags().GetStringSlice("target-ids")
		targetTypes, _ := cmd.Flags().GetStringSlice("target-types")

		targets := make([]map[string]any, len(targetIDs))
		for i, id := range targetIDs {
			typ := "user_reference"
			if i < len(targetTypes) {
				typ = targetTypes[i]
			}
			targets[i] = map[string]any{
				"type": typ,
				"id":   id,
			}
		}

		payload, _ := json.Marshal(map[string]any{
			"requester_id":              requesterID,
			"responder_request_targets": targets,
		})
		raw, err := client.DoRaw(context.Background(), "PUT","/incidents/"+args[0]+"/responder_requests/cancel", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/status_updates — Create a status update
// ---------------------------------------------------------------------------

var incidentsCreateStatusUpdateCmd = &cobra.Command{
	Use:   "create-status-update <id>",
	Short: "Create a status update on an incident",
	Long: `Create a status update on an incident.

Examples:
  pdcli incidents create-status-update PT4KHLK --message "The server fire is spreading."

  # With HTML email content
  pdcli incidents create-status-update PT4KHLK \
    --message "The server fire is spreading." \
    --subject "Server Fire Update" \
    --html-message "<h1>Server is still on fire</h1>"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		message, _ := cmd.Flags().GetString("message")
		subject, _ := cmd.Flags().GetString("subject")
		htmlMessage, _ := cmd.Flags().GetString("html-message")

		body := map[string]any{
			"message": message,
		}
		if subject != "" {
			body["subject"] = subject
		}
		if htmlMessage != "" {
			body["html_message"] = htmlMessage
		}

		payload, _ := json.Marshal(body)
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/status_updates", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/status_updates/subscribers — List notification subscribers
// ---------------------------------------------------------------------------

var incidentsListNotificationSubscribersCmd = &cobra.Command{
	Use:   "list-notification-subscribers <id>",
	Short: "List notification subscribers",
	Long:  `List notification subscribers for an incident's status updates.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET","/incidents/"+args[0]+"/status_updates/subscribers", nil, nil)
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/status_updates/subscribers — Add notification subscribers
// ---------------------------------------------------------------------------

var incidentsAddNotificationSubscribersCmd = &cobra.Command{
	Use:   "add-notification-subscribers <id>",
	Short: "Add notification subscribers",
	Long: `Add notification subscribers to an incident.

Examples:
  pdcli incidents add-notification-subscribers PT4KHLK \
    --subscriber-ids PD1234,PD1235 \
    --subscriber-types team,user`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		ids, _ := cmd.Flags().GetStringSlice("subscriber-ids")
		types, _ := cmd.Flags().GetStringSlice("subscriber-types")

		subs := make([]map[string]any, len(ids))
		for i, id := range ids {
			typ := "user"
			if i < len(types) {
				typ = types[i]
			}
			subs[i] = map[string]any{
				"subscriber_id":   id,
				"subscriber_type": typ,
			}
		}

		payload, _ := json.Marshal(map[string]any{"subscribers": subs})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/status_updates/subscribers", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /incidents/{id}/status_updates/unsubscribe — Remove notification subscriber
// ---------------------------------------------------------------------------

var incidentsRemoveNotificationSubscriberCmd = &cobra.Command{
	Use:   "remove-notification-subscriber <id>",
	Short: "Remove a notification subscriber",
	Long: `Remove a notification subscriber from an incident.

Examples:
  pdcli incidents remove-notification-subscriber PT4KHLK \
    --subscriber-ids PD1234 \
    --subscriber-types user`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		ids, _ := cmd.Flags().GetStringSlice("subscriber-ids")
		types, _ := cmd.Flags().GetStringSlice("subscriber-types")

		subs := make([]map[string]any, len(ids))
		for i, id := range ids {
			typ := "user"
			if i < len(types) {
				typ = types[i]
			}
			subs[i] = map[string]any{
				"subscriber_id":   id,
				"subscriber_type": typ,
			}
		}

		payload, _ := json.Marshal(map[string]any{"subscribers": subs})
		raw, err := client.DoRaw(context.Background(), "POST","/incidents/"+args[0]+"/status_updates/unsubscribe", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		incidentOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// Registration
// ---------------------------------------------------------------------------

func init() {
	// list
	f := incidentsListCmd.Flags()
	f.String("limit", "", "Number of results per page (max 100)")
	f.String("offset", "", "Offset to start pagination search results")
	f.Bool("total", false, "Include total count in response")
	f.String("date-range", "", `When set to "all", since/until are ignored`)
	f.String("incident-key", "", "Incident de-duplication key")
	f.StringSlice("service-ids", nil, "Filter by service IDs")
	f.StringSlice("team-ids", nil, "Filter by team IDs")
	f.StringSlice("user-ids", nil, "Filter by assigned user IDs")
	f.StringSlice("urgencies", nil, "Filter by urgency (high, low)")
	f.String("time-zone", "", "Time zone for results")
	f.StringSlice("statuses", nil, "Filter by status (triggered, acknowledged, resolved)")
	f.String("sort-by", "", "Sort field and direction (e.g. created_at:desc)")
	f.StringSlice("include", nil, "Additional details to include")
	f.String("since", "", "Start of date range (ISO 8601)")
	f.String("until", "", "End of date range (ISO 8601)")

	// create
	f = incidentsCreateCmd.Flags()
	f.String("title", "", "Incident title (required)")
	f.String("service-id", "", "Service ID to create the incident on (required)")
	f.String("urgency", "", "Urgency: high, low")
	f.String("priority-id", "", "Priority ID")
	f.String("escalation-policy-id", "", "Escalation policy ID")
	f.StringSlice("assignee-ids", nil, "User IDs to assign (cannot use with --escalation-policy-id)")
	f.String("incident-key", "", "Incident de-duplication key")
	f.String("incident-type-name", "", "Incident type name (e.g. major_incident)")
	f.String("body-details", "", "Additional incident details (free-form text)")
	f.String("conference-bridge-number", "", "Conference bridge phone number")
	f.String("conference-bridge-url", "", "Conference bridge URL")
	_ = incidentsCreateCmd.MarkFlagRequired("title")
	_ = incidentsCreateCmd.MarkFlagRequired("service-id")

	// get
	incidentsGetCmd.Flags().StringSlice("include", nil, "Additional details to include")

	// update
	f = incidentsUpdateCmd.Flags()
	f.String("status", "", "New status: triggered, acknowledged, resolved")
	f.String("title", "", "New title")
	f.String("urgency", "", "Urgency: high, low")
	f.String("resolution", "", "Resolution note (used when setting status to resolved)")
	f.Int("escalation-level", 0, "Escalate to this level in the escalation policy")
	f.String("priority-id", "", "Priority ID")
	f.String("escalation-policy-id", "", "Escalation policy ID")
	f.StringSlice("assignee-ids", nil, "User IDs to assign")
	f.String("incident-type-name", "", "Incident type name")
	f.String("conference-bridge-number", "", "Conference bridge phone number")
	f.String("conference-bridge-url", "", "Conference bridge URL")

	// manage (bulk)
	incidentsManageCmd.Flags().String("body", "", "JSON array of incident updates")

	// merge
	f = incidentsMergeCmd.Flags()
	f.StringSlice("source-ids", nil, "IDs of source incidents to merge (required)")
	_ = incidentsMergeCmd.MarkFlagRequired("source-ids")

	// snooze
	f = incidentsSnoozeCmd.Flags()
	f.Int("duration", 0, "Duration to snooze in seconds (required)")
	_ = incidentsSnoozeCmd.MarkFlagRequired("duration")

	// list-alerts
	f = incidentsListAlertsCmd.Flags()
	f.String("limit", "", "Number of results per page")
	f.String("offset", "", "Offset to start pagination search results")
	f.Bool("total", false, "Include total count in response")
	f.String("alert-key", "", "Alert de-duplication key")
	f.StringSlice("statuses", nil, "Filter by status (triggered, resolved)")
	f.String("sort-by", "", "Sort field and direction")
	f.StringSlice("include", nil, "Additional details to include")

	// manage-alerts (bulk)
	incidentsManageAlertsCmd.Flags().String("body", "", "JSON array of alert updates")

	// update-alert
	f = incidentsUpdateAlertCmd.Flags()
	f.String("status", "", "New status: resolved, triggered")
	f.String("incident-id", "", "Move alert to a different incident")

	// create-note
	f = incidentsCreateNoteCmd.Flags()
	f.String("content", "", "Note content (required)")
	_ = incidentsCreateNoteCmd.MarkFlagRequired("content")

	// update-note
	f = incidentsUpdateNoteCmd.Flags()
	f.String("content", "", "Note content (required)")
	_ = incidentsUpdateNoteCmd.MarkFlagRequired("content")

	// set-business-service-impact
	f = incidentsSetBusinessServiceImpactCmd.Flags()
	f.String("relation", "", "Relation: impacted, not_impacted (required)")
	_ = incidentsSetBusinessServiceImpactCmd.MarkFlagRequired("relation")

	// list-log-entries
	f = incidentsListLogEntriesCmd.Flags()
	f.String("limit", "", "Number of results per page")
	f.String("offset", "", "Offset to start pagination search results")
	f.Bool("total", false, "Include total count in response")
	f.String("time-zone", "", "Time zone for results")
	f.String("since", "", "Start of date range")
	f.String("until", "", "End of date range")
	f.Bool("is-overview", false, "Return only the most important log entries")
	f.StringSlice("include", nil, "Additional models to include")

	// update-custom-field-values (bulk)
	incidentsUpdateCustomFieldValuesCmd.Flags().String("body", "", "JSON array of custom field values")

	// get-outlier
	f = incidentsGetOutlierCmd.Flags()
	f.String("since", "", "Start of date range")
	f.StringSlice("additional-details", nil, "Additional details to include")

	// get-past
	f = incidentsGetPastCmd.Flags()
	f.String("limit", "", "Number of results per page")
	f.Bool("total", false, "Include total count")

	// get-related
	incidentsGetRelatedCmd.Flags().StringSlice("additional-details", nil, "Additional details to include")

	// create-responder-request
	f = incidentsCreateResponderRequestCmd.Flags()
	f.String("requester-id", "", "User ID of the requester (required)")
	f.String("message", "", "Message sent with the responder request (required)")
	f.StringSlice("target-ids", nil, "IDs of users or escalation policies to request (required)")
	f.StringSlice("target-types", nil, "Types for each target ID (user_reference or escalation_policy_reference, default: user_reference)")
	_ = incidentsCreateResponderRequestCmd.MarkFlagRequired("requester-id")
	_ = incidentsCreateResponderRequestCmd.MarkFlagRequired("message")
	_ = incidentsCreateResponderRequestCmd.MarkFlagRequired("target-ids")

	// cancel-responder-requests
	f = incidentsCancelResponderRequestsCmd.Flags()
	f.String("requester-id", "", "User ID of the requester (required)")
	f.StringSlice("target-ids", nil, "IDs of targets to cancel (required)")
	f.StringSlice("target-types", nil, "Types for each target ID (user_reference or escalation_policy_reference, default: user_reference)")
	_ = incidentsCancelResponderRequestsCmd.MarkFlagRequired("requester-id")
	_ = incidentsCancelResponderRequestsCmd.MarkFlagRequired("target-ids")

	// create-status-update
	f = incidentsCreateStatusUpdateCmd.Flags()
	f.String("message", "", "Status update message (required)")
	f.String("subject", "", "Subject for custom HTML email status update")
	f.String("html-message", "", "HTML content for custom HTML email status update")
	_ = incidentsCreateStatusUpdateCmd.MarkFlagRequired("message")

	// add-notification-subscribers
	f = incidentsAddNotificationSubscribersCmd.Flags()
	f.StringSlice("subscriber-ids", nil, "IDs of subscribers to add (required)")
	f.StringSlice("subscriber-types", nil, "Types for each subscriber (user or team, default: user)")
	_ = incidentsAddNotificationSubscribersCmd.MarkFlagRequired("subscriber-ids")

	// remove-notification-subscriber
	f = incidentsRemoveNotificationSubscriberCmd.Flags()
	f.StringSlice("subscriber-ids", nil, "IDs of subscribers to remove (required)")
	f.StringSlice("subscriber-types", nil, "Types for each subscriber (user or team, default: user)")
	_ = incidentsRemoveNotificationSubscriberCmd.MarkFlagRequired("subscriber-ids")

	incidentsCmd.AddCommand(
		incidentsListCmd,
		incidentsCreateCmd,
		incidentsGetCmd,
		incidentsUpdateCmd,
		incidentsManageCmd,
		incidentsMergeCmd,
		incidentsSnoozeCmd,

		incidentsListAlertsCmd,
		incidentsManageAlertsCmd,
		incidentsGetAlertCmd,
		incidentsUpdateAlertCmd,

		incidentsListNotesCmd,
		incidentsCreateNoteCmd,
		incidentsUpdateNoteCmd,
		incidentsDeleteNoteCmd,

		incidentsListLogEntriesCmd,

		incidentsGetCustomFieldValuesCmd,
		incidentsUpdateCustomFieldValuesCmd,

		incidentsListBusinessServiceImpactsCmd,
		incidentsSetBusinessServiceImpactCmd,

		incidentsGetOutlierCmd,
		incidentsGetPastCmd,
		incidentsGetRelatedCmd,

		incidentsCreateResponderRequestCmd,
		incidentsCancelResponderRequestsCmd,

		incidentsCreateStatusUpdateCmd,
		incidentsListNotificationSubscribersCmd,
		incidentsAddNotificationSubscribersCmd,
		incidentsRemoveNotificationSubscriberCmd,
	)
	rootCmd.AddCommand(incidentsCmd)
}
