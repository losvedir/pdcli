package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestEventOrchestrationsLifecycle exercises create → get → update → delete
// for an Event Orchestration, plus list, and sub-resource operations that depend
// on having a live orchestration (integrations, global, router, unrouted,
// enablements, global cache variables).
func TestEventOrchestrationsLifecycle(t *testing.T) {
	createBody := map[string]any{
		"orchestration": map[string]any{
			"name":        "pdcli test orchestration",
			"description": "Created by pdcli test suite",
		},
	}
	updateBody := map[string]any{
		"orchestration": map[string]any{
			"name":        "pdcli test orchestration (updated)",
			"description": "Updated by pdcli test suite",
		},
	}

	if *record {
		// List.
		RecordFixture(t, "eo_list", "GET", "/event_orchestrations", "", nil)

		// Create.
		f := RecordFixture(t, "eo_create", "POST", "/event_orchestrations", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		orch, _ := resp["orchestration"].(map[string]any)
		id, _ := orch["id"].(string)
		if id == "" {
			t.Fatalf("create response missing orchestration.id: %v", f.Response.Body)
		}

		// Get.
		RecordFixture(t, "eo_get", "GET", "/event_orchestrations/"+id, "", nil)

		// Update.
		RecordFixture(t, "eo_update", "PUT", "/event_orchestrations/"+id, "", updateBody)

		// Global orchestration.
		RecordFixture(t, "eo_get_global", "GET", "/event_orchestrations/"+id+"/global", "", nil)

		// Router.
		RecordFixture(t, "eo_get_router", "GET", "/event_orchestrations/"+id+"/router", "", nil)

		// Unrouted.
		RecordFixture(t, "eo_get_unrouted", "GET", "/event_orchestrations/"+id+"/unrouted", "", nil)

		// Enablements.
		RecordFixture(t, "eo_list_enablements", "GET", "/event_orchestrations/"+id+"/enablements", "", nil)

		// Integrations: create → list → get → update → delete.
		intBody := map[string]any{
			"integration": map[string]any{"label": "pdcli test integration"},
		}
		intF := RecordFixture(t, "eo_create_integration", "POST", "/event_orchestrations/"+id+"/integrations", "", intBody)
		intResp, _ := intF.Response.Body.(map[string]any)
		integ, _ := intResp["integration"].(map[string]any)
		intID, _ := integ["id"].(string)
		if intID == "" {
			t.Fatalf("create integration response missing integration.id: %v", intF.Response.Body)
		}

		RecordFixture(t, "eo_list_integrations", "GET", "/event_orchestrations/"+id+"/integrations", "", nil)
		RecordFixture(t, "eo_get_integration", "GET", "/event_orchestrations/"+id+"/integrations/"+intID, "", nil)

		intUpdateBody := map[string]any{
			"integration": map[string]any{"label": "pdcli test integration (updated)"},
		}
		RecordFixture(t, "eo_update_integration", "PUT", "/event_orchestrations/"+id+"/integrations/"+intID, "", intUpdateBody)
		RecordFixture(t, "eo_delete_integration", "DELETE", "/event_orchestrations/"+id+"/integrations/"+intID, "", nil)

		// Global cache variables: create → list → get → update → delete.
		cvBody := map[string]any{
			"cache_variable": map[string]any{
				"name": "pdcli_test_cv",
				"configuration": map[string]any{
					"type":        "recent_value",
					"source":      "event.summary",
					"regex":       ".*",
					"ttl_seconds": 60,
				},
			},
		}
		cvF := RecordFixture(t, "eo_create_cache_variable", "POST", "/event_orchestrations/"+id+"/cache_variables", "", cvBody)
		cvResp, _ := cvF.Response.Body.(map[string]any)
		cv, _ := cvResp["cache_variable"].(map[string]any)
		cvID, _ := cv["id"].(string)
		if cvID == "" {
			t.Fatalf("create cache variable response missing cache_variable.id: %v", cvF.Response.Body)
		}

		RecordFixture(t, "eo_list_cache_variables", "GET", "/event_orchestrations/"+id+"/cache_variables", "", nil)
		RecordFixture(t, "eo_get_cache_variable", "GET", "/event_orchestrations/"+id+"/cache_variables/"+cvID, "", nil)

		cvUpdateBody := map[string]any{
			"cache_variable": map[string]any{
				"name": "pdcli_test_cv_updated",
				"configuration": map[string]any{
					"type":        "recent_value",
					"source":      "event.summary",
					"regex":       ".*",
					"ttl_seconds": 120,
				},
			},
		}
		RecordFixture(t, "eo_update_cache_variable", "PUT", "/event_orchestrations/"+id+"/cache_variables/"+cvID, "", cvUpdateBody)
		RecordFixture(t, "eo_delete_cache_variable", "DELETE", "/event_orchestrations/"+id+"/cache_variables/"+cvID, "", nil)

		// Delete orchestration (cleanup).
		RecordFixture(t, "eo_delete", "DELETE", "/event_orchestrations/"+id, "", nil)
	}

	// Replay tests.
	createFix := LoadFixture(t, "eo_create")
	getFix := LoadFixture(t, "eo_get")
	updateFix := LoadFixture(t, "eo_update")
	deleteFix := LoadFixture(t, "eo_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/event_orchestrations", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	orch, ok := createResp["orchestration"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'orchestration' key")
	}
	id, _ := orch["id"].(string)
	if id == "" {
		t.Fatal("create response missing orchestration.id")
	}
	if orch["name"] != "pdcli test orchestration" {
		t.Errorf("create name = %q, want %q", orch["name"], "pdcli test orchestration")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/event_orchestrations/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotOrch, ok := getResp["orchestration"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'orchestration' key")
	}
	if gotOrch["id"] != id {
		t.Errorf("get id = %q, want %q", gotOrch["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/event_orchestrations/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedOrch, ok := updateResp["orchestration"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'orchestration' key")
	}
	if updatedOrch["name"] != "pdcli test orchestration (updated)" {
		t.Errorf("update name = %q, want %q", updatedOrch["name"], "pdcli test orchestration (updated)")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/event_orchestrations/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestEventOrchestrationsList verifies the list endpoint.
func TestEventOrchestrationsList(t *testing.T) {
	fixture := LoadFixture(t, "eo_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/event_orchestrations", nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("list response JSON: %v", err)
	}
	if _, ok := resp["orchestrations"].([]any); !ok {
		t.Error("response missing 'orchestrations' array")
	}
}

// TestEventOrchestrationsGlobal verifies the get-global endpoint.
func TestEventOrchestrationsGlobal(t *testing.T) {
	fixture := LoadFixture(t, "eo_get_global")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("get-global: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("get-global response JSON: %v", err)
	}
	if _, ok := resp["orchestration_path"].(map[string]any); !ok {
		t.Error("response missing 'orchestration_path' key")
	}
}

// TestEventOrchestrationsRouter verifies the get-router endpoint.
func TestEventOrchestrationsRouter(t *testing.T) {
	fixture := LoadFixture(t, "eo_get_router")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("get-router: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("get-router response JSON: %v", err)
	}
	if _, ok := resp["orchestration_path"].(map[string]any); !ok {
		t.Error("response missing 'orchestration_path' key")
	}
}

// TestEventOrchestrationsUnrouted verifies the get-unrouted endpoint.
func TestEventOrchestrationsUnrouted(t *testing.T) {
	fixture := LoadFixture(t, "eo_get_unrouted")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("get-unrouted: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("get-unrouted response JSON: %v", err)
	}
	if _, ok := resp["orchestration_path"].(map[string]any); !ok {
		t.Error("response missing 'orchestration_path' key")
	}
}

// TestEventOrchestrationsEnablements verifies the list-enablements endpoint.
func TestEventOrchestrationsEnablements(t *testing.T) {
	fixture := LoadFixture(t, "eo_list_enablements")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", fixture.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("list-enablements: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("list-enablements response JSON: %v", err)
	}
	// Response should have enablements array.
	if _, ok := resp["enablements"].([]any); !ok {
		t.Error("response missing 'enablements' array")
	}
}

// TestEventOrchestrationsIntegrations exercises integration create → list → get → update → delete.
func TestEventOrchestrationsIntegrations(t *testing.T) {
	createFix := LoadFixture(t, "eo_create_integration")
	listFix := LoadFixture(t, "eo_list_integrations")
	getFix := LoadFixture(t, "eo_get_integration")
	updateFix := LoadFixture(t, "eo_update_integration")
	deleteFix := LoadFixture(t, "eo_delete_integration")

	server := NewFixtureServer(t, createFix, listFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create integration.
	intBody := map[string]any{
		"integration": map[string]any{"label": "pdcli test integration"},
	}
	payload, _ := json.Marshal(intBody)
	raw, err := client.DoRaw(ctx, "POST", createFix.Request.Path, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create integration: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create integration response JSON: %v", err)
	}
	integ, ok := createResp["integration"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'integration' key")
	}
	intID, _ := integ["id"].(string)
	if intID == "" {
		t.Fatal("create response missing integration.id")
	}
	if integ["label"] != "pdcli test integration" {
		t.Errorf("create label = %q, want %q", integ["label"], "pdcli test integration")
	}

	// List.
	raw, err = client.DoRaw(ctx, "GET", listFix.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("list integrations: %v", err)
	}
	var listResp map[string]any
	json.Unmarshal(raw, &listResp)
	if _, ok := listResp["integrations"].([]any); !ok {
		t.Error("list response missing 'integrations' array")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", getFix.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("get integration: %v", err)
	}
	var getResp map[string]any
	json.Unmarshal(raw, &getResp)
	gotInt, ok := getResp["integration"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'integration' key")
	}
	if gotInt["id"] != intID {
		t.Errorf("get id = %q, want %q", gotInt["id"], intID)
	}

	// Update.
	updatePayload, _ := json.Marshal(map[string]any{
		"integration": map[string]any{"label": "pdcli test integration (updated)"},
	})
	raw, err = client.DoRaw(ctx, "PUT", updateFix.Request.Path, nil, strings.NewReader(string(updatePayload)))
	if err != nil {
		t.Fatalf("update integration: %v", err)
	}
	var updateResp map[string]any
	json.Unmarshal(raw, &updateResp)
	updInt, ok := updateResp["integration"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'integration' key")
	}
	if updInt["label"] != "pdcli test integration (updated)" {
		t.Errorf("update label = %q, want %q", updInt["label"], "pdcli test integration (updated)")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", deleteFix.Request.Path, nil, nil); err != nil {
		t.Fatalf("delete integration: %v", err)
	}
}

// TestEventOrchestrationsCacheVariables exercises cache variable create → list → get → update → delete.
func TestEventOrchestrationsCacheVariables(t *testing.T) {
	createFix := LoadFixture(t, "eo_create_cache_variable")
	listFix := LoadFixture(t, "eo_list_cache_variables")
	getFix := LoadFixture(t, "eo_get_cache_variable")
	updateFix := LoadFixture(t, "eo_update_cache_variable")
	deleteFix := LoadFixture(t, "eo_delete_cache_variable")

	server := NewFixtureServer(t, createFix, listFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	cvBody := map[string]any{
		"cache_variable": map[string]any{
			"name": "pdcli_test_cv",
			"configuration": map[string]any{
				"type":        "recent_value",
				"source":      "event.summary",
				"regex":       ".*",
				"ttl_seconds": 60,
			},
		},
	}
	payload, _ := json.Marshal(cvBody)
	raw, err := client.DoRaw(ctx, "POST", createFix.Request.Path, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create cache variable: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create cache variable response JSON: %v", err)
	}
	cv, ok := createResp["cache_variable"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'cache_variable' key")
	}
	cvID, _ := cv["id"].(string)
	if cvID == "" {
		t.Fatal("create response missing cache_variable.id")
	}

	// List.
	raw, err = client.DoRaw(ctx, "GET", listFix.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("list cache variables: %v", err)
	}
	var listResp map[string]any
	json.Unmarshal(raw, &listResp)
	if _, ok := listResp["cache_variables"].([]any); !ok {
		t.Error("list response missing 'cache_variables' array")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", getFix.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("get cache variable: %v", err)
	}
	var getResp map[string]any
	json.Unmarshal(raw, &getResp)
	gotCV, ok := getResp["cache_variable"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'cache_variable' key")
	}
	if gotCV["id"] != cvID {
		t.Errorf("get id = %q, want %q", gotCV["id"], cvID)
	}

	// Update.
	updatePayload, _ := json.Marshal(map[string]any{
		"cache_variable": map[string]any{
			"name": "pdcli_test_cv_updated",
			"configuration": map[string]any{
				"type":        "recent_value",
				"source":      "event.summary",
				"regex":       ".*",
				"ttl_seconds": 120,
			},
		},
	})
	raw, err = client.DoRaw(ctx, "PUT", updateFix.Request.Path, nil, strings.NewReader(string(updatePayload)))
	if err != nil {
		t.Fatalf("update cache variable: %v", err)
	}
	var updateResp map[string]any
	json.Unmarshal(raw, &updateResp)
	updCV, ok := updateResp["cache_variable"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'cache_variable' key")
	}
	if updCV["name"] != "pdcli_test_cv_updated" {
		t.Errorf("update name = %q, want %q", updCV["name"], "pdcli_test_cv_updated")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", deleteFix.Request.Path, nil, nil); err != nil {
		t.Fatalf("delete cache variable: %v", err)
	}
}
