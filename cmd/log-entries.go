package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

var logEntriesCmd = &cobra.Command{
	Use:   "log-entries",
	Short: "List and retrieve log entries.",
	Long: `List and retrieve log entries for your PagerDuty account.

Log entries are records of actions taken on incidents and services.

Scoped OAuth requires: log_entries.read`,
}

var logEntriesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List log entries",
	Long: `List all incident log entries across the entire account.

Scoped OAuth requires: log_entries.read`,
	Example: `  pdcli log-entries list
  pdcli log-entries list --since 2024-01-01T00:00:00Z --until 2024-02-01T00:00:00Z
  pdcli log-entries list --include incidents --include services`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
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
		if cmd.Flags().Changed("since") {
			v, _ := cmd.Flags().GetString("since")
			q.Set("since", v)
		}
		if cmd.Flags().Changed("until") {
			v, _ := cmd.Flags().GetString("until")
			q.Set("until", v)
		}
		if cmd.Flags().Changed("is-overview") {
			v, _ := cmd.Flags().GetBool("is-overview")
			q.Set("is_overview", fmt.Sprintf("%t", v))
		}
		if cmd.Flags().Changed("include") {
			vals, _ := cmd.Flags().GetStringSlice("include")
			for _, v := range vals {
				q.Add("include[]", v)
			}
		}
		if cmd.Flags().Changed("team-ids") {
			vals, _ := cmd.Flags().GetStringSlice("team-ids")
			for _, v := range vals {
				q.Add("team_ids[]", v)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/log_entries", q, nil)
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

var logEntriesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a log entry",
	Long: `Get details for a specific log entry.

Scoped OAuth requires: log_entries.read`,
	Example: `  pdcli log-entries get P1234567
  pdcli log-entries get P1234567 --include incidents --include channels`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := pd.NewClient(requireToken())
		q := url.Values{}
		if cmd.Flags().Changed("time-zone") {
			v, _ := cmd.Flags().GetString("time-zone")
			q.Set("time_zone", v)
		}
		if cmd.Flags().Changed("include") {
			vals, _ := cmd.Flags().GetStringSlice("include")
			for _, v := range vals {
				q.Add("include[]", v)
			}
		}
		raw, err := client.DoRaw(context.Background(), "GET", "/log_entries/"+args[0], q, nil)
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

var logEntriesUpdateChannelCmd = &cobra.Command{
	Use:   "update-channel <id>",
	Short: "Update log entry channel information",
	Long: `Update the channel information for a log entry.

The channel type cannot be changed — it must match the existing value.

Scoped OAuth requires: log_entries.write`,
	Example: `  pdcli log-entries update-channel P1234567 --type web_trigger --details "Updated details"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		channelType, _ := cmd.Flags().GetString("type")
		details, _ := cmd.Flags().GetString("details")
		body := map[string]any{
			"channel": map[string]any{
				"type":    channelType,
				"details": details,
			},
		}
		b, _ := json.Marshal(body)
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "PUT", "/log_entries/"+args[0]+"/channel", nil, bytes.NewReader(b))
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
	logEntriesListCmd.Flags().Int("limit", 0, "Number of results per page")
	logEntriesListCmd.Flags().Int("offset", 0, "Offset to start pagination search results")
	logEntriesListCmd.Flags().Bool("total", false, "Include total count in response")
	logEntriesListCmd.Flags().String("time-zone", "", "Time zone for date/time values")
	logEntriesListCmd.Flags().String("since", "", "Start of date range (ISO 8601)")
	logEntriesListCmd.Flags().String("until", "", "End of date range (ISO 8601)")
	logEntriesListCmd.Flags().Bool("is-overview", false, "Return only overview log entries")
	logEntriesListCmd.Flags().StringSlice("include", nil, "Additional data to include: incidents, services, channels, teams")
	logEntriesListCmd.Flags().StringSlice("team-ids", nil, "Filter by team IDs")

	logEntriesGetCmd.Flags().String("time-zone", "", "Time zone for date/time values")
	logEntriesGetCmd.Flags().StringSlice("include", nil, "Additional data to include: incidents, services, channels, teams")

	logEntriesUpdateChannelCmd.Flags().String("type", "", "Channel type (web_trigger or mobile)")
	logEntriesUpdateChannelCmd.Flags().String("details", "", "New channel details")
	logEntriesUpdateChannelCmd.MarkFlagRequired("type")
	logEntriesUpdateChannelCmd.MarkFlagRequired("details")

	logEntriesCmd.AddCommand(logEntriesListCmd)
	logEntriesCmd.AddCommand(logEntriesGetCmd)
	logEntriesCmd.AddCommand(logEntriesUpdateChannelCmd)
	rootCmd.AddCommand(logEntriesCmd)
}
