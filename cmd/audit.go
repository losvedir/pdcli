package cmd

import (
	"context"
	"net/url"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

// Audit — PagerDuty OpenAPI spec tag "Audit".

var auditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Query PagerDuty audit trail records.",
	Long: `Audit endpoints return audit trail records describing actions taken against
PagerDuty resources (who did what, when, and how).

Only admins, account owners, or global API tokens on accounts with the "Audit
Trail" feature can access these endpoints.`,
}

// ---------------------------------------------------------------------------
// GET /audit/records — List audit records
// ---------------------------------------------------------------------------

var auditListCmd = &cobra.Command{
	Use:   "list",
	Short: "List audit records",
	Long: `List audit trail records matching the provided query params. Results are
sorted by execution_time from newest to oldest and paginated via cursor.

If --since / --until are omitted, the API defaults to the past 24 hours.
--until may not be more than 31 days after --since.

Scoped OAuth requires: audit_records.read

Examples:
  pdcli audit list
  pdcli audit list --since 2024-01-01T00:00:00Z --until 2024-01-02T00:00:00Z
  pdcli audit list --root-resource-types users,services --actions create,update
  pdcli audit list --actor-type user_reference --actor-id PXYZ123
  pdcli audit list --limit 50 --cursor <next_cursor>`,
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
		if v, _ := cmd.Flags().GetStringSlice("root-resource-types"); len(v) > 0 {
			for _, s := range v {
				q.Add("root_resource_types[]", s)
			}
		}
		if v, _ := cmd.Flags().GetString("actor-type"); v != "" {
			q.Set("actor_type", v)
		}
		if v, _ := cmd.Flags().GetString("actor-id"); v != "" {
			q.Set("actor_id", v)
		}
		if v, _ := cmd.Flags().GetString("method-type"); v != "" {
			q.Set("method_type", v)
		}
		if v, _ := cmd.Flags().GetString("method-truncated-token"); v != "" {
			q.Set("method_truncated_token", v)
		}
		if v, _ := cmd.Flags().GetStringSlice("actions"); len(v) > 0 {
			for _, s := range v {
				q.Add("actions[]", s)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/audit/records", q, nil)
		if err != nil {
			return err
		}
		os.Stdout.Write(raw)
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			os.Stdout.Write([]byte("\n"))
		}
		return nil
	},
}

func init() {
	f := auditListCmd.Flags()
	f.String("limit", "", "Maximum number of results per page")
	f.String("cursor", "", "Pagination cursor from a previous response's next_cursor")
	f.String("since", "", "ISO8601 start of the date range (default: now - 24h)")
	f.String("until", "", "ISO8601 end of the date range (default: now; max 31 days after --since)")
	f.StringSlice("root-resource-types", nil, "Filter by root resource type: users, teams, schedules, escalation_policies, services")
	f.String("actor-type", "", "Filter by actor type: user_reference, api_key_reference, app_reference")
	f.String("actor-id", "", "Filter by actor ID (must be used with --actor-type)")
	f.String("method-type", "", "Filter by method: browser, oauth, api_token, identity_provider, other")
	f.String("method-truncated-token", "", "Filter by truncated token (must be used with --method-type)")
	f.StringSlice("actions", nil, "Filter by action: create, update, delete")

	auditCmd.AddCommand(auditListCmd)
	rootCmd.AddCommand(auditCmd)
}
