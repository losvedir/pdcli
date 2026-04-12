package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestIncidentsCreate(t *testing.T) {
	reqBody := map[string]any{
		"incident": map[string]any{
			"type":  "incident",
			"title": "Test incident from pdcli",
			"service": map[string]any{
				"id":   "PPVUD2L",
				"type": "service_reference",
			},
		},
	}

	fixtureName := "incidents_create"

	if *record {
		f := RecordFixture(t, fixtureName, "POST", "/incidents", "", reqBody)
		// Also record the resolve so we clean up after ourselves.
		incidentResp, ok := f.Response.Body.(map[string]any)
		if ok {
			inc, _ := incidentResp["incident"].(map[string]any)
			if id, _ := inc["id"].(string); id != "" {
				resolveBody := map[string]any{
					"incident": map[string]any{
						"type":   "incident_reference",
						"status": "resolved",
					},
				}
				RecordFixture(t, "incidents_resolve", "PUT", "/incidents/"+id, "", resolveBody)
			}
		}
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	payload, _ := json.Marshal(reqBody)
	raw, err := client.DoRaw(context.Background(), "POST", "/incidents", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Parse response and check key fields.
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	incident, ok := resp["incident"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'incident' key")
	}
	if incident["title"] != "Test incident from pdcli" {
		t.Errorf("title = %q, want %q", incident["title"], "Test incident from pdcli")
	}
	if incident["status"] != "triggered" {
		t.Errorf("status = %q, want %q", incident["status"], "triggered")
	}
	if incident["type"] != "incident" {
		t.Errorf("type = %q, want %q", incident["type"], "incident")
	}
}

func TestIncidentsCreateAPIError(t *testing.T) {
	// Simulate a 400 error (e.g. missing required field).
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/incidents",
		},
		Response: FixtureResponse{
			Status: 400,
			Body: map[string]any{
				"error": map[string]any{
					"message": "Invalid Input Provided",
					"code":    2001,
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	payload := `{"incident":{"type":"incident","title":""}}`
	_, err := client.DoRaw(context.Background(), "POST", "/incidents", nil, strings.NewReader(payload))
	if err == nil {
		t.Fatal("expected error for 400 response")
	}

	apiErr, ok := err.(*pd.APIError)
	if !ok {
		t.Fatalf("expected *pd.APIError, got %T", err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("status = %d, want 400", apiErr.StatusCode)
	}
}
