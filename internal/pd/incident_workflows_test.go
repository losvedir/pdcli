package pd_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestIncidentWorkflowsList verifies the list endpoint returns an
// incident_workflows array.
func TestIncidentWorkflowsList(t *testing.T) {
	if *record {
		RecordFixture(t, "incident_workflows_list", "GET", "/incident_workflows", "", nil)
	}

	fixture := LoadFixture(t, "incident_workflows_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["incident_workflows"].([]any); !ok {
		t.Errorf("response missing 'incident_workflows' array")
	}
}

// TestIncidentWorkflowsLifecycle exercises create → get → update → delete
// on an Incident Workflow.
func TestIncidentWorkflowsLifecycle(t *testing.T) {
	name := fmt.Sprintf("pdcli_wf_%d", time.Now().Unix())
	createBody := map[string]any{
		"incident_workflow": map[string]any{
			"name":        name,
			"description": "CLI lifecycle test workflow",
			"type":        "incident_workflow",
		},
	}
	updateBody := map[string]any{
		"incident_workflow": map[string]any{
			"description": "CLI lifecycle test workflow updated",
		},
	}

	if *record {
		f := RecordFixture(t, "incident_workflows_create", "POST", "/incident_workflows", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		wf, _ := resp["incident_workflow"].(map[string]any)
		id, _ := wf["id"].(string)
		if id == "" {
			t.Fatalf("create response missing incident_workflow.id: %v", f.Response.Body)
		}
		RecordFixture(t, "incident_workflows_get", "GET", "/incident_workflows/"+id, "", nil)
		RecordFixture(t, "incident_workflows_update", "PUT", "/incident_workflows/"+id, "", updateBody)
		RecordFixture(t, "incident_workflows_delete", "DELETE", "/incident_workflows/"+id, "", nil)
	}

	createFix := LoadFixture(t, "incident_workflows_create")
	getFix := LoadFixture(t, "incident_workflows_get")
	updateFix := LoadFixture(t, "incident_workflows_update")
	deleteFix := LoadFixture(t, "incident_workflows_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/incident_workflows", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	wf, ok := createResp["incident_workflow"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'incident_workflow' key")
	}
	id, _ := wf["id"].(string)
	if id == "" {
		t.Fatal("create response missing incident_workflow.id")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/incident_workflows/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotWF, ok := getResp["incident_workflow"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'incident_workflow' key")
	}
	if gotWF["id"] != id {
		t.Errorf("get id = %q, want %q", gotWF["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incident_workflows/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedWF, ok := updateResp["incident_workflow"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'incident_workflow' key")
	}
	if updatedWF["description"] != "CLI lifecycle test workflow updated" {
		t.Errorf("update description = %q, want %q", updatedWF["description"], "CLI lifecycle test workflow updated")
	}

	// Delete.
	_, err = client.DoRaw(ctx, "DELETE", "/incident_workflows/"+id, nil, nil)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestIncidentWorkflowsActionsList verifies list-actions returns an actions array.
func TestIncidentWorkflowsActionsList(t *testing.T) {
	if *record {
		RecordFixture(t, "incident_workflows_actions_list", "GET", "/incident_workflows/actions", "", nil)
	}

	fixture := LoadFixture(t, "incident_workflows_actions_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/actions", nil, nil)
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

// TestIncidentWorkflowsTriggerLifecycle creates a workflow, then exercises
// create-trigger → get-trigger → update-trigger → delete-trigger → delete workflow.
func TestIncidentWorkflowsTriggerLifecycle(t *testing.T) {
	wfName := fmt.Sprintf("pdcli_trigger_wf_%d", time.Now().Unix())
	wfCreateBody := map[string]any{
		"incident_workflow": map[string]any{
			"name": wfName,
			"type": "incident_workflow",
		},
	}

	if *record {
		// Create the backing workflow.
		wfFix := RecordFixture(t, "incident_workflows_trigger_wf_create", "POST", "/incident_workflows", "", wfCreateBody)
		wfResp, _ := wfFix.Response.Body.(map[string]any)
		wfObj, _ := wfResp["incident_workflow"].(map[string]any)
		wfID, _ := wfObj["id"].(string)
		if wfID == "" {
			t.Fatalf("workflow create response missing id: %v", wfFix.Response.Body)
		}

		triggerCreateBody := map[string]any{
			"trigger": map[string]any{
				"trigger_type": "manual",
				"workflow":     map[string]any{"id": wfID},
				"is_subscribed_to_all_services": true,
			},
		}
		tFix := RecordFixture(t, "incident_workflows_trigger_create", "POST", "/incident_workflows/triggers", "", triggerCreateBody)
		tResp, _ := tFix.Response.Body.(map[string]any)
		tObj, _ := tResp["trigger"].(map[string]any)
		tID, _ := tObj["id"].(string)
		if tID == "" {
			t.Fatalf("trigger create response missing id: %v", tFix.Response.Body)
		}

		RecordFixture(t, "incident_workflows_trigger_get", "GET", "/incident_workflows/triggers/"+tID, "", nil)

		triggerUpdateBody := map[string]any{
			"trigger": map[string]any{
				"is_subscribed_to_all_services": true,
			},
		}
		RecordFixture(t, "incident_workflows_trigger_update", "PUT", "/incident_workflows/triggers/"+tID, "", triggerUpdateBody)
		RecordFixture(t, "incident_workflows_trigger_delete", "DELETE", "/incident_workflows/triggers/"+tID, "", nil)
		RecordFixture(t, "incident_workflows_trigger_wf_delete", "DELETE", "/incident_workflows/"+wfID, "", nil)
	}

	wfCreateFix := LoadFixture(t, "incident_workflows_trigger_wf_create")
	triggerCreateFix := LoadFixture(t, "incident_workflows_trigger_create")
	triggerGetFix := LoadFixture(t, "incident_workflows_trigger_get")
	triggerUpdateFix := LoadFixture(t, "incident_workflows_trigger_update")
	triggerDeleteFix := LoadFixture(t, "incident_workflows_trigger_delete")
	wfDeleteFix := LoadFixture(t, "incident_workflows_trigger_wf_delete")

	// POST /incident_workflows and DELETE /incident_workflows/{id} use different
	// paths so they don't collide in the fixture server.
	server := NewFixtureServer(t, wfCreateFix, triggerCreateFix, triggerGetFix, triggerUpdateFix, triggerDeleteFix, wfDeleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create backing workflow.
	wfPayload, _ := json.Marshal(wfCreateBody)
	raw, err := client.DoRaw(ctx, "POST", "/incident_workflows", nil, strings.NewReader(string(wfPayload)))
	if err != nil {
		t.Fatalf("workflow create: %v", err)
	}
	var wfCreateResp map[string]any
	if err := json.Unmarshal(raw, &wfCreateResp); err != nil {
		t.Fatalf("workflow create response JSON: %v", err)
	}
	wfObj, _ := wfCreateResp["incident_workflow"].(map[string]any)
	wfID, _ := wfObj["id"].(string)
	if wfID == "" {
		t.Fatal("workflow create response missing id")
	}

	// Create trigger.
	triggerCreateBody := map[string]any{
		"trigger": map[string]any{
			"trigger_type": "manual",
			"workflow":     map[string]any{"id": wfID},
			"is_subscribed_to_all_services": true,
		},
	}
	tPayload, _ := json.Marshal(triggerCreateBody)
	raw, err = client.DoRaw(ctx, "POST", "/incident_workflows/triggers", nil, strings.NewReader(string(tPayload)))
	if err != nil {
		t.Fatalf("trigger create: %v", err)
	}
	var tCreateResp map[string]any
	if err := json.Unmarshal(raw, &tCreateResp); err != nil {
		t.Fatalf("trigger create response JSON: %v", err)
	}
	tObj, ok := tCreateResp["trigger"].(map[string]any)
	if !ok {
		t.Fatal("trigger create response missing 'trigger' key")
	}
	tID, _ := tObj["id"].(string)
	if tID == "" {
		t.Fatal("trigger create response missing id")
	}

	// Get trigger.
	raw, err = client.DoRaw(ctx, "GET", "/incident_workflows/triggers/"+tID, nil, nil)
	if err != nil {
		t.Fatalf("trigger get: %v", err)
	}
	var tGetResp map[string]any
	if err := json.Unmarshal(raw, &tGetResp); err != nil {
		t.Fatalf("trigger get response JSON: %v", err)
	}
	if _, ok := tGetResp["trigger"].(map[string]any); !ok {
		t.Fatal("trigger get response missing 'trigger' key")
	}

	// Update trigger.
	tUpdateBody := map[string]any{
		"trigger": map[string]any{
			"is_subscribed_to_all_services": true,
		},
	}
	tUpdatePayload, _ := json.Marshal(tUpdateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incident_workflows/triggers/"+tID, nil, strings.NewReader(string(tUpdatePayload)))
	if err != nil {
		t.Fatalf("trigger update: %v", err)
	}
	var tUpdateResp map[string]any
	if err := json.Unmarshal(raw, &tUpdateResp); err != nil {
		t.Fatalf("trigger update response JSON: %v", err)
	}
	if _, ok := tUpdateResp["trigger"].(map[string]any); !ok {
		t.Fatal("trigger update response missing 'trigger' key")
	}

	// Delete trigger.
	_, err = client.DoRaw(ctx, "DELETE", "/incident_workflows/triggers/"+tID, nil, nil)
	if err != nil {
		t.Fatalf("trigger delete: %v", err)
	}

	// Delete backing workflow.
	_, err = client.DoRaw(ctx, "DELETE", "/incident_workflows/"+wfID, nil, nil)
	if err != nil {
		t.Fatalf("workflow delete: %v", err)
	}
}

// TestIncidentWorkflowsGetNotFound verifies that a 404 response is returned
// as a *pd.APIError without any fixture recording needed.
func TestIncidentWorkflowsGetNotFound(t *testing.T) {
	fix := Fixture{
		Request:  FixtureRequest{Method: "GET", Path: "/incident_workflows/DOESNOTEXIST"},
		Response: FixtureResponse{Status: 404, Body: map[string]any{"error": map[string]any{"message": "Not Found", "code": 2100}}},
	}
	server := NewFixtureServer(t, fix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	_, err := client.DoRaw(context.Background(), "GET", "/incident_workflows/DOESNOTEXIST", nil, nil)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
	apiErr, ok := err.(*pd.APIError)
	if !ok {
		t.Fatalf("expected *pd.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("status code = %d, want 404", apiErr.StatusCode)
	}
}
