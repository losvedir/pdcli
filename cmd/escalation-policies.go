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

// Escalation Policies — PagerDuty OpenAPI spec tag "Escalation Policies".

var escalationPoliciesCmd = &cobra.Command{
	Use:   "escalation-policies",
	Short: "Manage PagerDuty escalation policies.",
	Long: `Escalation policies define which user should be alerted at which time.
They are used by services to determine who to notify when an incident is triggered.`,
}

func epOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// epBuildBody constructs the {"escalation_policy": {...}} request body for
// create and update. escalation_rules is provided as a raw JSON array string.
func epBuildBody(cmd *cobra.Command) ([]byte, error) {
	policy := map[string]any{
		"type": "escalation_policy",
	}

	if v, _ := cmd.Flags().GetString("name"); v != "" {
		policy["name"] = v
	}
	if v, _ := cmd.Flags().GetString("description"); v != "" {
		policy["description"] = v
	}
	if v, _ := cmd.Flags().GetInt("num-loops"); cmd.Flags().Changed("num-loops") {
		policy["num_loops"] = v
	}
	if v, _ := cmd.Flags().GetString("on-call-handoff-notifications"); v != "" {
		policy["on_call_handoff_notifications"] = v
	}
	if ids, _ := cmd.Flags().GetStringSlice("team-ids"); len(ids) > 0 {
		teams := make([]map[string]string, len(ids))
		for i, id := range ids {
			teams[i] = map[string]string{"id": id, "type": "team_reference"}
		}
		policy["teams"] = teams
	}
	if v, _ := cmd.Flags().GetString("rules"); v != "" {
		var rules []any
		if err := json.Unmarshal([]byte(v), &rules); err != nil {
			return nil, fmt.Errorf("--rules is not valid JSON: %w", err)
		}
		policy["escalation_rules"] = rules
	}

	return json.Marshal(map[string]any{"escalation_policy": policy})
}

// ---------------------------------------------------------------------------
// GET /escalation_policies — List escalation policies
// ---------------------------------------------------------------------------

var epListCmd = &cobra.Command{
	Use:   "list",
	Short: "List escalation policies",
	Long: `List all of the existing escalation policies.

Scoped OAuth requires: escalation_policies.read

Examples:
  pdcli escalation-policies list
  pdcli escalation-policies list --query "Engineering"
  pdcli escalation-policies list --team-ids PQ9K7I8 --include teams,services
  pdcli escalation-policies list --sort-by name:desc --limit 25`,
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
		if ids, _ := cmd.Flags().GetStringSlice("user-ids"); len(ids) > 0 {
			for _, id := range ids {
				q.Add("user_ids[]", id)
			}
		}
		if ids, _ := cmd.Flags().GetStringSlice("team-ids"); len(ids) > 0 {
			for _, id := range ids {
				q.Add("team_ids[]", id)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("sort-by"); v != "" {
			q.Set("sort_by", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/escalation_policies", q, nil)
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /escalation_policies — Create an escalation policy
// ---------------------------------------------------------------------------

var epCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an escalation policy",
	Long: `Create a new escalation policy. At least one escalation rule must be provided.

Escalation rules are passed as a JSON array via --rules. Each rule must include
escalation_delay_in_minutes and a targets array of typed references.

Scoped OAuth requires: escalation_policies.write

Examples:
  pdcli escalation-policies create \
    --name "Engineering On-Call" \
    --rules '[{"escalation_delay_in_minutes":30,"targets":[{"id":"PEYSGVF","type":"user_reference"}]}]'

  pdcli escalation-policies create \
    --name "Ops Policy" \
    --description "Primary ops escalation" \
    --num-loops 2 \
    --on-call-handoff-notifications always \
    --team-ids PQ9K7I8 \
    --rules '[{"escalation_delay_in_minutes":15,"targets":[{"id":"PSCH7K","type":"schedule_reference"}]}]'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := epBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/escalation_policies", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /escalation_policies/{id} — Get an escalation policy
// ---------------------------------------------------------------------------

var epGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an escalation policy",
	Long: `Get information about an existing escalation policy and its rules.

Scoped OAuth requires: escalation_policies.read

Examples:
  pdcli escalation-policies get PQIL2IX
  pdcli escalation-policies get PQIL2IX --include services,teams`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetStringSlice("include"); len(v) > 0 {
			for _, s := range v {
				q.Add("include[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/escalation_policies/"+args[0], q, nil)
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /escalation_policies/{id} — Update an escalation policy
// ---------------------------------------------------------------------------

var epUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an escalation policy",
	Long: `Update an existing escalation policy and its rules.

Escalation rules are passed as a JSON array via --rules. Each rule must include
escalation_delay_in_minutes and a targets array of typed references.

Scoped OAuth requires: escalation_policies.write

Examples:
  pdcli escalation-policies update PQIL2IX --name "Engineering On-Call v2"

  pdcli escalation-policies update PQIL2IX \
    --num-loops 3 \
    --rules '[{"escalation_delay_in_minutes":30,"targets":[{"id":"PEYSGVF","type":"user_reference"}]}]'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		payload, err := epBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "PUT", "/escalation_policies/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /escalation_policies/{id} — Delete an escalation policy
// ---------------------------------------------------------------------------

var epDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an escalation policy",
	Long: `Delete an existing escalation policy and its rules.

The escalation policy must not be in use by any services.

Scoped OAuth requires: escalation_policies.write

Example:
  pdcli escalation-policies delete PQIL2IX`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/escalation_policies/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /escalation_policies/{id}/audit/records — List audit records
// ---------------------------------------------------------------------------

var epAuditRecordsCmd = &cobra.Command{
	Use:   "audit-records <id>",
	Short: "List audit records for an escalation policy",
	Long: `List audit records of changes made to an escalation policy.

Records are sorted by execution_time from newest to oldest. Uses cursor-based
pagination — pass the next_cursor value from the response as --cursor to fetch
the next page.

Scoped OAuth requires: audit_records.read

Examples:
  pdcli escalation-policies audit-records PQIL2IX
  pdcli escalation-policies audit-records PQIL2IX --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z
  pdcli escalation-policies audit-records PQIL2IX --cursor eyJvcmRlciI6ImRlc2Mi...`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("cursor"); v != "" {
			q.Set("cursor", v)
		}
		if v, _ := cmd.Flags().GetString("since"); v != "" {
			q.Set("since", v)
		}
		if v, _ := cmd.Flags().GetString("until"); v != "" {
			q.Set("until", v)
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/escalation_policies/"+args[0]+"/audit/records", q, nil)
		if err != nil {
			return err
		}
		epOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := epListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")
	lf.String("query", "", "Filter results to escalation policies whose name matches the query")
	lf.StringSlice("user-ids", nil, "Show only escalation policies with any of these users as a target")
	lf.StringSlice("team-ids", nil, "Show only escalation policies for the given team IDs")
	lf.StringSlice("include", nil, "Additional models to include in the response (services, teams, targets)")
	lf.String("sort-by", "", "Field to sort results by: name, name:asc, name:desc (default: name)")

	// create flags
	cf := epCreateCmd.Flags()
	cf.String("name", "", "The name of the escalation policy (required)")
	cf.String("description", "", "Escalation policy description")
	cf.Int("num-loops", 0, "Number of times to repeat the escalation after reaching the end (default: 0)")
	cf.String("on-call-handoff-notifications", "", "When to send on-call handoff notifications: if_has_services or always")
	cf.StringSlice("team-ids", nil, "Team IDs to associate with the policy (one team max)")
	cf.String("rules", "", `Escalation rules as a JSON array (required). Each rule: {"escalation_delay_in_minutes":N,"targets":[{"id":"PID","type":"user_reference"}]}`)
	_ = epCreateCmd.MarkFlagRequired("name")
	_ = epCreateCmd.MarkFlagRequired("rules")

	// get flags
	gf := epGetCmd.Flags()
	gf.StringSlice("include", nil, "Additional models to include in the response (services, teams, targets)")

	// update flags — same shape as create, none required
	uf := epUpdateCmd.Flags()
	uf.String("name", "", "The name of the escalation policy")
	uf.String("description", "", "Escalation policy description")
	uf.Int("num-loops", 0, "Number of times to repeat the escalation after reaching the end")
	uf.String("on-call-handoff-notifications", "", "When to send on-call handoff notifications: if_has_services or always")
	uf.StringSlice("team-ids", nil, "Team IDs to associate with the policy (one team max)")
	uf.String("rules", "", `Escalation rules as a JSON array. Each rule: {"escalation_delay_in_minutes":N,"targets":[{"id":"PID","type":"user_reference"}]}`)

	// audit-records flags
	af := epAuditRecordsCmd.Flags()
	af.String("limit", "", "Maximum number of records to return")
	af.String("cursor", "", "Cursor for the next page of results (from next_cursor in a previous response)")
	af.String("since", "", "Start of date range (RFC 3339, e.g. 2024-01-01T00:00:00Z); defaults to 24 hours ago")
	af.String("until", "", "End of date range (RFC 3339); defaults to now, max 31 days after since")

	escalationPoliciesCmd.AddCommand(epListCmd)
	escalationPoliciesCmd.AddCommand(epCreateCmd)
	escalationPoliciesCmd.AddCommand(epGetCmd)
	escalationPoliciesCmd.AddCommand(epUpdateCmd)
	escalationPoliciesCmd.AddCommand(epDeleteCmd)
	escalationPoliciesCmd.AddCommand(epAuditRecordsCmd)
	rootCmd.AddCommand(escalationPoliciesCmd)
}
