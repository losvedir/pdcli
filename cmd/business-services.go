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

// Business Services — PagerDuty OpenAPI spec tag "Business Services".

var businessServicesCmd = &cobra.Command{
	Use:   "business-services",
	Short: "Manage PagerDuty Business Services.",
	Long: `A Business Service models a business-facing service or product that is
supported by technical services in PagerDuty. Business Services can be used to
communicate the impact of incidents to non-technical stakeholders via Service
Dependencies and Business Service subscribers.`,
}

func businessServicesOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// businessServicesBuildBody builds the {"business_service": {...}} body for
// create/update.
func businessServicesBuildBody(cmd *cobra.Command) ([]byte, error) {
	bs := map[string]any{}
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		bs["name"] = v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		bs["description"] = v
	}
	if cmd.Flags().Changed("point-of-contact") {
		v, _ := cmd.Flags().GetString("point-of-contact")
		bs["point_of_contact"] = v
	}
	if cmd.Flags().Changed("team-id") {
		v, _ := cmd.Flags().GetString("team-id")
		bs["team"] = map[string]any{"id": v}
	}
	return json.Marshal(map[string]any{"business_service": bs})
}

func businessServicesAddBodyFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("name", "", "The name of the Business Service")
	f.String("description", "", "The description of the Business Service")
	f.String("point-of-contact", "", "The owner of the Business Service")
	f.String("team-id", "", "ID of the team that owns the Business Service")
}

// businessServicesBuildSubscribersBody builds the
// {"subscribers": [{"subscriber_id": "...", "subscriber_type": "..."}]} body.
func businessServicesBuildSubscribersBody(cmd *cobra.Command) ([]byte, error) {
	userIDs, _ := cmd.Flags().GetStringSlice("user-ids")
	teamIDs, _ := cmd.Flags().GetStringSlice("team-ids")
	if len(userIDs) == 0 && len(teamIDs) == 0 {
		return nil, fmt.Errorf("at least one --user-ids or --team-ids value required")
	}
	subs := make([]map[string]string, 0, len(userIDs)+len(teamIDs))
	for _, id := range userIDs {
		subs = append(subs, map[string]string{"subscriber_id": id, "subscriber_type": "user"})
	}
	for _, id := range teamIDs {
		subs = append(subs, map[string]string{"subscriber_id": id, "subscriber_type": "team"})
	}
	return json.Marshal(map[string]any{"subscribers": subs})
}

func businessServicesAddSubscribersFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringSlice("user-ids", nil, "User IDs to subscribe")
	f.StringSlice("team-ids", nil, "Team IDs to subscribe")
}

// ---------------------------------------------------------------------------
// GET /business_services — List Business Services
// ---------------------------------------------------------------------------

var businessServicesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Business Services",
	Long: `List existing Business Services.

Scoped OAuth requires: business_services.read

Examples:
  pdcli business-services list
  pdcli business-services list --limit 50 --total`,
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
		raw, err := client.DoRaw(context.Background(), "GET", "/business_services", q, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /business_services — Create a Business Service
// ---------------------------------------------------------------------------

var businessServicesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a Business Service",
	Long: `Create a new Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services create \
    --name "Checkout" \
    --description "Customer checkout flow" \
    --point-of-contact "payments-team@example.com" \
    --team-id PT1234`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := businessServicesBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "POST", "/business_services", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/{id} — Get a Business Service
// ---------------------------------------------------------------------------

var businessServicesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a Business Service",
	Long: `Get details about an existing Business Service.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services get PBS1234`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/business_services/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /business_services/{id} — Update a Business Service
// ---------------------------------------------------------------------------

var businessServicesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a Business Service",
	Long: `Update an existing Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services update PBS1234 \
    --name "Checkout v2" \
    --point-of-contact "new-owner@example.com"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := businessServicesBuildBody(cmd)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/business_services/"+args[0], nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /business_services/{id} — Delete a Business Service
// ---------------------------------------------------------------------------

var businessServicesDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a Business Service",
	Long: `Delete a Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services delete PBS1234`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/business_services/"+args[0], nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /business_services/{id}/account_subscription
// ---------------------------------------------------------------------------

var businessServicesSubscribeAccountCmd = &cobra.Command{
	Use:   "subscribe-account <id>",
	Short: "Create an account-wide subscription to a Business Service",
	Long: `Subscribe all members of the account to notifications for the given
Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services subscribe-account PBS1234`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		path := "/business_services/" + args[0] + "/account_subscription"
		raw, err := client.DoRaw(context.Background(), "POST", path, nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /business_services/{id}/account_subscription
// ---------------------------------------------------------------------------

var businessServicesUnsubscribeAccountCmd = &cobra.Command{
	Use:   "unsubscribe-account <id>",
	Short: "Remove an account-wide subscription to a Business Service",
	Long: `Remove the account-wide subscription for the given Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services unsubscribe-account PBS1234`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		path := "/business_services/" + args[0] + "/account_subscription"
		raw, err := client.DoRaw(context.Background(), "DELETE", path, nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/{id}/subscribers
// ---------------------------------------------------------------------------

var businessServicesListSubscribersCmd = &cobra.Command{
	Use:   "list-subscribers <id>",
	Short: "List subscribers of a Business Service",
	Long: `List all subscribers for the given Business Service.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services list-subscribers PBS1234`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		path := "/business_services/" + args[0] + "/subscribers"
		raw, err := client.DoRaw(context.Background(), "GET", path, nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /business_services/{id}/subscribers
// ---------------------------------------------------------------------------

var businessServicesAddSubscribersCmd = &cobra.Command{
	Use:   "add-subscribers <id>",
	Short: "Subscribe users or teams to a Business Service",
	Long: `Subscribe users and/or teams to notifications for the given Business
Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services add-subscribers PBS1234 \
    --user-ids PU1234,PU5678 \
    --team-ids PT9999`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := businessServicesBuildSubscribersBody(cmd)
		if err != nil {
			return err
		}
		path := "/business_services/" + args[0] + "/subscribers"
		raw, err := client.DoRaw(context.Background(), "POST", path, nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// POST /business_services/{id}/unsubscribe
// ---------------------------------------------------------------------------

var businessServicesRemoveSubscribersCmd = &cobra.Command{
	Use:   "remove-subscribers <id>",
	Short: "Unsubscribe users or teams from a Business Service",
	Long: `Remove subscribers from notifications for the given Business Service.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services remove-subscribers PBS1234 \
    --user-ids PU1234 \
    --team-ids PT9999`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		payload, err := businessServicesBuildSubscribersBody(cmd)
		if err != nil {
			return err
		}
		path := "/business_services/" + args[0] + "/unsubscribe"
		raw, err := client.DoRaw(context.Background(), "POST", path, nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/{id}/supporting_services/impacts
// ---------------------------------------------------------------------------

var businessServicesListSupportingImpactsCmd = &cobra.Command{
	Use:   "list-supporting-impacts <id>",
	Short: "List supporting Business Services impacting a Business Service",
	Long: `List the supporting Business Services for the given Business Service ID,
sorted by impacted status.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services list-supporting-impacts PBS1234 \
    --additional-fields services.highest_impacting_priority`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("additional-fields"); len(v) > 0 {
			for _, s := range v {
				q.Add("additional_fields[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("ids[]", s)
			}
		}
		path := "/business_services/" + args[0] + "/supporting_services/impacts"
		raw, err := client.DoRaw(context.Background(), "GET", path, q, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/impactors
// ---------------------------------------------------------------------------

var businessServicesListImpactorsCmd = &cobra.Command{
	Use:   "list-impactors",
	Short: "List impactors affecting Business Services",
	Long: `List Impactors currently affecting the specified Business Services.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services list-impactors --ids PBS1234,PBS5678`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("ids[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/business_services/impactors", q, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/impacts
// ---------------------------------------------------------------------------

var businessServicesListImpactsCmd = &cobra.Command{
	Use:   "list-impacts",
	Short: "List Business Services sorted by impacted status",
	Long: `List Business Services sorted by impacted status.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services list-impacts \
    --additional-fields services.highest_impacting_priority,total_impacted_count`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if v, _ := cmd.Flags().GetStringSlice("additional-fields"); len(v) > 0 {
			for _, s := range v {
				q.Add("additional_fields[]", s)
			}
		}
		if v, _ := cmd.Flags().GetStringSlice("ids"); len(v) > 0 {
			for _, s := range v {
				q.Add("ids[]", s)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/business_services/impacts", q, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /business_services/priority_thresholds
// ---------------------------------------------------------------------------

var businessServicesGetPriorityThresholdsCmd = &cobra.Command{
	Use:   "get-priority-thresholds",
	Short: "Get the account-level Business Service priority threshold",
	Long: `Get the global priority threshold for a Business Service to be considered
impacted by an Incident.

Scoped OAuth requires: business_services.read

Example:
  pdcli business-services get-priority-thresholds`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/business_services/priority_thresholds", nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// PUT /business_services/priority_thresholds
// ---------------------------------------------------------------------------

var businessServicesSetPriorityThresholdsCmd = &cobra.Command{
	Use:   "set-priority-thresholds",
	Short: "Set the account-level Business Service priority threshold",
	Long: `Set the account-level priority threshold for Business Service impact.
Incidents at or above this priority impact their Business Services.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services set-priority-thresholds \
    --priority-id PRIO123 \
    --order 2`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		id, _ := cmd.Flags().GetString("priority-id")
		order, _ := cmd.Flags().GetFloat64("order")
		body := map[string]any{
			"global_threshold": map[string]any{
				"id":    id,
				"order": order,
			},
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		raw, err := client.DoRaw(context.Background(), "PUT", "/business_services/priority_thresholds", nil, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// DELETE /business_services/priority_thresholds
// ---------------------------------------------------------------------------

var businessServicesDeletePriorityThresholdsCmd = &cobra.Command{
	Use:   "delete-priority-thresholds",
	Short: "Delete the account-level Business Service priority threshold",
	Long: `Delete the account-level priority threshold for Business Service impact.

Scoped OAuth requires: business_services.write

Example:
  pdcli business-services delete-priority-thresholds`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "DELETE", "/business_services/priority_thresholds", nil, nil)
		if err != nil {
			return err
		}
		businessServicesOutput(raw)
		return nil
	},
}

func init() {
	// list flags
	lf := businessServicesListCmd.Flags()
	lf.String("limit", "", "The number of results per page")
	lf.String("offset", "", "Offset to start pagination search results")
	lf.Bool("total", false, "Populate the total field in pagination responses")

	// create flags
	businessServicesAddBodyFlags(businessServicesCreateCmd)
	_ = businessServicesCreateCmd.MarkFlagRequired("name")

	// update flags
	businessServicesAddBodyFlags(businessServicesUpdateCmd)

	// subscriber flags
	businessServicesAddSubscribersFlags(businessServicesAddSubscribersCmd)
	businessServicesAddSubscribersFlags(businessServicesRemoveSubscribersCmd)

	// list-supporting-impacts flags
	lsi := businessServicesListSupportingImpactsCmd.Flags()
	lsi.StringSlice("additional-fields", nil, "Additional fields: services.highest_impacting_priority, total_impacted_count")
	lsi.StringSlice("ids", nil, "Filter to the given supporting Business Service IDs")

	// list-impactors flags
	li := businessServicesListImpactorsCmd.Flags()
	li.StringSlice("ids", nil, "Business Service IDs to query")
	_ = businessServicesListImpactorsCmd.MarkFlagRequired("ids")

	// list-impacts flags
	lip := businessServicesListImpactsCmd.Flags()
	lip.StringSlice("additional-fields", nil, "Additional fields: services.highest_impacting_priority, total_impacted_count")
	lip.StringSlice("ids", nil, "Filter to the given Business Service IDs")

	// set-priority-thresholds flags
	sp := businessServicesSetPriorityThresholdsCmd.Flags()
	sp.String("priority-id", "", "Priority ID for the threshold (required)")
	sp.Float64("order", 0, "Priority order value (required)")
	_ = businessServicesSetPriorityThresholdsCmd.MarkFlagRequired("priority-id")
	_ = businessServicesSetPriorityThresholdsCmd.MarkFlagRequired("order")

	businessServicesCmd.AddCommand(businessServicesListCmd)
	businessServicesCmd.AddCommand(businessServicesCreateCmd)
	businessServicesCmd.AddCommand(businessServicesGetCmd)
	businessServicesCmd.AddCommand(businessServicesUpdateCmd)
	businessServicesCmd.AddCommand(businessServicesDeleteCmd)
	businessServicesCmd.AddCommand(businessServicesSubscribeAccountCmd)
	businessServicesCmd.AddCommand(businessServicesUnsubscribeAccountCmd)
	businessServicesCmd.AddCommand(businessServicesListSubscribersCmd)
	businessServicesCmd.AddCommand(businessServicesAddSubscribersCmd)
	businessServicesCmd.AddCommand(businessServicesRemoveSubscribersCmd)
	businessServicesCmd.AddCommand(businessServicesListSupportingImpactsCmd)
	businessServicesCmd.AddCommand(businessServicesListImpactorsCmd)
	businessServicesCmd.AddCommand(businessServicesListImpactsCmd)
	businessServicesCmd.AddCommand(businessServicesGetPriorityThresholdsCmd)
	businessServicesCmd.AddCommand(businessServicesSetPriorityThresholdsCmd)
	businessServicesCmd.AddCommand(businessServicesDeletePriorityThresholdsCmd)
	rootCmd.AddCommand(businessServicesCmd)
}
