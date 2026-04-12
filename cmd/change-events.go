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

// Change Events — PagerDuty OpenAPI spec tag "Change Events".

var changeEventsCmd = &cobra.Command{
	Use:   "change-events",
	Short: "Manage PagerDuty Change Events.",
	Long: `Change Events enable you to send informational events about recent changes
such as code deploys and system config changes from any system that can make
an outbound HTTP connection. These events do not create incidents and do not
send notifications; they are shown in context with incidents on the same
PagerDuty service.

Note: new Change Events are sent via the V2 Events API (separate endpoint),
so no "create" subcommand is provided here.`,
}

func changeEventsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// GET /change_events — List Change Events
// ---------------------------------------------------------------------------

var changeEventsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Change Events",
	Long: `List all of the existing Change Events.

Scoped OAuth requires: change_events.read

Examples:
  pdcli change-events list
  pdcli change-events list --limit 10
  pdcli change-events list --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z
  pdcli change-events list --integration-ids PEYSGVF --team-ids PXYZ123`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := changeEventsListQuery(cmd)

		raw, err := client.DoRaw(context.Background(), "GET", "/change_events", q, nil)
		if err != nil {
			return err
		}
		changeEventsOutput(raw)
		return nil
	},
}

// changeEventsListQuery builds url.Values for list-style endpoints that share
// the limit/offset/total/since/until/team_ids/integration_ids flags.
func changeEventsListQuery(cmd *cobra.Command) url.Values {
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
	if v, _ := cmd.Flags().GetString("since"); v != "" {
		q.Set("since", v)
	}
	if v, _ := cmd.Flags().GetString("until"); v != "" {
		q.Set("until", v)
	}
	if v, _ := cmd.Flags().GetStringSlice("team-ids"); len(v) > 0 {
		for _, s := range v {
			q.Add("team_ids[]", s)
		}
	}
	if v, _ := cmd.Flags().GetStringSlice("integration-ids"); len(v) > 0 {
		for _, s := range v {
			q.Add("integration_ids[]", s)
		}
	}
	return q
}

// ---------------------------------------------------------------------------
// GET /change_events/{id} — Get a Change Event
// ---------------------------------------------------------------------------

var changeEventsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a Change Event",
	Long: `Get details about an existing Change Event.

Scoped OAuth requires: change_events.read

Example:
  pdcli change-events get 01BBYA6PEVW6A852BUO6QYUE7O`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/change_events/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		changeEventsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /change_events/{id} — Update a Change Event
// ---------------------------------------------------------------------------

var changeEventsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a Change Event",
	Long: `Update an existing Change Event. Only the summary and custom details can
be modified.

Scoped OAuth requires: change_events.write

Examples:
  pdcli change-events update 01BBYA6PEVW6A852BUO6QYUE7O \
    --summary "Build Success - Increase snapshot create timeout to 30 seconds"

  pdcli change-events update 01BBYA6PEVW6A852BUO6QYUE7O \
    --custom-details '{"build_state":"passed","build_number":"2"}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		summary, _ := cmd.Flags().GetString("summary")
		customDetails, _ := cmd.Flags().GetString("custom-details")

		if summary == "" && customDetails == "" {
			return fmt.Errorf("at least one of --summary or --custom-details is required")
		}

		changeEvent := map[string]any{
			"type": "change_event",
		}
		if summary != "" {
			changeEvent["summary"] = summary
		}
		if customDetails != "" {
			var parsed any
			if err := json.Unmarshal([]byte(customDetails), &parsed); err != nil {
				return fmt.Errorf("parsing --custom-details JSON: %w", err)
			}
			changeEvent["custom_details"] = parsed
		}

		payload, err := json.Marshal(map[string]any{"change_event": changeEvent})
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/change_events/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		changeEventsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /services/{id}/change_events — List Change Events for a service
// ---------------------------------------------------------------------------

var changeEventsListForServiceCmd = &cobra.Command{
	Use:   "list-for-service <service_id>",
	Short: "List Change Events for a service",
	Long: `List all of the existing Change Events for a service.

Scoped OAuth requires: services.read

Examples:
  pdcli change-events list-for-service PEYSGRV
  pdcli change-events list-for-service PEYSGRV --since 2024-01-01T00:00:00Z --limit 25`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := changeEventsListQuery(cmd)

		raw, err := client.DoRaw(context.Background(), "GET", "/services/"+args[0]+"/change_events", q, nil)
		if err != nil {
			return err
		}
		changeEventsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /incidents/{id}/related_change_events — List related Change Events for an Incident
// ---------------------------------------------------------------------------

var changeEventsListForIncidentCmd = &cobra.Command{
	Use:   "list-for-incident <incident_id>",
	Short: "List related Change Events for an Incident",
	Long: `List related Change Events for an Incident, along with the reason each
change is correlated with the incident (most_recent, related_service, or
intelligent).

Scoped OAuth requires: incidents.read

Example:
  pdcli change-events list-for-incident PT4KHLK --limit 10`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/incidents/"+args[0]+"/related_change_events", q, nil)
		if err != nil {
			return err
		}
		changeEventsOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := changeEventsListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")
	lf.String("since", "", "Start of the date range (UTC ISO 8601, e.g. 2024-01-01T00:00:00Z)")
	lf.String("until", "", "End of the date range (UTC ISO 8601, e.g. 2024-02-01T00:00:00Z)")
	lf.StringSlice("team-ids", nil, "Only return events for these team IDs")
	lf.StringSlice("integration-ids", nil, "Only return events for these integration IDs")

	// update flags
	uf := changeEventsUpdateCmd.Flags()
	uf.String("summary", "", "A brief text summary of the event (max 1024 chars)")
	uf.String("custom-details", "", "Additional details as a JSON object")

	// list-for-service flags (same shape as list)
	lsf := changeEventsListForServiceCmd.Flags()
	lsf.String("limit", "", "The number of results per page")
	lsf.String("offset", "", "Offset to start pagination search results")
	lsf.Bool("total", false, "Populate the total field in pagination responses")
	lsf.String("since", "", "Start of the date range (UTC ISO 8601)")
	lsf.String("until", "", "End of the date range (UTC ISO 8601)")
	lsf.StringSlice("team-ids", nil, "Only return events for these team IDs")
	lsf.StringSlice("integration-ids", nil, "Only return events for these integration IDs")

	// list-for-incident flags
	lif := changeEventsListForIncidentCmd.Flags()
	lif.String("limit", "", "The number of results per page")

	changeEventsCmd.AddCommand(changeEventsListCmd)
	changeEventsCmd.AddCommand(changeEventsGetCmd)
	changeEventsCmd.AddCommand(changeEventsUpdateCmd)
	changeEventsCmd.AddCommand(changeEventsListForServiceCmd)
	changeEventsCmd.AddCommand(changeEventsListForIncidentCmd)
	rootCmd.AddCommand(changeEventsCmd)
}
