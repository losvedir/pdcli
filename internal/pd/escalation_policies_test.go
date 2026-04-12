package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestEscalationPoliciesLifecycle exercises create → get → update → delete
// using the real ID returned by the create step, so fixtures are self-consistent.
func TestEscalationPoliciesLifecycle(t *testing.T) {
	createBody := map[string]any{
		"escalation_policy": map[string]any{
			"type": "escalation_policy",
			"name": "pdcli test policy",
			"escalation_rules": []any{
				map[string]any{
					"escalation_delay_in_minutes": 30,
					"targets": []any{
						map[string]any{"id": "PGWQHXP", "type": "user_reference"},
					},
				},
			},
			"num_loops":   0,
			"description": "Created by pdcli test suite",
		},
	}
	updateBody := map[string]any{
		"escalation_policy": map[string]any{
			"type": "escalation_policy",
			"name": "pdcli test policy (updated)",
			"escalation_rules": []any{
				map[string]any{
					"escalation_delay_in_minutes": 60,
					"targets": []any{
						map[string]any{"id": "PGWQHXP", "type": "user_reference"},
					},
				},
			},
			"num_loops":   1,
			"description": "Updated by pdcli test suite",
		},
	}

	if *record {
		f := RecordFixture(t, "ep_create", "POST", "/escalation_policies", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		ep, _ := resp["escalation_policy"].(map[string]any)
		id, _ := ep["id"].(string)
		if id == "" {
			t.Fatalf("create response missing escalation_policy.id: %v", f.Response.Body)
		}
		RecordFixture(t, "ep_get", "GET", "/escalation_policies/"+id, "", nil)
		RecordFixture(t, "ep_update", "PUT", "/escalation_policies/"+id, "", updateBody)
		// Audit records must be recorded before delete while the policy still exists.
		RecordFixture(t, "ep_audit_records", "GET", "/escalation_policies/"+id+"/audit/records", "", nil)
		RecordFixture(t, "ep_delete", "DELETE", "/escalation_policies/"+id, "", nil)
	}

	createFix := LoadFixture(t, "ep_create")
	getFix := LoadFixture(t, "ep_get")
	updateFix := LoadFixture(t, "ep_update")
	deleteFix := LoadFixture(t, "ep_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/escalation_policies", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	ep, ok := createResp["escalation_policy"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'escalation_policy' key")
	}
	id, _ := ep["id"].(string)
	if id == "" {
		t.Fatal("create response missing escalation_policy.id")
	}
	if ep["name"] != "pdcli test policy" {
		t.Errorf("create name = %q, want %q", ep["name"], "pdcli test policy")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/escalation_policies/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotEP, ok := getResp["escalation_policy"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'escalation_policy' key")
	}
	if gotEP["id"] != id {
		t.Errorf("get id = %q, want %q", gotEP["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/escalation_policies/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedEP, ok := updateResp["escalation_policy"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'escalation_policy' key")
	}
	if updatedEP["name"] != "pdcli test policy (updated)" {
		t.Errorf("update name = %q, want %q", updatedEP["name"], "pdcli test policy (updated)")
	}
	if updatedEP["num_loops"] != float64(1) {
		t.Errorf("update num_loops = %v, want 1", updatedEP["num_loops"])
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/escalation_policies/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestEscalationPoliciesList verifies the list endpoint returns an array.
func TestEscalationPoliciesList(t *testing.T) {
	if *record {
		RecordFixture(t, "ep_list", "GET", "/escalation_policies", "", nil)
	}

	fixture := LoadFixture(t, "ep_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/escalation_policies", nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("list response JSON: %v", err)
	}
	if _, ok := resp["escalation_policies"].([]any); !ok {
		t.Errorf("response missing 'escalation_policies' array")
	}
}

// TestEscalationPoliciesAuditRecords verifies the audit records endpoint.
// The fixture is recorded during TestEscalationPoliciesLifecycle (before delete).
func TestEscalationPoliciesAuditRecords(t *testing.T) {
	auditFix := LoadFixture(t, "ep_audit_records")
	server := NewFixtureServer(t, auditFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	// Use the path recorded in the fixture — it contains the real policy ID.
	raw, err := client.DoRaw(context.Background(), "GET", auditFix.Request.Path, nil, nil)
	if err != nil {
		t.Fatalf("audit records: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("audit records response JSON: %v", err)
	}
	if _, ok := resp["records"].([]any); !ok {
		t.Errorf("response missing 'records' array")
	}
}

// TestEscalationPoliciesCreateError verifies that a 400 response is surfaced
// as a *pd.APIError. Hand-written fixture — no recording needed.
func TestEscalationPoliciesCreateError(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/escalation_policies",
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

	payload := `{"escalation_policy":{"type":"escalation_policy","name":"","escalation_rules":[]}}`
	_, err := client.DoRaw(context.Background(), "POST", "/escalation_policies", nil, strings.NewReader(payload))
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
