package cmd

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

var notificationsCmd = &cobra.Command{
	Use:   "notifications",
	Short: "List notifications delivered to responders.",
	Long: `List notifications that have been delivered to responders.

A notification is created when an incident is triggered or escalated.

Scoped OAuth requires: users:notifications.read`,
}

var notificationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notifications",
	Long: `List notifications for a given time range, optionally filtered by type.

Notification types: sms_notification, email_notification, phone_notification, push_notification.

Scoped OAuth requires: users:notifications.read`,
	Example: `  pdcli notifications list --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z
  pdcli notifications list --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z --filter sms_notification
  pdcli notifications list --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z --include users`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}

		since, _ := cmd.Flags().GetString("since")
		q.Set("since", since)

		until, _ := cmd.Flags().GetString("until")
		q.Set("until", until)

		if cmd.Flags().Changed("limit") {
			v, _ := cmd.Flags().GetInt("limit")
			q.Set("limit", fmt.Sprintf("%d", v))
		}
		if cmd.Flags().Changed("offset") {
			v, _ := cmd.Flags().GetInt("offset")
			q.Set("offset", fmt.Sprintf("%d", v))
		}
		if cmd.Flags().Changed("total") {
			v, _ := cmd.Flags().GetBool("total")
			q.Set("total", fmt.Sprintf("%t", v))
		}
		if cmd.Flags().Changed("time-zone") {
			v, _ := cmd.Flags().GetString("time-zone")
			q.Set("time_zone", v)
		}
		if cmd.Flags().Changed("filter") {
			v, _ := cmd.Flags().GetString("filter")
			q.Set("filter", v)
		}
		if cmd.Flags().Changed("include") {
			vals, _ := cmd.Flags().GetStringSlice("include")
			for _, v := range vals {
				q.Add("include[]", v)
			}
		}

		raw, err := client.DoRaw(context.Background(), "GET", "/notifications", q, nil)
		if err != nil {
			return err
		}
		os.Stdout.Write(raw)
		if len(raw) > 0 && raw[len(raw)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
		return nil
	},
}

func init() {
	notificationsListCmd.Flags().String("since", "", "Start of date range (ISO 8601, required)")
	notificationsListCmd.Flags().String("until", "", "End of date range, less than 3 months from since (ISO 8601, required)")
	notificationsListCmd.Flags().Int("limit", 0, "Number of results per page")
	notificationsListCmd.Flags().Int("offset", 0, "Offset to start pagination search results")
	notificationsListCmd.Flags().Bool("total", false, "Include total count in response")
	notificationsListCmd.Flags().String("time-zone", "", "Time zone for date/time values")
	notificationsListCmd.Flags().String("filter", "", "Return notifications of this type only (sms_notification, email_notification, phone_notification, push_notification)")
	notificationsListCmd.Flags().StringSlice("include", nil, "Additional data to include: users")
	notificationsListCmd.MarkFlagRequired("since")
	notificationsListCmd.MarkFlagRequired("until")

	notificationsCmd.AddCommand(notificationsListCmd)
	rootCmd.AddCommand(notificationsCmd)
}
