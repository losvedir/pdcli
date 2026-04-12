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

// Automation Actions — PagerDuty OpenAPI spec tag "Automation Actions".

var automationActionsCmd = &cobra.Command{
	Use:   "automation-actions",
	Short: "Manage PagerDuty Automation Actions, runners, and invocations.",
	Long: `Automation Actions invoke jobs that are staged in Runbook Automation or Process
Automation. This command group covers:

  * actions       — create/list/get/update/delete automation actions
  * invocations   — invoke an action; list and get invocations
  * runners       — create/list/get/update/delete runners
  * associations  — attach actions to services/teams, and runners to teams`,
}

// ---------------------------------------------------------------------------
// shared helpers
// ---------------------------------------------------------------------------

func aaOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

func aaSendJSON(method, path string, query url.Values, body map[string]any) error {
	client := pd.NewClient(requireToken())
	var reader *strings.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		reader = strings.NewReader(string(payload))
	}
	var raw []byte
	var err error
	if reader != nil {
		raw, err = client.DoRaw(context.Background(), method, path, query, reader)
	} else {
		raw, err = client.DoRaw(context.Background(), method, path, query, nil)
	}
	if err != nil {
		return err
	}
	aaOutput(raw)
	return nil
}

func aaGet(path string, query url.Values) error {
	return aaSendJSON("GET", path, query, nil)
}

func aaDelete(path string) error {
	return aaSendJSON("DELETE", path, nil, nil)
}

// refList maps a StringSlice of IDs to the array-of-references shape the API
// expects, e.g. [{"id":"PXYZ","type":"team_reference"}, ...].
func aaRefList(ids []string, refType string) []map[string]any {
	out := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		out = append(out, map[string]any{"id": id, "type": refType})
	}
	return out
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions — List Automation Actions
// ---------------------------------------------------------------------------

var aaListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Automation Actions",
	Long: `Lists Automation Actions matching provided query params. Results are sorted
alphabetically and paginated via cursor.

Examples:
  pdcli automation-actions list
  pdcli automation-actions list --name apache --action-type script
  pdcli automation-actions list --runner-id any --team-id PQ9K7I8
  pdcli automation-actions list --limit 25 --cursor <next_cursor>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("cursor"); v != "" {
			q.Set("cursor", v)
		}
		if v, _ := cmd.Flags().GetString("name"); v != "" {
			q.Set("name", v)
		}
		if v, _ := cmd.Flags().GetString("runner-id"); v != "" {
			q.Set("runner_id", v)
		}
		if v, _ := cmd.Flags().GetString("classification"); v != "" {
			q.Set("classification", v)
		}
		if v, _ := cmd.Flags().GetString("team-id"); v != "" {
			q.Set("team_id", v)
		}
		if v, _ := cmd.Flags().GetString("service-id"); v != "" {
			q.Set("service_id", v)
		}
		if v, _ := cmd.Flags().GetString("action-type"); v != "" {
			q.Set("action_type", v)
		}
		return aaGet("/automation_actions/actions", q)
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/actions — Create an Automation Action
// ---------------------------------------------------------------------------

var aaCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Automation Action",
	Long: `Create a Script or Process Automation action.

The required action_data_reference depends on --action-type:
  * script              — provide --script (the script body)
  * process_automation  — provide --process-automation-job-id

Examples:
  pdcli automation-actions create \
    --action-type script \
    --name "Java version" \
    --description "Print the installed Java version" \
    --script "java --version" \
    --runner 01COQFFNVWIONSLY8C66YTU2O5

  pdcli automation-actions create \
    --action-type process_automation \
    --name "Restart Apache" \
    --description "Runs the restart-apache job" \
    --process-automation-job-id 79c199bba1aff6e519f198457f5ec0fc \
    --process-automation-job-arguments "-env production" \
    --service-ids PRDRWUJ --team-ids PQ9K7I8`,
	RunE: func(cmd *cobra.Command, args []string) error {
		action := map[string]any{}
		action["name"], _ = cmd.Flags().GetString("name")
		action["description"], _ = cmd.Flags().GetString("description")
		actionType, _ := cmd.Flags().GetString("action-type")
		action["action_type"] = actionType

		if v, _ := cmd.Flags().GetString("action-classification"); v != "" {
			action["action_classification"] = v
		}
		if v, _ := cmd.Flags().GetString("runner"); v != "" {
			action["runner"] = v
		}

		dataRef := map[string]any{}
		switch actionType {
		case "script":
			script, _ := cmd.Flags().GetString("script")
			if script == "" {
				return fmt.Errorf("--script is required when --action-type is script")
			}
			dataRef["script"] = script
			if v, _ := cmd.Flags().GetString("invocation-command"); v != "" {
				dataRef["invocation_command"] = v
			}
		case "process_automation":
			jobID, _ := cmd.Flags().GetString("process-automation-job-id")
			if jobID == "" {
				return fmt.Errorf("--process-automation-job-id is required when --action-type is process_automation")
			}
			dataRef["process_automation_job_id"] = jobID
			if v, _ := cmd.Flags().GetString("process-automation-job-arguments"); v != "" {
				dataRef["process_automation_job_arguments"] = v
			}
			if v, _ := cmd.Flags().GetString("process-automation-node-filter"); v != "" {
				dataRef["process_automation_node_filter"] = v
			}
		default:
			return fmt.Errorf("--action-type must be 'script' or 'process_automation'")
		}
		action["action_data_reference"] = dataRef

		if v, _ := cmd.Flags().GetStringSlice("service-ids"); len(v) > 0 {
			action["services"] = aaRefList(v, "service_reference")
		}
		if v, _ := cmd.Flags().GetStringSlice("team-ids"); len(v) > 0 {
			action["teams"] = aaRefList(v, "team_reference")
		}

		for _, b := range []struct{ flag, key string }{
			{"only-invocable-on-unresolved-incidents", "only_invocable_on_unresolved_incidents"},
			{"allow-invocation-manually", "allow_invocation_manually"},
			{"allow-invocation-from-event-orchestration", "allow_invocation_from_event_orchestration"},
			{"map-to-all-services", "map_to_all_services"},
		} {
			if cmd.Flags().Changed(b.flag) {
				v, _ := cmd.Flags().GetBool(b.flag)
				action[b.key] = v
			}
		}

		return aaSendJSON("POST", "/automation_actions/actions", nil, map[string]any{"action": action})
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions/{id} — Get an Automation Action
// ---------------------------------------------------------------------------

var aaGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an Automation Action",
	Long: `Get an Automation Action by ID.

Example:
  pdcli automation-actions get 01DA2MLYN0J5EFC1LKWXUKDDKT`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/actions/"+args[0], nil)
	},
}

// ---------------------------------------------------------------------------
// PUT /automation_actions/actions/{id} — Update an Automation Action
// ---------------------------------------------------------------------------

var aaUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Automation Action",
	Long: `Update an Automation Action. --action-type is required so the API can select
the correct request schema. Services and teams cannot be modified through this
endpoint — use associate-service / associate-team / disassociate-* instead.

Example:
  pdcli automation-actions update 01DA2MLYN0J5EFC1LKWXUKDDKT \
    --action-type script \
    --name "Java version (updated)" \
    --script "java -version"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		action := map[string]any{}
		actionType, _ := cmd.Flags().GetString("action-type")
		action["action_type"] = actionType

		if v, _ := cmd.Flags().GetString("name"); v != "" {
			action["name"] = v
		}
		if v, _ := cmd.Flags().GetString("description"); v != "" {
			action["description"] = v
		}
		if v, _ := cmd.Flags().GetString("action-classification"); v != "" {
			action["action_classification"] = v
		}
		if v, _ := cmd.Flags().GetString("runner"); v != "" {
			action["runner"] = v
		}

		dataRef := map[string]any{}
		switch actionType {
		case "script":
			if v, _ := cmd.Flags().GetString("script"); v != "" {
				dataRef["script"] = v
			}
			if v, _ := cmd.Flags().GetString("invocation-command"); v != "" {
				dataRef["invocation_command"] = v
			}
		case "process_automation":
			if v, _ := cmd.Flags().GetString("process-automation-job-id"); v != "" {
				dataRef["process_automation_job_id"] = v
			}
			if v, _ := cmd.Flags().GetString("process-automation-job-arguments"); v != "" {
				dataRef["process_automation_job_arguments"] = v
			}
			if v, _ := cmd.Flags().GetString("process-automation-node-filter"); v != "" {
				dataRef["process_automation_node_filter"] = v
			}
		default:
			return fmt.Errorf("--action-type must be 'script' or 'process_automation'")
		}
		if len(dataRef) > 0 {
			action["action_data_reference"] = dataRef
		}

		for _, b := range []struct{ flag, key string }{
			{"only-invocable-on-unresolved-incidents", "only_invocable_on_unresolved_incidents"},
			{"allow-invocation-manually", "allow_invocation_manually"},
			{"allow-invocation-from-event-orchestration", "allow_invocation_from_event_orchestration"},
			{"map-to-all-services", "map_to_all_services"},
		} {
			if cmd.Flags().Changed(b.flag) {
				v, _ := cmd.Flags().GetBool(b.flag)
				action[b.key] = v
			}
		}

		return aaSendJSON("PUT", "/automation_actions/actions/"+args[0], nil, map[string]any{"action": action})
	},
}

// ---------------------------------------------------------------------------
// DELETE /automation_actions/actions/{id} — Delete an Automation Action
// ---------------------------------------------------------------------------

var aaDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Automation Action",
	Long: `Delete an Automation Action by ID.

Example:
  pdcli automation-actions delete 01DA2MLYN0J5EFC1LKWXUKDDKT`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaDelete("/automation_actions/actions/" + args[0])
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/actions/{id}/invocations — Create an Invocation
// ---------------------------------------------------------------------------

var aaInvokeCmd = &cobra.Command{
	Use:   "invoke <id>",
	Short: "Invoke an Automation Action",
	Long: `Invoke an Automation Action against an incident.

Example:
  pdcli automation-actions invoke 01DAW70HK24JZORNE0P9C2V1L9 \
    --incident-id Q2LAR4ADCXC8IB`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		incidentID, _ := cmd.Flags().GetString("incident-id")
		metadata := map[string]any{"incident_id": incidentID}
		if v, _ := cmd.Flags().GetString("alert-id"); v != "" {
			metadata["alert_id"] = v
		}
		body := map[string]any{
			"invocation": map[string]any{"metadata": metadata},
		}
		return aaSendJSON("POST", "/automation_actions/actions/"+args[0]+"/invocations", nil, body)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions/{id}/services — list service associations
// ---------------------------------------------------------------------------

var aaListServicesCmd = &cobra.Command{
	Use:   "list-services <id>",
	Short: "List services associated with an Automation Action",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/actions/"+args[0]+"/services", nil)
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/actions/{id}/services — associate with a service
// ---------------------------------------------------------------------------

var aaAssociateServiceCmd = &cobra.Command{
	Use:   "associate-service <id> <service_id>",
	Short: "Associate an Automation Action with a service",
	Long: `Attach an Automation Action to a service.

Example:
  pdcli automation-actions associate-service 01DAW70HK24JZORNE0P9C2V1L9 PRDRWUJ`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		body := map[string]any{
			"service": map[string]any{"id": args[1], "type": "service_reference"},
		}
		return aaSendJSON("POST", "/automation_actions/actions/"+args[0]+"/services", nil, body)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions/{id}/services/{service_id}
// ---------------------------------------------------------------------------

var aaGetServiceCmd = &cobra.Command{
	Use:   "get-service <id> <service_id>",
	Short: "Get the details of an Action / service relation",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/actions/"+args[0]+"/services/"+args[1], nil)
	},
}

// ---------------------------------------------------------------------------
// DELETE /automation_actions/actions/{id}/services/{service_id}
// ---------------------------------------------------------------------------

var aaDisassociateServiceCmd = &cobra.Command{
	Use:   "disassociate-service <id> <service_id>",
	Short: "Disassociate an Automation Action from a service",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaDelete("/automation_actions/actions/" + args[0] + "/services/" + args[1])
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions/{id}/teams — list team associations
// ---------------------------------------------------------------------------

var aaListTeamsCmd = &cobra.Command{
	Use:   "list-teams <id>",
	Short: "List teams associated with an Automation Action",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/actions/"+args[0]+"/teams", nil)
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/actions/{id}/teams — associate with a team
// ---------------------------------------------------------------------------

var aaAssociateTeamCmd = &cobra.Command{
	Use:   "associate-team <id> <team_id>",
	Short: "Associate an Automation Action with a team",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		body := map[string]any{
			"team": map[string]any{"id": args[1], "type": "team_reference"},
		}
		return aaSendJSON("POST", "/automation_actions/actions/"+args[0]+"/teams", nil, body)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/actions/{id}/teams/{team_id}
// ---------------------------------------------------------------------------

var aaGetTeamCmd = &cobra.Command{
	Use:   "get-team <id> <team_id>",
	Short: "Get the details of an Action / team relation",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/actions/"+args[0]+"/teams/"+args[1], nil)
	},
}

// ---------------------------------------------------------------------------
// DELETE /automation_actions/actions/{id}/teams/{team_id}
// ---------------------------------------------------------------------------

var aaDisassociateTeamCmd = &cobra.Command{
	Use:   "disassociate-team <id> <team_id>",
	Short: "Disassociate an Automation Action from a team",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaDelete("/automation_actions/actions/" + args[0] + "/teams/" + args[1])
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/invocations — List Invocations
// ---------------------------------------------------------------------------

var aaListInvocationsCmd = &cobra.Command{
	Use:   "list-invocations",
	Short: "List Automation Action invocations",
	Long: `List Automation Action invocations, sorted by creation time (newest first).
At most 25 invocations are returned.

Examples:
  pdcli automation-actions list-invocations
  pdcli automation-actions list-invocations --invocation-state completed
  pdcli automation-actions list-invocations --action-id 01DAW70HK24JZORNE0P9C2V1L9`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("invocation-state"); v != "" {
			q.Set("invocation_state", v)
		}
		if v, _ := cmd.Flags().GetString("not-invocation-state"); v != "" {
			q.Set("not_invocation_state", v)
		}
		if v, _ := cmd.Flags().GetString("incident-id"); v != "" {
			q.Set("incident_id", v)
		}
		if v, _ := cmd.Flags().GetString("action-id"); v != "" {
			q.Set("action_id", v)
		}
		return aaGet("/automation_actions/invocations", q)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/invocations/{id} — Get an Invocation
// ---------------------------------------------------------------------------

var aaGetInvocationCmd = &cobra.Command{
	Use:   "get-invocation <id>",
	Short: "Get an Automation Action invocation",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/invocations/"+args[0], nil)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/runners — List runners
// ---------------------------------------------------------------------------

var aaListRunnersCmd = &cobra.Command{
	Use:   "list-runners",
	Short: "List Automation Action runners",
	Long: `List Automation Action runners, sorted alphabetically and paginated via cursor.

Examples:
  pdcli automation-actions list-runners
  pdcli automation-actions list-runners --name prod --include associated_actions`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("cursor"); v != "" {
			q.Set("cursor", v)
		}
		if v, _ := cmd.Flags().GetString("name"); v != "" {
			q.Set("name", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		return aaGet("/automation_actions/runners", q)
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/runners — Create a runner
// ---------------------------------------------------------------------------

var aaCreateRunnerCmd = &cobra.Command{
	Use:   "create-runner",
	Short: "Create an Automation Action runner",
	Long: `Create a sidecar or runbook runner.

For --runner-type runbook, --runbook-base-uri and --runbook-api-key are required.

Examples:
  pdcli automation-actions create-runner \
    --runner-type sidecar \
    --name "us-west-2 prod sidecar" \
    --description "us-west-2 prod sidecar runner" \
    --team-ids PQ9K7I8

  pdcli automation-actions create-runner \
    --runner-type runbook \
    --name "us-west-2 prod runbook" \
    --description "us-west-2 prod runbook runner" \
    --runbook-base-uri acme.prod \
    --runbook-api-key <key>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		runner := map[string]any{}
		runnerType, _ := cmd.Flags().GetString("runner-type")
		runner["runner_type"] = runnerType
		runner["name"], _ = cmd.Flags().GetString("name")
		runner["description"], _ = cmd.Flags().GetString("description")

		switch runnerType {
		case "sidecar":
			// nothing extra required
		case "runbook":
			baseURI, _ := cmd.Flags().GetString("runbook-base-uri")
			apiKey, _ := cmd.Flags().GetString("runbook-api-key")
			if baseURI == "" || apiKey == "" {
				return fmt.Errorf("--runbook-base-uri and --runbook-api-key are required when --runner-type is runbook")
			}
			runner["runbook_base_uri"] = baseURI
			runner["runbook_api_key"] = apiKey
		default:
			return fmt.Errorf("--runner-type must be 'sidecar' or 'runbook'")
		}

		if v, _ := cmd.Flags().GetStringSlice("team-ids"); len(v) > 0 {
			runner["teams"] = aaRefList(v, "team_reference")
		}

		return aaSendJSON("POST", "/automation_actions/runners", nil, map[string]any{"runner": runner})
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/runners/{id} — Get a runner
// ---------------------------------------------------------------------------

var aaGetRunnerCmd = &cobra.Command{
	Use:   "get-runner <id>",
	Short: "Get an Automation Action runner",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/runners/"+args[0], nil)
	},
}

// ---------------------------------------------------------------------------
// PUT /automation_actions/runners/{id} — Update a runner
// ---------------------------------------------------------------------------

var aaUpdateRunnerCmd = &cobra.Command{
	Use:   "update-runner <id>",
	Short: "Update an Automation Action runner",
	Long: `Update a runner. --runner-type is required so the API can select the correct
request schema. Team associations are managed via associate-runner-team /
disassociate-runner-team.

Example:
  pdcli automation-actions update-runner 01DA2MLYN0J5EFC1LKWXUKDDKT \
    --runner-type sidecar --description "updated description"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		runner := map[string]any{}
		runnerType, _ := cmd.Flags().GetString("runner-type")
		runner["runner_type"] = runnerType

		if v, _ := cmd.Flags().GetString("name"); v != "" {
			runner["name"] = v
		}
		if v, _ := cmd.Flags().GetString("description"); v != "" {
			runner["description"] = v
		}

		switch runnerType {
		case "sidecar":
			// no extra fields
		case "runbook":
			if v, _ := cmd.Flags().GetString("runbook-base-uri"); v != "" {
				runner["runbook_base_uri"] = v
			}
			if v, _ := cmd.Flags().GetString("runbook-api-key"); v != "" {
				runner["runbook_api_key"] = v
			}
		default:
			return fmt.Errorf("--runner-type must be 'sidecar' or 'runbook'")
		}

		return aaSendJSON("PUT", "/automation_actions/runners/"+args[0], nil, map[string]any{"runner": runner})
	},
}

// ---------------------------------------------------------------------------
// DELETE /automation_actions/runners/{id} — Delete a runner
// ---------------------------------------------------------------------------

var aaDeleteRunnerCmd = &cobra.Command{
	Use:   "delete-runner <id>",
	Short: "Delete an Automation Action runner",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaDelete("/automation_actions/runners/" + args[0])
	},
}

// ---------------------------------------------------------------------------
// POST /automation_actions/runners/{id}/teams — associate runner with team
// ---------------------------------------------------------------------------

var aaAssociateRunnerTeamCmd = &cobra.Command{
	Use:   "associate-runner-team <id> <team_id>",
	Short: "Associate a runner with a team",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		body := map[string]any{
			"team": map[string]any{"id": args[1], "type": "team_reference"},
		}
		return aaSendJSON("POST", "/automation_actions/runners/"+args[0]+"/teams", nil, body)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/runners/{id}/teams
// ---------------------------------------------------------------------------

var aaListRunnerTeamsCmd = &cobra.Command{
	Use:   "list-runner-teams <id>",
	Short: "List teams associated with a runner",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/runners/"+args[0]+"/teams", nil)
	},
}

// ---------------------------------------------------------------------------
// GET /automation_actions/runners/{id}/teams/{team_id}
// ---------------------------------------------------------------------------

var aaGetRunnerTeamCmd = &cobra.Command{
	Use:   "get-runner-team <id> <team_id>",
	Short: "Get the details of a runner / team relation",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaGet("/automation_actions/runners/"+args[0]+"/teams/"+args[1], nil)
	},
}

// ---------------------------------------------------------------------------
// DELETE /automation_actions/runners/{id}/teams/{team_id}
// ---------------------------------------------------------------------------

var aaDisassociateRunnerTeamCmd = &cobra.Command{
	Use:   "disassociate-runner-team <id> <team_id>",
	Short: "Disassociate a runner from a team",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return aaDelete("/automation_actions/runners/" + args[0] + "/teams/" + args[1])
	},
}

// aaAddActionBodyFlags adds the action-body flags shared by `create` and
// `update`. The two commands validate them differently.
func aaAddActionBodyFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("name", "", "Action name")
	f.String("description", "", "Action description")
	f.String("action-type", "", "Action type: script or process_automation")
	f.String("action-classification", "", "Classification: diagnostic or remediation")
	f.String("runner", "", "Runner ID")
	f.String("script", "", "Script body (action-type=script)")
	f.String("invocation-command", "", "Command used to execute the script (action-type=script)")
	f.String("process-automation-job-id", "", "Process Automation job ID (action-type=process_automation)")
	f.String("process-automation-job-arguments", "", "Arguments passed to the Process Automation job")
	f.String("process-automation-node-filter", "", "Node filter for the Process Automation job")
	f.Bool("only-invocable-on-unresolved-incidents", false, "If true, action can only run against unresolved incidents")
	f.Bool("allow-invocation-manually", true, "If true, action can be invoked manually")
	f.Bool("allow-invocation-from-event-orchestration", true, "If true, action can be invoked from Event Orchestration")
	f.Bool("map-to-all-services", false, "If true, action is associated with every service")
}

func init() {
	// list flags
	{
		f := aaListCmd.Flags()
		f.String("limit", "", "Results per page")
		f.String("cursor", "", "Pagination cursor")
		f.String("name", "", "Name substring filter (case insensitive)")
		f.String("runner-id", "", "Filter by runner ID (use 'any' for actions linked to any runner)")
		f.String("classification", "", "Filter by classification: diagnostic or remediation")
		f.String("team-id", "", "Filter by associated team ID")
		f.String("service-id", "", "Filter by associated service ID")
		f.String("action-type", "", "Filter by action type: script or process_automation")
	}

	// create / update share the action body flags
	aaAddActionBodyFlags(aaCreateCmd)
	_ = aaCreateCmd.MarkFlagRequired("name")
	_ = aaCreateCmd.MarkFlagRequired("description")
	_ = aaCreateCmd.MarkFlagRequired("action-type")

	aaAddActionBodyFlags(aaUpdateCmd)
	_ = aaUpdateCmd.MarkFlagRequired("action-type")

	// invoke
	{
		f := aaInvokeCmd.Flags()
		f.String("incident-id", "", "Incident ID to invoke against (required)")
		f.String("alert-id", "", "Alert ID (optional)")
		_ = aaInvokeCmd.MarkFlagRequired("incident-id")
	}

	// list-invocations
	{
		f := aaListInvocationsCmd.Flags()
		f.String("invocation-state", "", "Filter by state: prepared, created, sent, queued, running, aborted, completed, error, unknown")
		f.String("not-invocation-state", "", "Exclude the given state")
		f.String("incident-id", "", "Filter by incident ID")
		f.String("action-id", "", "Filter by action ID")
	}

	// list-runners
	{
		f := aaListRunnersCmd.Flags()
		f.String("limit", "", "Results per page")
		f.String("cursor", "", "Pagination cursor")
		f.String("name", "", "Name substring filter")
		f.StringSlice("include", nil, "Extra data to include: associated_actions")
	}

	// create-runner
	{
		f := aaCreateRunnerCmd.Flags()
		f.String("runner-type", "", "Runner type: sidecar or runbook (required)")
		f.String("name", "", "Runner name (required)")
		f.String("description", "", "Runner description (required)")
		f.String("runbook-base-uri", "", "Runbook base URI (required when runner-type=runbook)")
		f.String("runbook-api-key", "", "Runbook API key (required when runner-type=runbook)")
		f.StringSlice("team-ids", nil, "Associate the runner with these team IDs")
		_ = aaCreateRunnerCmd.MarkFlagRequired("runner-type")
		_ = aaCreateRunnerCmd.MarkFlagRequired("name")
		_ = aaCreateRunnerCmd.MarkFlagRequired("description")
	}

	// update-runner
	{
		f := aaUpdateRunnerCmd.Flags()
		f.String("runner-type", "", "Runner type: sidecar or runbook (required)")
		f.String("name", "", "Runner name")
		f.String("description", "", "Runner description")
		f.String("runbook-base-uri", "", "Runbook base URI (runner-type=runbook)")
		f.String("runbook-api-key", "", "Runbook API key (runner-type=runbook; omit to leave unchanged)")
		_ = aaUpdateRunnerCmd.MarkFlagRequired("runner-type")
	}

	// create flags additionally supply service/team association shortcuts
	aaCreateCmd.Flags().StringSlice("service-ids", nil, "Associate the action with these service IDs")
	aaCreateCmd.Flags().StringSlice("team-ids", nil, "Associate the action with these team IDs")

	automationActionsCmd.AddCommand(
		aaListCmd,
		aaCreateCmd,
		aaGetCmd,
		aaUpdateCmd,
		aaDeleteCmd,
		aaInvokeCmd,
		aaListServicesCmd,
		aaAssociateServiceCmd,
		aaGetServiceCmd,
		aaDisassociateServiceCmd,
		aaListTeamsCmd,
		aaAssociateTeamCmd,
		aaGetTeamCmd,
		aaDisassociateTeamCmd,
		aaListInvocationsCmd,
		aaGetInvocationCmd,
		aaListRunnersCmd,
		aaCreateRunnerCmd,
		aaGetRunnerCmd,
		aaUpdateRunnerCmd,
		aaDeleteRunnerCmd,
		aaAssociateRunnerTeamCmd,
		aaListRunnerTeamsCmd,
		aaGetRunnerTeamCmd,
		aaDisassociateRunnerTeamCmd,
	)
	rootCmd.AddCommand(automationActionsCmd)
}
