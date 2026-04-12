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

// Event Orchestrations — PagerDuty OpenAPI spec tag "Event Orchestrations".

var eventOrchestrationsCmd = &cobra.Command{
	Use:   "event-orchestrations",
	Short: "Manage PagerDuty Event Orchestrations.",
	Long: `Event Orchestrations allow you to create a set of Event Rules so that when
inbound events are received by PagerDuty they are routed to the appropriate
Global and Service Orchestrations. Events that don't match any rules are sent
to a "catch all" Service or the Unrouted Orchestration.`,
}

func eoOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// eoReadBody reads JSON from --body flag or stdin.
func eoReadBody(cmd *cobra.Command) (io.Reader, error) {
	if b, _ := cmd.Flags().GetString("body"); b != "" {
		return strings.NewReader(b), nil
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("request body required: pass --body '{...}' or pipe JSON to stdin")
	}
	return os.Stdin, nil
}

// eoBuildOrchBody constructs the {"orchestration": {...}} request body for
// create/update.
func eoBuildOrchBody(cmd *cobra.Command) ([]byte, error) {
	orch := map[string]any{}
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		orch["name"] = v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		orch["description"] = v
	}
	if cmd.Flags().Changed("team-id") {
		v, _ := cmd.Flags().GetString("team-id")
		orch["team"] = map[string]string{"id": v}
	}
	return json.Marshal(map[string]any{"orchestration": orch})
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations — List Event Orchestrations
// ---------------------------------------------------------------------------

var eoListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Event Orchestrations",
	Long: `List all Event Orchestrations in the account.

Scoped OAuth requires: event_orchestrations.read

Examples:
  pdcli event-orchestrations list
  pdcli event-orchestrations list --sort-by name --limit 10`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("offset"); v != "" {
			q.Set("offset", v)
		}
		if v, _ := cmd.Flags().GetString("sort-by"); v != "" {
			q.Set("sort_by", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations", q, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /event_orchestrations — Create an Orchestration
// ---------------------------------------------------------------------------

var eoCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an Orchestration",
	Long: `Create a new Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Examples:
  pdcli event-orchestrations create --name "My Orchestration"
  pdcli event-orchestrations create --name "Team Orch" --description "For team alerts" --team-id PTEAMID`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := eoBuildOrchBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/event_orchestrations", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id} — Get an Orchestration
// ---------------------------------------------------------------------------

var eoGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an Orchestration",
	Long: `Get an existing Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id} — Update an Orchestration
// ---------------------------------------------------------------------------

var eoUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an Orchestration",
	Long: `Update an existing Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Examples:
  pdcli event-orchestrations update P123ABC --name "Renamed Orch"
  pdcli event-orchestrations update P123ABC --description "Updated description" --team-id PTEAMID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := eoBuildOrchBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /event_orchestrations/{id} — Delete an Orchestration
// ---------------------------------------------------------------------------

var eoDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an Orchestration",
	Long: `Delete an existing Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations delete P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/global — Get Global Orchestration
// ---------------------------------------------------------------------------

var eoGetGlobalCmd = &cobra.Command{
	Use:   "get-global <id>",
	Short: "Get the Global Orchestration for an Event Orchestration",
	Long: `Get the Global Orchestration rule set for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-global P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/global", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id}/global — Update Global Orchestration
// ---------------------------------------------------------------------------

var eoUpdateGlobalCmd = &cobra.Command{
	Use:   "update-global <id>",
	Short: "Update the Global Orchestration for an Event Orchestration",
	Long: `Update the Global Orchestration rule set for an Event Orchestration.

The body should be the full orchestration_path object with sets of rules.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-global P123ABC --body '{"orchestration_path": {...}}'
  cat global.json | pdcli event-orchestrations update-global P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/global", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/router — Get Router
// ---------------------------------------------------------------------------

var eoGetRouterCmd = &cobra.Command{
	Use:   "get-router <id>",
	Short: "Get the Router for an Event Orchestration",
	Long: `Get the Router rule set for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-router P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/router", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id}/router — Update Router
// ---------------------------------------------------------------------------

var eoUpdateRouterCmd = &cobra.Command{
	Use:   "update-router <id>",
	Short: "Update the Router for an Event Orchestration",
	Long: `Update the Router rule set for an Event Orchestration.

The body should be the full orchestration_path object with sets of rules.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-router P123ABC --body '{"orchestration_path": {...}}'
  cat router.json | pdcli event-orchestrations update-router P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/router", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/unrouted — Get Unrouted Orchestration
// ---------------------------------------------------------------------------

var eoGetUnroutedCmd = &cobra.Command{
	Use:   "get-unrouted <id>",
	Short: "Get the Unrouted Orchestration for an Event Orchestration",
	Long: `Get the Unrouted Orchestration rule set for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-unrouted P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/unrouted", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id}/unrouted — Update Unrouted Orchestration
// ---------------------------------------------------------------------------

var eoUpdateUnroutedCmd = &cobra.Command{
	Use:   "update-unrouted <id>",
	Short: "Update the Unrouted Orchestration for an Event Orchestration",
	Long: `Update the Unrouted Orchestration rule set for an Event Orchestration.

The body should be the full orchestration_path object with sets of rules.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-unrouted P123ABC --body '{"orchestration_path": {...}}'
  cat unrouted.json | pdcli event-orchestrations update-unrouted P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/unrouted", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/services/{service_id} — Get Service Orchestration
// ---------------------------------------------------------------------------

var eoGetServiceCmd = &cobra.Command{
	Use:   "get-service <service-id>",
	Short: "Get the Service Orchestration for a Service",
	Long: `Get the Service Orchestration for a given Service.

Scoped OAuth requires: services.read

Examples:
  pdcli event-orchestrations get-service PSVCID
  pdcli event-orchestrations get-service PSVCID --include status`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/services/"+args[0], q, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/services/{service_id} — Update Service Orchestration
// ---------------------------------------------------------------------------

var eoUpdateServiceCmd = &cobra.Command{
	Use:   "update-service <service-id>",
	Short: "Update the Service Orchestration for a Service",
	Long: `Update the Service Orchestration for a given Service.

The body should be the full orchestration_path object with sets of rules.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations update-service PSVCID --body '{"orchestration_path": {...}}'
  cat service-orch.json | pdcli event-orchestrations update-service PSVCID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/services/"+args[0], nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/services/{service_id}/active — Get Service active status
// ---------------------------------------------------------------------------

var eoGetServiceActiveCmd = &cobra.Command{
	Use:   "get-service-active <service-id>",
	Short: "Get the Service Orchestration active status",
	Long: `Get whether the Service Orchestration is active for a given Service.

Scoped OAuth requires: services.read

Example:
  pdcli event-orchestrations get-service-active PSVCID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/services/"+args[0]+"/active", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/services/{service_id}/active — Update Service active status
// ---------------------------------------------------------------------------

var eoUpdateServiceActiveCmd = &cobra.Command{
	Use:   "update-service-active <service-id>",
	Short: "Update the Service Orchestration active status",
	Long: `Set whether the Service Orchestration is active or inactive for a given Service.

Scoped OAuth requires: services.write

Examples:
  pdcli event-orchestrations update-service-active PSVCID --active
  pdcli event-orchestrations update-service-active PSVCID --active=false`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		active, _ := cmd.Flags().GetBool("active")
		payload, _ := json.Marshal(map[string]any{"active": active})
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/services/"+args[0]+"/active", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/integrations — List Integrations
// ---------------------------------------------------------------------------

var eoListIntegrationsCmd = &cobra.Command{
	Use:   "list-integrations <id>",
	Short: "List Integrations for an Event Orchestration",
	Long: `List all Integrations for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations list-integrations P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/integrations", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /event_orchestrations/{id}/integrations — Create Integration
// ---------------------------------------------------------------------------

var eoCreateIntegrationCmd = &cobra.Command{
	Use:   "create-integration <id>",
	Short: "Create an Integration for an Event Orchestration",
	Long: `Create a new Integration for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations create-integration P123ABC --label "My Integration"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		label, _ := cmd.Flags().GetString("label")
		payload, _ := json.Marshal(map[string]any{
			"integration": map[string]any{"label": label},
		})
		raw, err := client.DoRaw(context.Background(), "POST", "/event_orchestrations/"+args[0]+"/integrations", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/integrations/{integration_id} — Get Integration
// ---------------------------------------------------------------------------

var eoGetIntegrationCmd = &cobra.Command{
	Use:   "get-integration <id> <integration-id>",
	Short: "Get an Integration for an Event Orchestration",
	Long: `Get an existing Integration for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-integration P123ABC PINTID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/integrations/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id}/integrations/{integration_id} — Update Integration
// ---------------------------------------------------------------------------

var eoUpdateIntegrationCmd = &cobra.Command{
	Use:   "update-integration <id> <integration-id>",
	Short: "Update an Integration for an Event Orchestration",
	Long: `Update an existing Integration for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-integration P123ABC PINTID --label "Renamed"`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		label, _ := cmd.Flags().GetString("label")
		payload, _ := json.Marshal(map[string]any{
			"integration": map[string]any{"label": label},
		})
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/integrations/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /event_orchestrations/{id}/integrations/{integration_id} — Delete Integration
// ---------------------------------------------------------------------------

var eoDeleteIntegrationCmd = &cobra.Command{
	Use:   "delete-integration <id> <integration-id>",
	Short: "Delete an Integration for an Event Orchestration",
	Long: `Delete an existing Integration for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations delete-integration P123ABC PINTID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/"+args[0]+"/integrations/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /event_orchestrations/{id}/integrations/migration — Migrate Integration
// ---------------------------------------------------------------------------

var eoMigrateIntegrationCmd = &cobra.Command{
	Use:   "migrate-integration <dest-id>",
	Short: "Migrate an Integration from one Event Orchestration to another",
	Long: `Migrate an Integration from a source Event Orchestration to a destination
Event Orchestration. The positional argument is the destination orchestration ID.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations migrate-integration PDESTID --source-id PSRCID --integration-id PINTID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		sourceID, _ := cmd.Flags().GetString("source-id")
		integrationID, _ := cmd.Flags().GetString("integration-id")
		payload, _ := json.Marshal(map[string]any{
			"source_id":      sourceID,
			"source_type":    "orchestration",
			"integration_id": integrationID,
		})
		raw, err := client.DoRaw(context.Background(), "POST", "/event_orchestrations/"+args[0]+"/integrations/migration", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /event_orchestrations/{id}/enablements — List Enablements
// ---------------------------------------------------------------------------

var eoListEnablementsCmd = &cobra.Command{
	Use:   "list-enablements <id>",
	Short: "List Enablements for an Event Orchestration",
	Long: `List feature enablements for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations list-enablements P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/enablements", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /event_orchestrations/{id}/enablements/{feature_name} — Update Enablement
// ---------------------------------------------------------------------------

var eoUpdateEnablementCmd = &cobra.Command{
	Use:   "update-enablement <id> <feature-name>",
	Short: "Update an Enablement for an Event Orchestration",
	Long: `Enable or disable a feature for an Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Examples:
  pdcli event-orchestrations update-enablement P123ABC aiops --enabled
  pdcli event-orchestrations update-enablement P123ABC aiops --enabled=false`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		enabled, _ := cmd.Flags().GetBool("enabled")
		payload, _ := json.Marshal(map[string]any{
			"enablement": map[string]any{"enabled": enabled},
		})
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/enablements/"+args[1], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// Global Cache Variables: /event_orchestrations/{id}/cache_variables
// ---------------------------------------------------------------------------

var eoListCacheVariablesCmd = &cobra.Command{
	Use:   "list-cache-variables <id>",
	Short: "List Cache Variables for a Global Event Orchestration",
	Long: `List all Cache Variables for a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations list-cache-variables P123ABC`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/cache_variables", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoCreateCacheVariableCmd = &cobra.Command{
	Use:   "create-cache-variable <id>",
	Short: "Create a Cache Variable for a Global Event Orchestration",
	Long: `Create a Cache Variable for a Global Event Orchestration.

The body should be a JSON object with a "cache_variable" key containing
the variable configuration (name, conditions, configuration).

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations create-cache-variable P123ABC --body '{"cache_variable":{"name":"my_var","configuration":{"type":"recent_value","source":"event.summary","regex":".*"}}}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/event_orchestrations/"+args[0]+"/cache_variables", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoGetCacheVariableCmd = &cobra.Command{
	Use:   "get-cache-variable <id> <cache-variable-id>",
	Short: "Get a Cache Variable for a Global Event Orchestration",
	Long: `Get a Cache Variable for a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-cache-variable P123ABC PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoUpdateCacheVariableCmd = &cobra.Command{
	Use:   "update-cache-variable <id> <cache-variable-id>",
	Short: "Update a Cache Variable for a Global Event Orchestration",
	Long: `Update a Cache Variable for a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-cache-variable P123ABC PCVID --body '{"cache_variable":{...}}'`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1], nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoDeleteCacheVariableCmd = &cobra.Command{
	Use:   "delete-cache-variable <id> <cache-variable-id>",
	Short: "Delete a Cache Variable for a Global Event Orchestration",
	Long: `Delete a Cache Variable for a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations delete-cache-variable P123ABC PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoGetCacheVariableDataCmd = &cobra.Command{
	Use:   "get-cache-variable-data <id> <cache-variable-id>",
	Short: "Get data for an external data Cache Variable (global)",
	Long: `Get data for an External Data Cache Variable on a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.read

Example:
  pdcli event-orchestrations get-cache-variable-data P123ABC PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoUpdateCacheVariableDataCmd = &cobra.Command{
	Use:   "update-cache-variable-data <id> <cache-variable-id>",
	Short: "Update data for an external data Cache Variable (global)",
	Long: `Update data for an External Data Cache Variable on a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations update-cache-variable-data P123ABC PCVID --body '{"data_type":"boolean","value":"true"}'`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoDeleteCacheVariableDataCmd = &cobra.Command{
	Use:   "delete-cache-variable-data <id> <cache-variable-id>",
	Short: "Delete data for an external data Cache Variable (global)",
	Long: `Delete data for an External Data Cache Variable on a Global Event Orchestration.

Scoped OAuth requires: event_orchestrations.write

Example:
  pdcli event-orchestrations delete-cache-variable-data P123ABC PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// Service Cache Variables: /event_orchestrations/services/{service_id}/cache_variables
// ---------------------------------------------------------------------------

var eoListServiceCacheVariablesCmd = &cobra.Command{
	Use:   "list-service-cache-variables <service-id>",
	Short: "List Cache Variables for a Service Event Orchestration",
	Long: `List all Cache Variables for a Service Event Orchestration.

Scoped OAuth requires: services.read

Example:
  pdcli event-orchestrations list-service-cache-variables PSVCID`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/services/"+args[0]+"/cache_variables", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoCreateServiceCacheVariableCmd = &cobra.Command{
	Use:   "create-service-cache-variable <service-id>",
	Short: "Create a Cache Variable for a Service Event Orchestration",
	Long: `Create a Cache Variable for a Service Event Orchestration.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations create-service-cache-variable PSVCID --body '{"cache_variable":{"name":"my_var","configuration":{"type":"recent_value","source":"event.summary","regex":".*"}}}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/event_orchestrations/services/"+args[0]+"/cache_variables", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoGetServiceCacheVariableCmd = &cobra.Command{
	Use:   "get-service-cache-variable <service-id> <cache-variable-id>",
	Short: "Get a Cache Variable for a Service Event Orchestration",
	Long: `Get a Cache Variable for a Service Event Orchestration.

Scoped OAuth requires: services.read

Example:
  pdcli event-orchestrations get-service-cache-variable PSVCID PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoUpdateServiceCacheVariableCmd = &cobra.Command{
	Use:   "update-service-cache-variable <service-id> <cache-variable-id>",
	Short: "Update a Cache Variable for a Service Event Orchestration",
	Long: `Update a Cache Variable for a Service Event Orchestration.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations update-service-cache-variable PSVCID PCVID --body '{"cache_variable":{...}}'`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1], nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoDeleteServiceCacheVariableCmd = &cobra.Command{
	Use:   "delete-service-cache-variable <service-id> <cache-variable-id>",
	Short: "Delete a Cache Variable for a Service Event Orchestration",
	Long: `Delete a Cache Variable for a Service Event Orchestration.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations delete-service-cache-variable PSVCID PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1], nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoGetServiceCacheVariableDataCmd = &cobra.Command{
	Use:   "get-service-cache-variable-data <service-id> <cache-variable-id>",
	Short: "Get data for an external data Cache Variable (service)",
	Long: `Get data for an External Data Cache Variable on a Service Event Orchestration.

Scoped OAuth requires: services.read

Example:
  pdcli event-orchestrations get-service-cache-variable-data PSVCID PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoUpdateServiceCacheVariableDataCmd = &cobra.Command{
	Use:   "update-service-cache-variable-data <service-id> <cache-variable-id>",
	Short: "Update data for an external data Cache Variable (service)",
	Long: `Update data for an External Data Cache Variable on a Service Event Orchestration.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations update-service-cache-variable-data PSVCID PCVID --body '{"data_type":"boolean","value":"true"}'`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		body, err := eoReadBody(cmd)
		if err != nil {
			return err
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, body)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

var eoDeleteServiceCacheVariableDataCmd = &cobra.Command{
	Use:   "delete-service-cache-variable-data <service-id> <cache-variable-id>",
	Short: "Delete data for an external data Cache Variable (service)",
	Long: `Delete data for an External Data Cache Variable on a Service Event Orchestration.

Scoped OAuth requires: services.write

Example:
  pdcli event-orchestrations delete-service-cache-variable-data PSVCID PCVID`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/event_orchestrations/services/"+args[0]+"/cache_variables/"+args[1]+"/data", nil, nil)
		if err != nil {
			return err
		}
		eoOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// init — register all subcommands
// ---------------------------------------------------------------------------

func init() {
	// list flags
	lf := eoListCmd.Flags()
	lf.String("limit", "", "Maximum number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.String("sort-by", "", "Field and direction to sort by (e.g. name)")

	// create flags
	cf := eoCreateCmd.Flags()
	cf.String("name", "", "Name of the Orchestration (required)")
	cf.String("description", "", "A description of this Orchestration's purpose")
	cf.String("team-id", "", "Team ID that owns the Orchestration")
	_ = eoCreateCmd.MarkFlagRequired("name")

	// update flags
	uf := eoUpdateCmd.Flags()
	uf.String("name", "", "Name of the Orchestration")
	uf.String("description", "", "A description of this Orchestration's purpose")
	uf.String("team-id", "", "Team ID that owns the Orchestration")

	// update-global, update-router, update-unrouted, update-service — --body flag
	for _, c := range []*cobra.Command{eoUpdateGlobalCmd, eoUpdateRouterCmd, eoUpdateUnroutedCmd, eoUpdateServiceCmd} {
		c.Flags().String("body", "", "JSON request body (or pipe via stdin)")
	}

	// get-service — include flag
	eoGetServiceCmd.Flags().StringSlice("include", nil, "Additional data to include (e.g. status)")

	// update-service-active — active flag
	eoUpdateServiceActiveCmd.Flags().Bool("active", false, "Set the Service Orchestration active (true) or inactive (false)")
	_ = eoUpdateServiceActiveCmd.MarkFlagRequired("active")

	// create-integration, update-integration — label flag
	eoCreateIntegrationCmd.Flags().String("label", "", "Name of the Integration (required)")
	_ = eoCreateIntegrationCmd.MarkFlagRequired("label")
	eoUpdateIntegrationCmd.Flags().String("label", "", "Name of the Integration (required)")
	_ = eoUpdateIntegrationCmd.MarkFlagRequired("label")

	// migrate-integration flags
	mf := eoMigrateIntegrationCmd.Flags()
	mf.String("source-id", "", "ID of the source Event Orchestration (required)")
	mf.String("integration-id", "", "ID of the Integration to migrate (required)")
	_ = eoMigrateIntegrationCmd.MarkFlagRequired("source-id")
	_ = eoMigrateIntegrationCmd.MarkFlagRequired("integration-id")

	// update-enablement — enabled flag
	eoUpdateEnablementCmd.Flags().Bool("enabled", false, "Enable (true) or disable (false) the feature")
	_ = eoUpdateEnablementCmd.MarkFlagRequired("enabled")

	// cache variable commands (global + service) — --body flag for create/update/update-data
	for _, c := range []*cobra.Command{
		eoCreateCacheVariableCmd, eoUpdateCacheVariableCmd,
		eoUpdateCacheVariableDataCmd,
		eoCreateServiceCacheVariableCmd, eoUpdateServiceCacheVariableCmd,
		eoUpdateServiceCacheVariableDataCmd,
	} {
		c.Flags().String("body", "", "JSON request body (or pipe via stdin)")
	}

	// Register all subcommands
	eventOrchestrationsCmd.AddCommand(eoListCmd)
	eventOrchestrationsCmd.AddCommand(eoCreateCmd)
	eventOrchestrationsCmd.AddCommand(eoGetCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteCmd)
	eventOrchestrationsCmd.AddCommand(eoGetGlobalCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateGlobalCmd)
	eventOrchestrationsCmd.AddCommand(eoGetRouterCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateRouterCmd)
	eventOrchestrationsCmd.AddCommand(eoGetUnroutedCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateUnroutedCmd)
	eventOrchestrationsCmd.AddCommand(eoGetServiceCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateServiceCmd)
	eventOrchestrationsCmd.AddCommand(eoGetServiceActiveCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateServiceActiveCmd)
	eventOrchestrationsCmd.AddCommand(eoListIntegrationsCmd)
	eventOrchestrationsCmd.AddCommand(eoCreateIntegrationCmd)
	eventOrchestrationsCmd.AddCommand(eoGetIntegrationCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateIntegrationCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteIntegrationCmd)
	eventOrchestrationsCmd.AddCommand(eoMigrateIntegrationCmd)
	eventOrchestrationsCmd.AddCommand(eoListEnablementsCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateEnablementCmd)
	eventOrchestrationsCmd.AddCommand(eoListCacheVariablesCmd)
	eventOrchestrationsCmd.AddCommand(eoCreateCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoGetCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoGetCacheVariableDataCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateCacheVariableDataCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteCacheVariableDataCmd)
	eventOrchestrationsCmd.AddCommand(eoListServiceCacheVariablesCmd)
	eventOrchestrationsCmd.AddCommand(eoCreateServiceCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoGetServiceCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateServiceCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteServiceCacheVariableCmd)
	eventOrchestrationsCmd.AddCommand(eoGetServiceCacheVariableDataCmd)
	eventOrchestrationsCmd.AddCommand(eoUpdateServiceCacheVariableDataCmd)
	eventOrchestrationsCmd.AddCommand(eoDeleteServiceCacheVariableDataCmd)
	rootCmd.AddCommand(eventOrchestrationsCmd)
}
