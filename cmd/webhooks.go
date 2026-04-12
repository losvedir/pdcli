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

var webhooksCmd = &cobra.Command{
	Use:   "webhooks",
	Short: "Manage webhook subscriptions.",
	Long: `A webhook is a way to receive events that occur on the PagerDuty platform via
an HTTP POST request. V3 webhooks are set up by creating a webhook subscription.`,
}

var webhooksCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a webhook subscription",
	Long: `Create a new webhook subscription.

For more information on webhook subscriptions and how they are used to configure
v3 webhooks see the Webhooks v3 Developer Documentation.

Scoped OAuth requires: webhook_subscriptions.write

Examples:
  # Subscribe to incident events on a service
  pdcli webhooks create \
    --url "https://example.com/webhooks" \
    --events incident.triggered,incident.acknowledged,incident.resolved \
    --filter-type service_reference \
    --filter-id P393ZNQ

  # Account-wide subscription
  pdcli webhooks create \
    --url "https://example.com/webhooks" \
    --events incident.triggered \
    --filter-type account_reference

  # With a custom header and description
  pdcli webhooks create \
    --url "https://example.com/webhooks" \
    --events incident.triggered \
    --filter-type service_reference \
    --filter-id P393ZNQ \
    --custom-header "X-My-Header: some-value" \
    --description "Prod incident notifications"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())

		url, _ := cmd.Flags().GetString("url")
		events, _ := cmd.Flags().GetStringSlice("events")
		filterType, _ := cmd.Flags().GetString("filter-type")
		filterID, _ := cmd.Flags().GetString("filter-id")
		description, _ := cmd.Flags().GetString("description")
		active, _ := cmd.Flags().GetBool("active")
		customHeaders, _ := cmd.Flags().GetStringSlice("custom-header")

		// Build the delivery_method object.
		deliveryMethod := map[string]any{
			"type": "http_delivery_method",
			"url":  url,
		}
		if len(customHeaders) > 0 {
			headers := make([]map[string]string, 0, len(customHeaders))
			for _, h := range customHeaders {
				name, value, ok := strings.Cut(h, ":")
				if !ok {
					return fmt.Errorf("invalid custom header %q: expected \"Name: Value\"", h)
				}
				headers = append(headers, map[string]string{
					"name":  strings.TrimSpace(name),
					"value": strings.TrimSpace(value),
				})
			}
			deliveryMethod["custom_headers"] = headers
		}

		// Build the filter object.
		filter := map[string]any{
			"type": filterType,
		}
		if filterID != "" {
			filter["id"] = filterID
		}

		// Build the top-level request body.
		body := map[string]any{
			"webhook_subscription": map[string]any{
				"type":            "webhook_subscription",
				"delivery_method": deliveryMethod,
				"events":          events,
				"filter":          filter,
				"active":          active,
			},
		}
		if description != "" {
			body["webhook_subscription"].(map[string]any)["description"] = description
		}

		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}

		raw, err := client.DoRaw(context.Background(), "POST", "/webhook_subscriptions", nil, strings.NewReader(string(payload)))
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
	f := webhooksCreateCmd.Flags()
	f.String("url", "", "The destination URL for webhook delivery (required)")
	f.StringSlice("events", nil, "Event types to subscribe to, e.g. incident.triggered,incident.resolved (required)")
	f.String("filter-type", "", "Filter type: account_reference, service_reference, team_reference (required)")
	f.String("filter-id", "", "ID of the service or team to filter on (required unless filter-type is account_reference)")
	f.String("description", "", "A short description of the webhook subscription")
	f.Bool("active", true, "Whether this subscription produces webhook events")
	f.StringSlice("custom-header", nil, `Custom headers as "Name: Value" pairs`)

	_ = webhooksCreateCmd.MarkFlagRequired("url")
	_ = webhooksCreateCmd.MarkFlagRequired("events")
	_ = webhooksCreateCmd.MarkFlagRequired("filter-type")

	webhooksCmd.AddCommand(webhooksCreateCmd)
	rootCmd.AddCommand(webhooksCmd)
}
