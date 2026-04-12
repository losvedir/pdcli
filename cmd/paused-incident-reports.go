package cmd

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/losvedir/pdcli/internal/pd"
	"github.com/spf13/cobra"
)

// Paused Incident Reports — PagerDuty OpenAPI spec tag "Paused Incident Reports".

var pausedIncidentReportsCmd = &cobra.Command{
	Use:   "paused-incident-reports",
	Short: "Reporting data for paused Incidents.",
	Long: `Provides paused Incident reporting data on services and accounts that have
paused Alerts.

Note: this feature is available as part of the Event Intelligence package or
Digital Operations plan only.`,
}

func pausedIncidentReportsOutput(raw []byte) {
	os.Stdout.Write(raw)
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		os.Stdout.Write([]byte("\n"))
	}
}

// pausedIncidentReportsQuery builds the shared query param set used by both
// endpoints: since, until, service_id, suspended_by.
func pausedIncidentReportsQuery(cmd *cobra.Command) (url.Values, error) {
	q := url.Values{}
	if v, _ := cmd.Flags().GetString("since"); v != "" {
		q.Set("since", v)
	}
	if v, _ := cmd.Flags().GetString("until"); v != "" {
		q.Set("until", v)
	}
	if v, _ := cmd.Flags().GetString("service-id"); v != "" {
		q.Set("service_id", v)
	}
	if v, _ := cmd.Flags().GetString("suspended-by"); v != "" {
		if v != "auto_pause" && v != "rules" {
			return nil, fmt.Errorf("--suspended-by must be auto_pause or rules")
		}
		q.Set("suspended_by", v)
	}
	return q, nil
}

func pausedIncidentReportsAddFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("since", "", "ISO8601 start of the reporting period (max 6 month lookback)")
	f.String("until", "", "ISO8601 end of the reporting period")
	f.String("service-id", "", "Limit the scope of reporting to a particular service")
	f.String("suspended-by", "", "Scope the response to alerts suspended by: auto_pause or rules")
}

// ---------------------------------------------------------------------------
// GET /paused_incident_reports/alerts
// ---------------------------------------------------------------------------

var pausedIncidentReportsAlertsCmd = &cobra.Command{
	Use:   "alerts",
	Short: "Get Paused Incident Reporting on Alerts",
	Long: `Return the 5 most recent alerts that were triggered after being paused and
the 5 most recent alerts that were resolved after being paused for a given
reporting period (maximum 6 months lookback).

Scoped OAuth requires: incidents.read

Examples:
  pdcli paused-incident-reports alerts
  pdcli paused-incident-reports alerts \
    --since 2024-01-01T00:00:00Z \
    --until 2024-02-01T00:00:00Z
  pdcli paused-incident-reports alerts --service-id P123456 --suspended-by auto_pause`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q, err := pausedIncidentReportsQuery(cmd)
		if err != nil {
			return err
		}
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/paused_incident_reports/alerts", q, nil)
		if err != nil {
			return err
		}
		pausedIncidentReportsOutput(raw)
		return nil
	},
}

// ---------------------------------------------------------------------------
// GET /paused_incident_reports/counts
// ---------------------------------------------------------------------------

var pausedIncidentReportsCountsCmd = &cobra.Command{
	Use:   "counts",
	Short: "Get Paused Incident Reporting counts",
	Long: `Return reporting counts for paused Incident usage for a given reporting
period (maximum 6 months lookback). Counts include total paused alerts,
alerts that were triggered after being paused, and alerts that were resolved
after being paused.

Scoped OAuth requires: incidents.read

Examples:
  pdcli paused-incident-reports counts
  pdcli paused-incident-reports counts \
    --since 2024-01-01T00:00:00Z \
    --until 2024-02-01T00:00:00Z
  pdcli paused-incident-reports counts --service-id P123456 --suspended-by rules`,
	RunE: func(cmd *cobra.Command, args []string) error {
		q, err := pausedIncidentReportsQuery(cmd)
		if err != nil {
			return err
		}
		client := pd.NewClient(requireToken())
		raw, err := client.DoRaw(context.Background(), "GET", "/paused_incident_reports/counts", q, nil)
		if err != nil {
			return err
		}
		pausedIncidentReportsOutput(raw)
		return nil
	},
}

func init() {
	pausedIncidentReportsAddFlags(pausedIncidentReportsAlertsCmd)
	pausedIncidentReportsAddFlags(pausedIncidentReportsCountsCmd)

	pausedIncidentReportsCmd.AddCommand(pausedIncidentReportsAlertsCmd)
	pausedIncidentReportsCmd.AddCommand(pausedIncidentReportsCountsCmd)
	rootCmd.AddCommand(pausedIncidentReportsCmd)
}
