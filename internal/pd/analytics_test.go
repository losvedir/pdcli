package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// The Analytics tag is read-only — each endpoint gets a fixture captured
// against a known date window on staging. Recordings were made with data
// present on the staging account (March 2025 incidents).

func analyticsDateRange() (string, string) {
	return "2025-03-01T00:00:00Z", "2025-04-01T00:00:00Z"
}

// TestAnalyticsMetricsIncidents exercises all 7 incident metric endpoints.
// They share a common request body shape (filters + aggregate_unit etc.),
// so a single table drives record + replay.
func TestAnalyticsMetricsIncidents(t *testing.T) {
	start, end := analyticsDateRange()
	body := map[string]any{
		"filters": map[string]any{
			"created_at_start": start,
			"created_at_end":   end,
		},
		"aggregate_unit": "month",
	}

	cases := []struct {
		name    string
		path    string
		fixture string
	}{
		{"all", "/analytics/metrics/incidents/all", "analytics_metrics_incidents_all"},
		{"services", "/analytics/metrics/incidents/services", "analytics_metrics_incidents_services"},
		{"services-all", "/analytics/metrics/incidents/services/all", "analytics_metrics_incidents_services_all"},
		{"teams", "/analytics/metrics/incidents/teams", "analytics_metrics_incidents_teams"},
		{"teams-all", "/analytics/metrics/incidents/teams/all", "analytics_metrics_incidents_teams_all"},
		{"escalation_policies", "/analytics/metrics/incidents/escalation_policies", "analytics_metrics_incidents_escalation_policies"},
		{"escalation_policies-all", "/analytics/metrics/incidents/escalation_policies/all", "analytics_metrics_incidents_escalation_policies_all"},
	}

	if *record {
		for _, tc := range cases {
			RecordFixture(t, tc.fixture, "POST", tc.path, "", body)
		}
	}

	fixtures := make([]Fixture, 0, len(cases))
	for _, tc := range cases {
		fixtures = append(fixtures, LoadFixture(t, tc.fixture))
	}
	server := NewFixtureServer(t, fixtures...)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	payload, _ := json.Marshal(body)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := client.DoRaw(ctx, "POST", tc.path, nil, strings.NewReader(string(payload)))
			if err != nil {
				t.Fatalf("POST %s: %v", tc.path, err)
			}
			var resp map[string]any
			if err := json.Unmarshal(raw, &resp); err != nil {
				t.Fatalf("%s: bad response JSON: %v", tc.name, err)
			}
			if _, ok := resp["data"]; !ok {
				t.Errorf("%s: response missing 'data' key", tc.name)
			}
		})
	}
}

// TestAnalyticsMetricsPdAdvance covers POST /analytics/metrics/pd_advance_usage/features.
func TestAnalyticsMetricsPdAdvance(t *testing.T) {
	start, end := analyticsDateRange()
	body := map[string]any{
		"filters": map[string]any{
			"created_at_start": start,
			"created_at_end":   end,
		},
	}
	fixtureName := "analytics_metrics_pd_advance_usage"
	path := "/analytics/metrics/pd_advance_usage/features"

	if *record {
		RecordFixture(t, fixtureName, "POST", path, "", body)
	}

	server := NewFixtureServer(t, LoadFixture(t, fixtureName))
	defer server.Close()
	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(context.Background(), "POST", path, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["data"]; !ok {
		t.Errorf("response missing 'data' key: %v", resp)
	}
}

// TestAnalyticsMetricsResponders covers the two responder metric endpoints.
// They use a different filter shape (date_range_start/end rather than created_at_*).
func TestAnalyticsMetricsResponders(t *testing.T) {
	start, end := analyticsDateRange()
	body := map[string]any{
		"filters": map[string]any{
			"date_range_start": start,
			"date_range_end":   end,
		},
	}
	cases := []struct {
		name    string
		path    string
		fixture string
	}{
		{"all", "/analytics/metrics/responders/all", "analytics_metrics_responders_all"},
		{"teams", "/analytics/metrics/responders/teams", "analytics_metrics_responders_teams"},
	}

	if *record {
		for _, tc := range cases {
			RecordFixture(t, tc.fixture, "POST", tc.path, "", body)
		}
	}

	fixtures := make([]Fixture, 0, len(cases))
	for _, tc := range cases {
		fixtures = append(fixtures, LoadFixture(t, tc.fixture))
	}
	server := NewFixtureServer(t, fixtures...)
	defer server.Close()
	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	payload, _ := json.Marshal(body)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := client.DoRaw(ctx, "POST", tc.path, nil, strings.NewReader(string(payload)))
			if err != nil {
				t.Fatalf("POST %s: %v", tc.path, err)
			}
			var resp map[string]any
			if err := json.Unmarshal(raw, &resp); err != nil {
				t.Fatalf("%s: bad response JSON: %v", tc.name, err)
			}
			if _, ok := resp["data"]; !ok {
				t.Errorf("%s: response missing 'data' key", tc.name)
			}
		})
	}
}

// TestAnalyticsMetricsUsersAll covers POST /analytics/metrics/users/all.
// NOTE: staging currently rejects top-level `limit` on this endpoint, so we
// leave it out even though the spec documents it.
func TestAnalyticsMetricsUsersAll(t *testing.T) {
	start, end := analyticsDateRange()
	body := map[string]any{
		"filters": map[string]any{
			"created_at_start": start,
			"created_at_end":   end,
		},
	}
	fixtureName := "analytics_metrics_users_all"
	path := "/analytics/metrics/users/all"

	if *record {
		RecordFixture(t, fixtureName, "POST", path, "", body)
	}

	server := NewFixtureServer(t, LoadFixture(t, fixtureName))
	defer server.Close()
	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(context.Background(), "POST", path, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["data"]; !ok {
		t.Errorf("response missing 'data' key: %v", resp)
	}
}

// TestAnalyticsRawIncidentChain records the raw incident list, then uses the
// first returned incident_id / assigned_user_id to exercise the single-incident
// and per-responder endpoints with self-consistent fixtures.
func TestAnalyticsRawIncidentChain(t *testing.T) {
	start, end := analyticsDateRange()
	listBody := map[string]any{
		"filters": map[string]any{
			"created_at_start": start,
			"created_at_end":   end,
		},
		"limit": 5,
	}

	const (
		listFixture       = "analytics_raw_incidents"
		singleFixture     = "analytics_raw_incident"
		responsesFixture  = "analytics_raw_incident_responses"
		responderFixture  = "analytics_raw_responder_incidents"
	)

	if *record {
		f := RecordFixture(t, listFixture, "POST", "/analytics/raw/incidents", "", listBody)
		resp, _ := f.Response.Body.(map[string]any)
		data, _ := resp["data"].([]any)
		if len(data) == 0 {
			t.Fatal("raw-incidents response has no data; cannot chain")
		}
		first, _ := data[0].(map[string]any)
		incidentID, _ := first["incident_id"].(string)
		if incidentID == "" {
			t.Fatalf("first row missing incident_id: %v", first)
		}
		// Extract a responder ID from assigned_user_ids.
		var responderID string
		if ids, ok := first["assigned_user_ids"].([]any); ok && len(ids) > 0 {
			responderID, _ = ids[0].(string)
		}
		if responderID == "" {
			t.Fatalf("first row missing assigned_user_ids: %v", first)
		}

		RecordFixture(t, singleFixture, "GET", "/analytics/raw/incidents/"+incidentID, "", nil)
		RecordFixture(t, responsesFixture, "GET", "/analytics/raw/incidents/"+incidentID+"/responses", "", nil)
		RecordFixture(t, responderFixture, "POST", "/analytics/raw/responders/"+responderID+"/incidents", "", listBody)
	}

	listFix := LoadFixture(t, listFixture)
	singleFix := LoadFixture(t, singleFixture)
	responsesFix := LoadFixture(t, responsesFixture)
	responderFix := LoadFixture(t, responderFixture)

	server := NewFixtureServer(t, listFix, singleFix, responsesFix, responderFix)
	defer server.Close()
	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Raw incidents list.
	payload, _ := json.Marshal(listBody)
	raw, err := client.DoRaw(ctx, "POST", "/analytics/raw/incidents", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("raw-incidents: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("raw-incidents bad JSON: %v", err)
	}
	data, ok := listResp["data"].([]any)
	if !ok || len(data) == 0 {
		t.Fatalf("raw-incidents: expected non-empty data array")
	}
	first := data[0].(map[string]any)
	incidentID, _ := first["incident_id"].(string)
	if incidentID == "" {
		t.Fatal("raw-incidents: first row missing incident_id")
	}

	// Single incident (GET).
	raw, err = client.DoRaw(ctx, "GET", "/analytics/raw/incidents/"+incidentID, nil, nil)
	if err != nil {
		t.Fatalf("raw-incident: %v", err)
	}
	var singleResp map[string]any
	if err := json.Unmarshal(raw, &singleResp); err != nil {
		t.Fatalf("raw-incident bad JSON: %v", err)
	}
	if got, _ := singleResp["incident_id"].(string); got != incidentID {
		t.Errorf("raw-incident incident_id = %q, want %q", got, incidentID)
	}

	// Incident responses (GET, no body).
	raw, err = client.DoRaw(ctx, "GET", "/analytics/raw/incidents/"+incidentID+"/responses", nil, nil)
	if err != nil {
		t.Fatalf("raw-incident-responses: %v", err)
	}
	var respsResp map[string]any
	if err := json.Unmarshal(raw, &respsResp); err != nil {
		t.Fatalf("raw-incident-responses bad JSON: %v", err)
	}
	if _, ok := respsResp["responses"]; !ok {
		t.Errorf("raw-incident-responses missing 'responses' key: %v", respsResp)
	}

	// Per-responder raw incidents.
	responderID, _ := first["assigned_user_ids"].([]any)
	if len(responderID) == 0 {
		t.Fatal("first row missing assigned_user_ids")
	}
	rid := responderID[0].(string)
	raw, err = client.DoRaw(ctx, "POST", "/analytics/raw/responders/"+rid+"/incidents", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("raw-responder-incidents: %v", err)
	}
	var responderResp map[string]any
	if err := json.Unmarshal(raw, &responderResp); err != nil {
		t.Fatalf("raw-responder-incidents bad JSON: %v", err)
	}
	if _, ok := responderResp["data"]; !ok {
		t.Errorf("raw-responder-incidents missing 'data' key: %v", responderResp)
	}
}

// TestAnalyticsRawUsers covers POST /analytics/raw/users.
func TestAnalyticsRawUsers(t *testing.T) {
	start, end := analyticsDateRange()
	body := map[string]any{
		"filters": map[string]any{
			"created_at_start": start,
			"created_at_end":   end,
		},
	}
	fixtureName := "analytics_raw_users"
	path := "/analytics/raw/users"

	if *record {
		RecordFixture(t, fixtureName, "POST", path, "", body)
	}

	server := NewFixtureServer(t, LoadFixture(t, fixtureName))
	defer server.Close()
	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(context.Background(), "POST", path, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["data"]; !ok {
		t.Errorf("response missing 'data' key: %v", resp)
	}
}
