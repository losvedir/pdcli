package pd_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestPausedIncidentReportsAlerts(t *testing.T) {
	fixtureName := "paused_incident_reports_alerts"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/paused_incident_reports/alerts", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/paused_incident_reports/alerts", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	alerts, ok := resp["paused_incident_reporting_alerts"].(map[string]any)
	if !ok {
		t.Fatalf("response missing 'paused_incident_reporting_alerts' object: %v", resp)
	}
	for _, key := range []string{"triggered_after_pause_alerts", "resolved_after_pause_alerts"} {
		if _, ok := alerts[key].([]any); !ok {
			t.Errorf("alerts missing %q array", key)
		}
	}
}

func TestPausedIncidentReportsAlertsFiltered(t *testing.T) {
	fixtureName := "paused_incident_reports_alerts_filtered"
	query := "suspended_by=auto_pause"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/paused_incident_reports/alerts", query, nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/paused_incident_reports/alerts", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["paused_incident_reporting_alerts"].(map[string]any); !ok {
		t.Fatalf("response missing 'paused_incident_reporting_alerts' object: %v", resp)
	}
}

func TestPausedIncidentReportsCounts(t *testing.T) {
	fixtureName := "paused_incident_reports_counts"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/paused_incident_reports/counts", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/paused_incident_reports/counts", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	counts, ok := resp["paused_incident_reporting_counts"].(map[string]any)
	if !ok {
		t.Fatalf("response missing 'paused_incident_reporting_counts' object: %v", resp)
	}
	for _, key := range []string{"paused_count", "triggered_after_pause_count", "resolved_after_pause_count"} {
		if _, ok := counts[key]; !ok {
			t.Errorf("counts missing %q field", key)
		}
	}
}
