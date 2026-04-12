package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

// Analytics — PagerDuty OpenAPI spec tag "Analytics".

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Query PagerDuty Analytics — aggregated metrics and raw data.",
	Long: `Analytics endpoints return aggregated metrics (incidents, responders, users,
PD Advance usage) and raw per-incident / per-user data. All endpoints require
the analytics.read OAuth scope.

Most subcommands accept filter flags that map to the "filters" object in the
request body. Date filters expect ISO8601 strings, e.g. 2024-01-01T00:00:00Z.`,
}

func analyticsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// ---------------------------------------------------------------------------
// shared flag → JSON helpers
// ---------------------------------------------------------------------------

func analyticsSetString(cmd *cobra.Command, flag, key string, m map[string]any) {
	if cmd.Flags().Changed(flag) {
		v, _ := cmd.Flags().GetString(flag)
		m[key] = v
	}
}
func analyticsSetInt(cmd *cobra.Command, flag, key string, m map[string]any) {
	if cmd.Flags().Changed(flag) {
		v, _ := cmd.Flags().GetInt(flag)
		m[key] = v
	}
}
func analyticsSetBool(cmd *cobra.Command, flag, key string, m map[string]any) {
	if cmd.Flags().Changed(flag) {
		v, _ := cmd.Flags().GetBool(flag)
		m[key] = v
	}
}
func analyticsSetStringSlice(cmd *cobra.Command, flag, key string, m map[string]any) {
	if cmd.Flags().Changed(flag) {
		v, _ := cmd.Flags().GetStringSlice(flag)
		m[key] = v
	}
}

// analyticsSendBody issues a POST (or configurable method) to the given path
// with a JSON-encoded body and writes the response to stdout.
func analyticsSendBody(method, path string, body map[string]any) error {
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
		raw, err = client.DoRaw(context.Background(), method, path, nil, reader)
	} else {
		raw, err = client.DoRaw(context.Background(), method, path, nil, nil)
	}
	if err != nil {
		return err
	}
	analyticsOutput(raw)
	return nil
}

// ---------------------------------------------------------------------------
// Group A: incident metrics filters
//
// Shared by /analytics/metrics/incidents/{all, services, services/all, teams,
// teams/all, escalation_policies, escalation_policies/all}.
// ---------------------------------------------------------------------------

func analyticsAddIncidentMetricsFilterFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("created-at-start", "", "ISO8601 start of the created_at filter window")
	f.String("created-at-end", "", "ISO8601 end of the created_at filter window")
	f.String("urgency", "", "Only incidents with this urgency: high or low")
	f.Bool("major", false, "If true, only major incidents")
	f.Int("min-ackowledgements", 0, "Minimum acknowledgements per incident (API field is misspelled)")
	f.Int("min-timeout-escalations", 0, "Minimum timeout-based escalations per incident")
	f.Int("min-manual-escalations", 0, "Minimum manual escalations per incident")
	f.StringSlice("team-ids", nil, "Filter to incidents related to these team IDs")
	f.StringSlice("service-ids", nil, "Filter to incidents related to these service IDs")
	f.StringSlice("escalation-policy-ids", nil, "Filter to incidents related to these escalation policy IDs")
	f.StringSlice("priority-ids", nil, "Filter to incidents with these priority IDs")
	f.StringSlice("priority-names", nil, "Filter to incidents with these priority names")
	f.Bool("pd-advance-used", false, "If true, only incidents where PD Advance was used")
	f.String("time-zone", "", "Time zone for results and bucketing, e.g. Etc/UTC")
	f.String("order", "", "Sort order: asc or desc")
	f.String("order-by", "", "Column to order results by")
	f.String("aggregate-unit", "", "Time unit to aggregate by: day, week, or month")
}

func analyticsBuildIncidentMetricsBody(cmd *cobra.Command) map[string]any {
	filters := map[string]any{}
	analyticsSetString(cmd, "created-at-start", "created_at_start", filters)
	analyticsSetString(cmd, "created-at-end", "created_at_end", filters)
	analyticsSetString(cmd, "urgency", "urgency", filters)
	analyticsSetBool(cmd, "major", "major", filters)
	analyticsSetInt(cmd, "min-ackowledgements", "min_ackowledgements", filters)
	analyticsSetInt(cmd, "min-timeout-escalations", "min_timeout_escalations", filters)
	analyticsSetInt(cmd, "min-manual-escalations", "min_manual_escalations", filters)
	analyticsSetStringSlice(cmd, "team-ids", "team_ids", filters)
	analyticsSetStringSlice(cmd, "service-ids", "service_ids", filters)
	analyticsSetStringSlice(cmd, "escalation-policy-ids", "escalation_policy_ids", filters)
	analyticsSetStringSlice(cmd, "priority-ids", "priority_ids", filters)
	analyticsSetStringSlice(cmd, "priority-names", "priority_names", filters)
	analyticsSetBool(cmd, "pd-advance-used", "pd_advance_used", filters)

	body := map[string]any{}
	if len(filters) > 0 {
		body["filters"] = filters
	}
	analyticsSetString(cmd, "time-zone", "time_zone", body)
	analyticsSetString(cmd, "order", "order", body)
	analyticsSetString(cmd, "order-by", "order_by", body)
	analyticsSetString(cmd, "aggregate-unit", "aggregate_unit", body)
	return body
}

// analyticsIncidentMetricsRunE returns a RunE that POSTs the shared incident
// metrics body to the given path.
func analyticsIncidentMetricsRunE(path string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		return analyticsSendBody("POST", path, analyticsBuildIncidentMetricsBody(cmd))
	}
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/all
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsAllCmd = &cobra.Command{
	Use:   "metrics-incidents-all",
	Short: "Get aggregated incident data",
	Long: `Return aggregated metrics for incidents matching the given filters,
optionally bucketed over time (day / week / month).

Scoped OAuth requires: analytics.read

Examples:
  pdcli analytics metrics-incidents-all \
    --created-at-start 2024-01-01T00:00:00Z \
    --created-at-end   2024-02-01T00:00:00Z \
    --aggregate-unit   week \
    --urgency high

  pdcli analytics metrics-incidents-all --service-ids P0KJZ0A,PA15YRT`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/all"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/services
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsServicesCmd = &cobra.Command{
	Use:   "metrics-incidents-services",
	Short: "Get aggregated incident data grouped by service",
	Long: `Return aggregated incident metrics grouped by service. Use
metrics-incidents-services-all for the full set of services in a single call.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-services \
    --created-at-start 2024-01-01T00:00:00Z \
    --service-ids P0KJZ0A,PA15YRT`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/services"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/services/all
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsServicesAllCmd = &cobra.Command{
	Use:   "metrics-incidents-services-all",
	Short: "Get aggregated incident metrics for all services",
	Long: `Return aggregated incident metrics for every service in one call.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-services-all \
    --created-at-start 2024-01-01T00:00:00Z`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/services/all"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/teams
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsTeamsCmd = &cobra.Command{
	Use:   "metrics-incidents-teams",
	Short: "Get aggregated incident data grouped by team",
	Long: `Return aggregated incident metrics grouped by team.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-teams \
    --team-ids PTEAM01,PTEAM02 \
    --created-at-start 2024-01-01T00:00:00Z`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/teams"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/teams/all
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsTeamsAllCmd = &cobra.Command{
	Use:   "metrics-incidents-teams-all",
	Short: "Get aggregated incident metrics for all teams",
	Long: `Return aggregated incident metrics for every team in one call.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-teams-all --created-at-start 2024-01-01T00:00:00Z`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/teams/all"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/escalation_policies
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsEscalationPoliciesCmd = &cobra.Command{
	Use:   "metrics-incidents-escalation-policies",
	Short: "Get aggregated incident data grouped by escalation policy",
	Long: `Return aggregated incident metrics grouped by escalation policy.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-escalation-policies \
    --escalation-policy-ids PEP001 \
    --created-at-start 2024-01-01T00:00:00Z`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/escalation_policies"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/incidents/escalation_policies/all
// ---------------------------------------------------------------------------

var analyticsMetricsIncidentsEscalationPoliciesAllCmd = &cobra.Command{
	Use:   "metrics-incidents-escalation-policies-all",
	Short: "Get aggregated incident metrics for all escalation policies",
	Long: `Return aggregated incident metrics for every escalation policy in one call.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-incidents-escalation-policies-all \
    --created-at-start 2024-01-01T00:00:00Z`,
	RunE: analyticsIncidentMetricsRunE("/analytics/metrics/incidents/escalation_policies/all"),
}

// ---------------------------------------------------------------------------
// POST /analytics/metrics/pd_advance_usage/features
// ---------------------------------------------------------------------------

var analyticsMetricsPdAdvanceUsageCmd = &cobra.Command{
	Use:   "metrics-pd-advance-usage",
	Short: "Get aggregated PD Advance usage data",
	Long: `Return aggregated PD Advance feature usage metrics. Supports two independent
date windows: PD Advance usage (--created-at-*) and incident creation
(--incident-created-at-*).

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-pd-advance-usage \
    --created-at-start 2024-01-01T00:00:00Z \
    --created-at-end   2024-02-01T00:00:00Z`,
	RunE: func(cmd *cobra.Command, args []string) error {
		filters := map[string]any{}
		analyticsSetString(cmd, "created-at-start", "created_at_start", filters)
		analyticsSetString(cmd, "created-at-end", "created_at_end", filters)
		analyticsSetString(cmd, "incident-created-at-start", "incident_created_at_start", filters)
		analyticsSetString(cmd, "incident-created-at-end", "incident_created_at_end", filters)
		analyticsSetString(cmd, "urgency", "urgency", filters)
		analyticsSetBool(cmd, "major", "major", filters)
		analyticsSetInt(cmd, "min-ackowledgements", "min_ackowledgements", filters)
		analyticsSetInt(cmd, "min-timeout-escalations", "min_timeout_escalations", filters)
		analyticsSetInt(cmd, "min-manual-escalations", "min_manual_escalations", filters)
		analyticsSetStringSlice(cmd, "team-ids", "team_ids", filters)
		analyticsSetStringSlice(cmd, "service-ids", "service_ids", filters)
		analyticsSetStringSlice(cmd, "escalation-policy-ids", "escalation_policy_ids", filters)
		analyticsSetStringSlice(cmd, "priority-ids", "priority_ids", filters)
		analyticsSetStringSlice(cmd, "priority-names", "priority_names", filters)

		body := map[string]any{}
		if len(filters) > 0 {
			body["filters"] = filters
		}
		analyticsSetString(cmd, "time-zone", "time_zone", body)
		return analyticsSendBody("POST", "/analytics/metrics/pd_advance_usage/features", body)
	},
}

// ---------------------------------------------------------------------------
// Group C: responder metrics
// Shared by /analytics/metrics/responders/{all,teams}
// ---------------------------------------------------------------------------

func analyticsAddResponderMetricsFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("date-range-start", "", "ISO8601 start of the incident created_at window")
	f.String("date-range-end", "", "ISO8601 end of the incident created_at window")
	f.String("urgency", "", "Filter by urgency: high or low")
	f.StringSlice("team-ids", nil, "Filter to these team IDs")
	f.StringSlice("responder-ids", nil, "Filter to these responder IDs")
	f.StringSlice("priority-ids", nil, "Filter to these priority IDs")
	f.StringSlice("priority-names", nil, "Filter to these priority names")
	f.String("time-zone", "", "Time zone for results")
	f.String("order", "", "Sort order: asc or desc")
	f.String("order-by", "", "Column to order results by")
}

func analyticsBuildResponderMetricsBody(cmd *cobra.Command) map[string]any {
	filters := map[string]any{}
	analyticsSetString(cmd, "date-range-start", "date_range_start", filters)
	analyticsSetString(cmd, "date-range-end", "date_range_end", filters)
	analyticsSetString(cmd, "urgency", "urgency", filters)
	analyticsSetStringSlice(cmd, "team-ids", "team_ids", filters)
	analyticsSetStringSlice(cmd, "responder-ids", "responder_ids", filters)
	analyticsSetStringSlice(cmd, "priority-ids", "priority_ids", filters)
	analyticsSetStringSlice(cmd, "priority-names", "priority_names", filters)

	body := map[string]any{}
	if len(filters) > 0 {
		body["filters"] = filters
	}
	analyticsSetString(cmd, "time-zone", "time_zone", body)
	analyticsSetString(cmd, "order", "order", body)
	analyticsSetString(cmd, "order-by", "order_by", body)
	return body
}

func analyticsResponderMetricsRunE(path string) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		return analyticsSendBody("POST", path, analyticsBuildResponderMetricsBody(cmd))
	}
}

var analyticsMetricsRespondersAllCmd = &cobra.Command{
	Use:   "metrics-responders-all",
	Short: "Get aggregated metrics for all responders",
	Long: `Return aggregated metrics for every responder.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-responders-all \
    --date-range-start 2024-01-01T00:00:00Z \
    --date-range-end   2024-02-01T00:00:00Z`,
	RunE: analyticsResponderMetricsRunE("/analytics/metrics/responders/all"),
}

var analyticsMetricsRespondersTeamsCmd = &cobra.Command{
	Use:   "metrics-responders-teams",
	Short: "Get responder data aggregated by team",
	Long: `Return responder metrics grouped by team.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-responders-teams \
    --team-ids PTEAM01,PTEAM02 \
    --date-range-start 2024-01-01T00:00:00Z`,
	RunE: analyticsResponderMetricsRunE("/analytics/metrics/responders/teams"),
}

// ---------------------------------------------------------------------------
// Group D: user filters (shared by metrics-users-all and raw-users)
// ---------------------------------------------------------------------------

func analyticsAddUserFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("created-at-start", "", "ISO8601 start of the date range")
	f.String("created-at-end", "", "ISO8601 end of the date range")
	f.StringSlice("team-ids", nil, "Filter to users belonging to these teams")
	f.StringSlice("user-ids", nil, "Filter to these user IDs")
	f.StringSlice("role-ids", nil, "Filter to users with these role IDs")
	f.String("time-zone", "", "Time zone for results and grouping")
	f.String("order", "", "Sort order: asc or desc")
	f.String("order-by", "", "Column to order results by")
	f.String("aggregate-unit", "", "Time unit to aggregate by: day, week, or month")
	f.Int("limit", 0, "Maximum number of results per page")
	f.String("starting-after", "", "Pagination cursor: results after this cursor")
	f.String("ending-before", "", "Pagination cursor: results before this cursor")
}

func analyticsBuildUserBody(cmd *cobra.Command) map[string]any {
	filters := map[string]any{}
	analyticsSetString(cmd, "created-at-start", "created_at_start", filters)
	analyticsSetString(cmd, "created-at-end", "created_at_end", filters)
	analyticsSetStringSlice(cmd, "team-ids", "team_ids", filters)
	analyticsSetStringSlice(cmd, "user-ids", "user_ids", filters)
	analyticsSetStringSlice(cmd, "role-ids", "role_ids", filters)

	body := map[string]any{}
	if len(filters) > 0 {
		body["filters"] = filters
	}
	analyticsSetString(cmd, "time-zone", "time_zone", body)
	analyticsSetString(cmd, "order", "order", body)
	analyticsSetString(cmd, "order-by", "order_by", body)
	analyticsSetString(cmd, "aggregate-unit", "aggregate_unit", body)
	analyticsSetInt(cmd, "limit", "limit", body)
	analyticsSetString(cmd, "starting-after", "starting_after", body)
	analyticsSetString(cmd, "ending-before", "ending_before", body)
	return body
}

var analyticsMetricsUsersAllCmd = &cobra.Command{
	Use:   "metrics-users-all",
	Short: "Get aggregated metrics for all users",
	Long: `Return aggregated metrics for users, paginated via starting-after /
ending-before cursors.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics metrics-users-all \
    --created-at-start 2024-01-01T00:00:00Z \
    --limit 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return analyticsSendBody("POST", "/analytics/metrics/users/all", analyticsBuildUserBody(cmd))
	},
}

// ---------------------------------------------------------------------------
// Group E: raw incident filters (shared by raw-incidents and
// raw-responder-incidents). `updated_after` only applies to /analytics/raw/incidents.
// ---------------------------------------------------------------------------

func analyticsAddRawIncidentFlags(cmd *cobra.Command, includeUpdatedAfter bool) {
	f := cmd.Flags()
	f.String("created-at-start", "", "ISO8601 start of the created_at window")
	f.String("created-at-end", "", "ISO8601 end of the created_at window")
	if includeUpdatedAfter {
		f.String("updated-after", "", "ISO8601; only incidents updated after this time")
	}
	f.String("urgency", "", "Filter by urgency")
	f.Bool("major", false, "If true, only major incidents")
	f.StringSlice("team-ids", nil, "Filter to these team IDs")
	f.StringSlice("service-ids", nil, "Filter to these service IDs")
	f.StringSlice("priority-ids", nil, "Filter to these priority IDs")
	f.StringSlice("priority-names", nil, "Filter to these priority names")
	f.StringSlice("incident-type-ids", nil, "Filter to these incident type IDs")
	f.String("starting-after", "", "Pagination cursor: results after this cursor")
	f.String("ending-before", "", "Pagination cursor: results before this cursor")
	f.String("order", "", "Sort order: asc or desc")
	f.String("order-by", "", "Column to order by")
	f.Int("limit", 0, "Results per batch")
	f.String("time-zone", "", "Time zone for results")
}

func analyticsBuildRawIncidentBody(cmd *cobra.Command, includeUpdatedAfter bool) map[string]any {
	filters := map[string]any{}
	analyticsSetString(cmd, "created-at-start", "created_at_start", filters)
	analyticsSetString(cmd, "created-at-end", "created_at_end", filters)
	if includeUpdatedAfter {
		analyticsSetString(cmd, "updated-after", "updated_after", filters)
	}
	analyticsSetString(cmd, "urgency", "urgency", filters)
	analyticsSetBool(cmd, "major", "major", filters)
	analyticsSetStringSlice(cmd, "team-ids", "team_ids", filters)
	analyticsSetStringSlice(cmd, "service-ids", "service_ids", filters)
	analyticsSetStringSlice(cmd, "priority-ids", "priority_ids", filters)
	analyticsSetStringSlice(cmd, "priority-names", "priority_names", filters)
	analyticsSetStringSlice(cmd, "incident-type-ids", "incident_type_ids", filters)

	body := map[string]any{}
	if len(filters) > 0 {
		body["filters"] = filters
	}
	analyticsSetString(cmd, "starting-after", "starting_after", body)
	analyticsSetString(cmd, "ending-before", "ending_before", body)
	analyticsSetString(cmd, "order", "order", body)
	analyticsSetString(cmd, "order-by", "order_by", body)
	analyticsSetInt(cmd, "limit", "limit", body)
	analyticsSetString(cmd, "time-zone", "time_zone", body)
	return body
}

// ---------------------------------------------------------------------------
// POST /analytics/raw/incidents
// ---------------------------------------------------------------------------

var analyticsRawIncidentsCmd = &cobra.Command{
	Use:   "raw-incidents",
	Short: "Get raw data for multiple incidents",
	Long: `Return raw analytics data for incidents matching the given filters.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics raw-incidents \
    --created-at-start 2024-01-01T00:00:00Z \
    --created-at-end   2024-02-01T00:00:00Z \
    --limit 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return analyticsSendBody("POST", "/analytics/raw/incidents", analyticsBuildRawIncidentBody(cmd, true))
	},
}

// ---------------------------------------------------------------------------
// GET /analytics/raw/incidents/{id}
// ---------------------------------------------------------------------------

var analyticsRawIncidentCmd = &cobra.Command{
	Use:   "raw-incident <id>",
	Short: "Get raw analytics data for a single incident",
	Long: `Return raw analytics data for a single incident by ID.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics raw-incident PXYZ123`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/analytics/raw/incidents/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		analyticsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /analytics/raw/incidents/{id}/responses — GET with JSON body
// ---------------------------------------------------------------------------

var analyticsRawIncidentResponsesCmd = &cobra.Command{
	Use:   "raw-incident-responses <id>",
	Short: "Get raw responses for a single incident",
	Long: `Return raw response data (who responded, when) for a single incident.

Note: this endpoint is a GET that accepts a JSON body, per the PagerDuty spec.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics raw-incident-responses PXYZ123 --limit 100 --order asc`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		body := map[string]any{}
		analyticsSetInt(cmd, "limit", "limit", body)
		analyticsSetString(cmd, "order", "order", body)
		analyticsSetString(cmd, "order-by", "order_by", body)
		analyticsSetString(cmd, "time-zone", "time_zone", body)

		path := "/analytics/raw/incidents/" + args[0] + "/responses"
		// GET with body: only pass a body if the user set something.
		if len(body) == 0 {
			return analyticsSendBody("GET", path, nil)
		}
		return analyticsSendBody("GET", path, body)
	},
}

// ---------------------------------------------------------------------------
// POST /analytics/raw/responders/{responder_id}/incidents
// ---------------------------------------------------------------------------

var analyticsRawResponderIncidentsCmd = &cobra.Command{
	Use:   "raw-responder-incidents <responder_id>",
	Short: "Get raw incidents for a single responder",
	Long: `Return raw analytics data for incidents that a specific responder was
involved with.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics raw-responder-incidents PRESP01 \
    --created-at-start 2024-01-01T00:00:00Z`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "/analytics/raw/responders/" + args[0] + "/incidents"
		return analyticsSendBody("POST", path, analyticsBuildRawIncidentBody(cmd, false))
	},
}

// ---------------------------------------------------------------------------
// POST /analytics/raw/users
// ---------------------------------------------------------------------------

var analyticsRawUsersCmd = &cobra.Command{
	Use:   "raw-users",
	Short: "Get raw user analytics data",
	Long: `Return raw user analytics data matching the given filters.

Scoped OAuth requires: analytics.read

Example:
  pdcli analytics raw-users \
    --created-at-start 2024-01-01T00:00:00Z \
    --limit 25`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return analyticsSendBody("POST", "/analytics/raw/users", analyticsBuildUserBody(cmd))
	},
}

func init() {
	// Incident metric subcommands (7) share the same filter flag set.
	incidentMetricsCmds := []*cobra.Command{
		analyticsMetricsIncidentsAllCmd,
		analyticsMetricsIncidentsServicesCmd,
		analyticsMetricsIncidentsServicesAllCmd,
		analyticsMetricsIncidentsTeamsCmd,
		analyticsMetricsIncidentsTeamsAllCmd,
		analyticsMetricsIncidentsEscalationPoliciesCmd,
		analyticsMetricsIncidentsEscalationPoliciesAllCmd,
	}
	for _, c := range incidentMetricsCmds {
		analyticsAddIncidentMetricsFilterFlags(c)
	}

	// PD Advance filter flags (slight variant of incident metrics).
	{
		f := analyticsMetricsPdAdvanceUsageCmd.Flags()
		f.String("created-at-start", "", "ISO8601 start of the PD Advance usage window")
		f.String("created-at-end", "", "ISO8601 end of the PD Advance usage window")
		f.String("incident-created-at-start", "", "ISO8601 start of the incident created_at window")
		f.String("incident-created-at-end", "", "ISO8601 end of the incident created_at window")
		f.String("urgency", "", "Filter by urgency: high or low")
		f.Bool("major", false, "If true, only major incidents")
		f.Int("min-ackowledgements", 0, "Minimum acknowledgements (API field is misspelled)")
		f.Int("min-timeout-escalations", 0, "Minimum timeout-based escalations")
		f.Int("min-manual-escalations", 0, "Minimum manual escalations")
		f.StringSlice("team-ids", nil, "Filter to these team IDs")
		f.StringSlice("service-ids", nil, "Filter to these service IDs")
		f.StringSlice("escalation-policy-ids", nil, "Filter to these escalation policy IDs")
		f.StringSlice("priority-ids", nil, "Filter to these priority IDs")
		f.StringSlice("priority-names", nil, "Filter to these priority names")
		f.String("time-zone", "", "Time zone for results")
	}

	// Responder metrics (2 cmds).
	analyticsAddResponderMetricsFlags(analyticsMetricsRespondersAllCmd)
	analyticsAddResponderMetricsFlags(analyticsMetricsRespondersTeamsCmd)

	// User endpoints (metrics and raw).
	analyticsAddUserFlags(analyticsMetricsUsersAllCmd)
	analyticsAddUserFlags(analyticsRawUsersCmd)

	// Raw incidents.
	analyticsAddRawIncidentFlags(analyticsRawIncidentsCmd, true)
	analyticsAddRawIncidentFlags(analyticsRawResponderIncidentsCmd, false)

	// Raw incident responses (GET with body): only limit / order / order_by /
	// time_zone — no filters.
	{
		f := analyticsRawIncidentResponsesCmd.Flags()
		f.Int("limit", 0, "Results per batch")
		f.String("order", "", "Sort order: asc or desc")
		f.String("order-by", "", "Column to order by (only 'requested_at' is supported)")
		f.String("time-zone", "", "Time zone for results")
	}

	// Register all subcommands.
	analyticsCmd.AddCommand(
		analyticsMetricsIncidentsAllCmd,
		analyticsMetricsIncidentsServicesCmd,
		analyticsMetricsIncidentsServicesAllCmd,
		analyticsMetricsIncidentsTeamsCmd,
		analyticsMetricsIncidentsTeamsAllCmd,
		analyticsMetricsIncidentsEscalationPoliciesCmd,
		analyticsMetricsIncidentsEscalationPoliciesAllCmd,
		analyticsMetricsPdAdvanceUsageCmd,
		analyticsMetricsRespondersAllCmd,
		analyticsMetricsRespondersTeamsCmd,
		analyticsMetricsUsersAllCmd,
		analyticsRawIncidentsCmd,
		analyticsRawIncidentCmd,
		analyticsRawIncidentResponsesCmd,
		analyticsRawResponderIncidentsCmd,
		analyticsRawUsersCmd,
	)
	rootCmd.AddCommand(analyticsCmd)
}
