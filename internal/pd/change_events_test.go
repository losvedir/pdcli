package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestChangeEventsLifecycle exercises list → get → update against a real
// pre-existing change event on the staging account. Change events are
// created via the V2 Events API (a separate endpoint outside this spec),
// so the lifecycle picks an existing event rather than creating one.
func TestChangeEventsLifecycle(t *testing.T) {
	updateBody := map[string]any{
		"change_event": map[string]any{
			"type":    "change_event",
			"summary": "pdcli test update",
			"custom_details": map[string]any{
				"pdcli_test": "true",
			},
		},
	}

	if *record {
		listFix := RecordFixture(t, "change_events_list", "GET", "/change_events", "limit=5", nil)
		resp, _ := listFix.Response.Body.(map[string]any)
		events, _ := resp["change_events"].([]any)
		if len(events) == 0 {
			t.Fatal("staging account has no change events to record against; send one via the V2 Events API first")
		}
		first, _ := events[0].(map[string]any)
		id, _ := first["id"].(string)
		if id == "" {
			t.Fatalf("first change event missing id: %v", first)
		}
		RecordFixture(t, "change_events_get", "GET", "/change_events/"+id, "", nil)
		RecordFixture(t, "change_events_update", "PUT", "/change_events/"+id, "", updateBody)
	}

	listFix := LoadFixture(t, "change_events_list")
	getFix := LoadFixture(t, "change_events_get")
	updateFix := LoadFixture(t, "change_events_update")

	server := NewFixtureServer(t, listFix, getFix, updateFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// List.
	raw, err := client.DoRaw(ctx, "GET", "/change_events", nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list response JSON: %v", err)
	}
	events, ok := listResp["change_events"].([]any)
	if !ok {
		t.Fatal("list response missing 'change_events' array")
	}
	if len(events) == 0 {
		t.Fatal("list returned no change events")
	}
	first, _ := events[0].(map[string]any)
	id, _ := first["id"].(string)
	if id == "" {
		t.Fatal("first change event missing id")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/change_events/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	ev, ok := getResp["change_event"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'change_event' key")
	}
	if ev["id"] != id {
		t.Errorf("get id = %q, want %q", ev["id"], id)
	}

	// Update.
	payload, _ := json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/change_events/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updated, ok := updateResp["change_event"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'change_event' key")
	}
	if updated["summary"] != "pdcli test update" {
		t.Errorf("update summary = %q, want %q", updated["summary"], "pdcli test update")
	}
}

func TestChangeEventsList(t *testing.T) {
	fixtureName := "change_events_list"

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/change_events", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["change_events"].([]any); !ok {
		t.Errorf("response missing 'change_events' array")
	}
}

func TestChangeEventsListForService(t *testing.T) {
	fixtureName := "change_events_list_for_service"

	if *record {
		// Discover a service id by listing change events and reading the
		// services[] reference on the first one.
		listFix := RecordFixture(t, "change_events_list", "GET", "/change_events", "limit=5", nil)
		resp, _ := listFix.Response.Body.(map[string]any)
		events, _ := resp["change_events"].([]any)
		var serviceID string
		for _, e := range events {
			ev, _ := e.(map[string]any)
			svcs, _ := ev["services"].([]any)
			if len(svcs) == 0 {
				continue
			}
			svc, _ := svcs[0].(map[string]any)
			if s, _ := svc["id"].(string); s != "" {
				serviceID = s
				break
			}
		}
		if serviceID == "" {
			t.Fatal("no change events with an attached service found")
		}
		RecordFixture(t, fixtureName, "GET", "/services/"+serviceID+"/change_events", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["change_events"].([]any); !ok {
		t.Errorf("response missing 'change_events' array")
	}
}

func TestChangeEventsListForIncident(t *testing.T) {
	fixtureName := "change_events_list_for_incident"

	if *record {
		// Discover an incident id.
		incFix := RecordFixture(t, "change_events_incidents_probe", "GET", "/incidents", "limit=5", nil)
		resp, _ := incFix.Response.Body.(map[string]any)
		incidents, _ := resp["incidents"].([]any)
		if len(incidents) == 0 {
			t.Fatal("staging account has no incidents to record against")
		}
		inc, _ := incidents[0].(map[string]any)
		incidentID, _ := inc["id"].(string)
		if incidentID == "" {
			t.Fatal("first incident missing id")
		}
		RecordFixture(t, fixtureName, "GET", "/incidents/"+incidentID+"/related_change_events", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["change_events"].([]any); !ok {
		t.Errorf("response missing 'change_events' array")
	}
}
