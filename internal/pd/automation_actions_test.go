package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// The staging account used for fixture recording is not entitled to the
// Automation Actions feature (API returns 402). These tests use hand-written
// fixtures modeled on the example responses in spec/openapiv3.json, following
// the same pattern as TestAddonsInstallAPIError. They cover request-body
// construction and response parsing — not live API behaviour.

func TestAutomationActionsCreateAndGet(t *testing.T) {
	createResp := map[string]any{
		"action": map[string]any{
			"id":                                        "01DA2MLYN0J5EFC1LKWXUKDDKT",
			"type":                                      "action",
			"name":                                      "pdcli test action",
			"description":                               "Created by pdcli test",
			"action_type":                               "script",
			"action_data_reference":                     map[string]any{"script": "echo hello"},
			"creation_time":                             "2026-04-11T12:00:00Z",
			"modify_time":                               "2026-04-11T12:00:00Z",
			"only_invocable_on_unresolved_incidents":    false,
			"allow_invocation_manually":                 true,
			"allow_invocation_from_event_orchestration": true,
			"map_to_all_services":                       false,
		},
	}

	fixtures := []Fixture{
		{
			Request:  FixtureRequest{Method: "POST", Path: "/automation_actions/actions"},
			Response: FixtureResponse{Status: 201, Body: createResp},
		},
		{
			Request:  FixtureRequest{Method: "GET", Path: "/automation_actions/actions/01DA2MLYN0J5EFC1LKWXUKDDKT"},
			Response: FixtureResponse{Status: 200, Body: createResp},
		},
	}

	server := NewFixtureServer(t, fixtures...)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// What the cmd layer would send — a script action body with services/teams.
	body := map[string]any{
		"action": map[string]any{
			"name":        "pdcli test action",
			"description": "Created by pdcli test",
			"action_type": "script",
			"action_data_reference": map[string]any{
				"script": "echo hello",
			},
			"services": []map[string]any{
				{"id": "PRDRWUJ", "type": "service_reference"},
			},
			"teams": []map[string]any{
				{"id": "PQ9K7I8", "type": "team_reference"},
			},
		},
	}
	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(ctx, "POST", "/automation_actions/actions", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	action, ok := resp["action"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'action'")
	}
	if action["id"] != "01DA2MLYN0J5EFC1LKWXUKDDKT" {
		t.Errorf("create id = %q", action["id"])
	}
	if action["action_type"] != "script" {
		t.Errorf("create action_type = %q, want script", action["action_type"])
	}

	// Get by the returned ID.
	raw, err = client.DoRaw(ctx, "GET", "/automation_actions/actions/01DA2MLYN0J5EFC1LKWXUKDDKT", nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotAction, _ := getResp["action"].(map[string]any)
	if gotAction["id"] != "01DA2MLYN0J5EFC1LKWXUKDDKT" {
		t.Errorf("get id = %q", gotAction["id"])
	}
}

func TestAutomationActionsList(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{Method: "GET", Path: "/automation_actions/actions"},
		Response: FixtureResponse{
			Status: 200,
			Body: map[string]any{
				"actions": []any{
					map[string]any{
						"id":          "01DA2MLYN0J5EFC1LKWXUKDDKT",
						"type":        "action",
						"name":        "Restart apache",
						"action_type": "script",
					},
				},
				"limit":       25,
				"next_cursor": nil,
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/automation_actions/actions", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["actions"].([]any); !ok {
		t.Errorf("response missing 'actions' array")
	}
}

func TestAutomationActionsInvoke(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/automation_actions/actions/01DAW70HK24JZORNE0P9C2V1L9/invocations",
		},
		Response: FixtureResponse{
			Status: 201,
			Body: map[string]any{
				"invocation": map[string]any{
					"id":        "01DBYD4A25RCXAXQDC9ZX0678V",
					"type":      "invocation",
					"action_id": "01DAW70HK24JZORNE0P9C2V1L9",
					"state":     "sent",
					"metadata": map[string]any{
						"incident": map[string]any{
							"id":   "Q2LAR4ADCXC8IB",
							"type": "incident_reference",
						},
					},
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	body := map[string]any{
		"invocation": map[string]any{
			"metadata": map[string]any{
				"incident_id": "Q2LAR4ADCXC8IB",
			},
		},
	}
	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(context.Background(), "POST",
		"/automation_actions/actions/01DAW70HK24JZORNE0P9C2V1L9/invocations",
		nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("invoke response JSON: %v", err)
	}
	inv, ok := resp["invocation"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'invocation'")
	}
	if inv["state"] != "sent" {
		t.Errorf("state = %q, want sent", inv["state"])
	}
}

func TestAutomationActionsListInvocations(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{Method: "GET", Path: "/automation_actions/invocations"},
		Response: FixtureResponse{
			Status: 200,
			Body: map[string]any{
				"invocations": []any{
					map[string]any{
						"id":        "01DBYD4A25RCXAXQDC9ZX0678V",
						"type":      "invocation",
						"state":     "completed",
						"action_id": "01DAW70HK24JZORNE0P9C2V1L9",
					},
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/automation_actions/invocations", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["invocations"].([]any); !ok {
		t.Errorf("response missing 'invocations' array")
	}
}

func TestAutomationActionsRunnerCreateAndList(t *testing.T) {
	createResp := map[string]any{
		"runner": map[string]any{
			"id":            "01DA2MLYN0J5EFC1LKWXUKDDKT",
			"type":          "runner",
			"name":          "pdcli test sidecar",
			"description":   "Sidecar runner created by pdcli",
			"runner_type":   "sidecar",
			"status":        "Configured",
			"creation_time": "2026-04-11T12:00:00Z",
			"secret":        "01DAZ9ZJ97OE23JUI6WH9XN7BK",
		},
	}

	fixtures := []Fixture{
		{
			Request:  FixtureRequest{Method: "POST", Path: "/automation_actions/runners"},
			Response: FixtureResponse{Status: 201, Body: createResp},
		},
		{
			Request: FixtureRequest{Method: "GET", Path: "/automation_actions/runners"},
			Response: FixtureResponse{
				Status: 200,
				Body: map[string]any{
					"runners": []any{
						map[string]any{
							"id":          "01DA2MLYN0J5EFC1LKWXUKDDKT",
							"name":        "pdcli test sidecar",
							"type":        "runner",
							"runner_type": "sidecar",
						},
					},
					"limit":       25,
					"next_cursor": nil,
				},
			},
		},
	}

	server := NewFixtureServer(t, fixtures...)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	body := map[string]any{
		"runner": map[string]any{
			"runner_type": "sidecar",
			"name":        "pdcli test sidecar",
			"description": "Sidecar runner created by pdcli",
		},
	}
	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(ctx, "POST", "/automation_actions/runners", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create runner: %v", err)
	}
	var cResp map[string]any
	if err := json.Unmarshal(raw, &cResp); err != nil {
		t.Fatalf("create runner JSON: %v", err)
	}
	runner, _ := cResp["runner"].(map[string]any)
	if runner["runner_type"] != "sidecar" {
		t.Errorf("runner_type = %q, want sidecar", runner["runner_type"])
	}

	raw, err = client.DoRaw(ctx, "GET", "/automation_actions/runners", nil, nil)
	if err != nil {
		t.Fatalf("list runners: %v", err)
	}
	var lResp map[string]any
	if err := json.Unmarshal(raw, &lResp); err != nil {
		t.Fatalf("list runners JSON: %v", err)
	}
	if _, ok := lResp["runners"].([]any); !ok {
		t.Errorf("list response missing 'runners' array")
	}
}

func TestAutomationActionsAssociateService(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/automation_actions/actions/01DA2MLYN0J5EFC1LKWXUKDDKT/services",
		},
		Response: FixtureResponse{
			Status: 201,
			Body: map[string]any{
				"service": map[string]any{
					"id":   "PRDRWUJ",
					"type": "service_reference",
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	body := map[string]any{
		"service": map[string]any{"id": "PRDRWUJ", "type": "service_reference"},
	}
	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(context.Background(), "POST",
		"/automation_actions/actions/01DA2MLYN0J5EFC1LKWXUKDDKT/services",
		nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("associate service: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("associate service JSON: %v", err)
	}
	svc, ok := resp["service"].(map[string]any)
	if !ok || svc["id"] != "PRDRWUJ" {
		t.Errorf("service = %v", resp["service"])
	}
}

func TestAutomationActionsFeatureNotEntitled(t *testing.T) {
	// Real response observed on staging — the account is not entitled to the
	// Automation Actions feature. Verify the client surfaces this as a
	// *pd.APIError with status 402.
	fixture := Fixture{
		Request: FixtureRequest{Method: "GET", Path: "/automation_actions/actions"},
		Response: FixtureResponse{
			Status: 402,
			Body: map[string]any{
				"error": map[string]any{
					"code":    402,
					"message": "The account is not entitled for the requested feature",
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	_, err := client.DoRaw(context.Background(), "GET", "/automation_actions/actions", nil, nil)
	if err == nil {
		t.Fatal("expected error for 402 response")
	}
	apiErr, ok := err.(*pd.APIError)
	if !ok {
		t.Fatalf("expected *pd.APIError, got %T", err)
	}
	if apiErr.StatusCode != 402 {
		t.Errorf("status = %d, want 402", apiErr.StatusCode)
	}
}
