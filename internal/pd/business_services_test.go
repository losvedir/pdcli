package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestBusinessServicesLifecycle exercises create → get → update → list →
// list-subscribers → list-impactors → list-impacts → list-supporting-impacts →
// delete against the real API. The created Business Service is always deleted
// at the end of the recording pass so no state is left behind on staging.
// The account_subscription endpoints aren't covered here because the staging
// token isn't authorized for them (403). They're covered via hand-written
// fixtures in TestBusinessServicesAccountSubscription.
func TestBusinessServicesLifecycle(t *testing.T) {
	createBody := map[string]any{
		"business_service": map[string]any{
			"name":             "pdcli test business service",
			"description":      "Created by pdcli test",
			"point_of_contact": "pdcli-test@example.com",
		},
	}
	updateBody := map[string]any{
		"business_service": map[string]any{
			"name":        "pdcli test business service (updated)",
			"description": "Updated by pdcli test",
		},
	}

	if *record {
		f := RecordFixture(t, "business_services_create", "POST", "/business_services", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		bs, _ := resp["business_service"].(map[string]any)
		id, _ := bs["id"].(string)
		if id == "" {
			t.Fatalf("create response missing business_service.id: %v", f.Response.Body)
		}
		RecordFixture(t, "business_services_get", "GET", "/business_services/"+id, "", nil)
		RecordFixture(t, "business_services_update", "PUT", "/business_services/"+id, "", updateBody)
		RecordFixture(t, "business_services_list", "GET", "/business_services", "", nil)
		RecordFixture(t, "business_services_list_subscribers", "GET", "/business_services/"+id+"/subscribers", "", nil)
		RecordFixture(t, "business_services_list_impactors", "GET", "/business_services/impactors", "ids[]="+id, nil)
		RecordFixture(t, "business_services_list_impacts", "GET", "/business_services/impacts", "", nil)
		RecordFixture(t, "business_services_list_supporting_impacts", "GET", "/business_services/"+id+"/supporting_services/impacts", "", nil)
		RecordFixture(t, "business_services_delete", "DELETE", "/business_services/"+id, "", nil)
	}

	createFix := LoadFixture(t, "business_services_create")
	getFix := LoadFixture(t, "business_services_get")
	updateFix := LoadFixture(t, "business_services_update")
	listFix := LoadFixture(t, "business_services_list")
	listSubsFix := LoadFixture(t, "business_services_list_subscribers")
	impactorsFix := LoadFixture(t, "business_services_list_impactors")
	impactsFix := LoadFixture(t, "business_services_list_impacts")
	supportingFix := LoadFixture(t, "business_services_list_supporting_impacts")
	deleteFix := LoadFixture(t, "business_services_delete")

	server := NewFixtureServer(t,
		createFix, getFix, updateFix, listFix, listSubsFix,
		impactorsFix, impactsFix, supportingFix, deleteFix,
	)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/business_services", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create JSON: %v", err)
	}
	bs, ok := createResp["business_service"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'business_service'")
	}
	id, _ := bs["id"].(string)
	if id == "" {
		t.Fatal("create response missing business_service.id")
	}
	if bs["name"] != "pdcli test business service" {
		t.Errorf("create name = %q", bs["name"])
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/business_services/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get JSON: %v", err)
	}
	gotBS, _ := getResp["business_service"].(map[string]any)
	if gotBS["id"] != id {
		t.Errorf("get id = %q, want %q", gotBS["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/business_services/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updResp map[string]any
	if err := json.Unmarshal(raw, &updResp); err != nil {
		t.Fatalf("update JSON: %v", err)
	}
	updBS, _ := updResp["business_service"].(map[string]any)
	if updBS["name"] != "pdcli test business service (updated)" {
		t.Errorf("update name = %q", updBS["name"])
	}

	// List.
	raw, err = client.DoRaw(ctx, "GET", "/business_services", nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if _, ok := listResp["business_services"].([]any); !ok {
		t.Errorf("list response missing 'business_services' array")
	}

	// List subscribers.
	raw, err = client.DoRaw(ctx, "GET", "/business_services/"+id+"/subscribers", nil, nil)
	if err != nil {
		t.Fatalf("list-subscribers: %v", err)
	}
	var subsResp map[string]any
	if err := json.Unmarshal(raw, &subsResp); err != nil {
		t.Fatalf("list-subscribers JSON: %v", err)
	}

	// List impactors.
	raw, err = client.DoRaw(ctx, "GET", "/business_services/impactors", nil, nil)
	if err != nil {
		t.Fatalf("list-impactors: %v", err)
	}
	var _impactors map[string]any
	_ = json.Unmarshal(raw, &_impactors)

	// List impacts.
	raw, err = client.DoRaw(ctx, "GET", "/business_services/impacts", nil, nil)
	if err != nil {
		t.Fatalf("list-impacts: %v", err)
	}
	var _impacts map[string]any
	_ = json.Unmarshal(raw, &_impacts)

	// List supporting impacts.
	raw, err = client.DoRaw(ctx, "GET", "/business_services/"+id+"/supporting_services/impacts", nil, nil)
	if err != nil {
		t.Fatalf("list-supporting-impacts: %v", err)
	}
	var _sup map[string]any
	_ = json.Unmarshal(raw, &_sup)

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/business_services/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestBusinessServicesGetPriorityThresholds exercises the read-only
// priority_thresholds endpoint. Modifying the account-level threshold is
// covered by hand-written fixtures below to avoid mutating staging state.
func TestBusinessServicesGetPriorityThresholds(t *testing.T) {
	if *record {
		RecordFixture(t, "business_services_get_priority_thresholds", "GET", "/business_services/priority_thresholds", "", nil)
	}

	fixture := LoadFixture(t, "business_services_get_priority_thresholds")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/business_services/priority_thresholds", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
}

// TestBusinessServicesAccountSubscription covers subscribe-account and
// unsubscribe-account with hand-written fixtures because the staging token
// used for recording is not authorized to modify account-level subscriptions
// (the live API returns 403). The goal is to verify the client hits the
// correct paths with the correct methods.
func TestBusinessServicesAccountSubscription(t *testing.T) {
	id := "PBS1234"
	subFixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/business_services/" + id + "/account_subscription",
		},
		Response: FixtureResponse{Status: 204},
	}
	unsubFixture := Fixture{
		Request: FixtureRequest{
			Method: "DELETE",
			Path:   "/business_services/" + id + "/account_subscription",
		},
		Response: FixtureResponse{Status: 204},
	}

	server := NewFixtureServer(t, subFixture, unsubFixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	if _, err := client.DoRaw(ctx, "POST", "/business_services/"+id+"/account_subscription", nil, nil); err != nil {
		t.Fatalf("subscribe-account: %v", err)
	}
	if _, err := client.DoRaw(ctx, "DELETE", "/business_services/"+id+"/account_subscription", nil, nil); err != nil {
		t.Fatalf("unsubscribe-account: %v", err)
	}
}

// TestBusinessServicesAddRemoveSubscribers uses hand-written fixtures because
// it requires real subscriber IDs to record against staging. The goal is to
// verify the request body shape built by cmd/business-services.go.
func TestBusinessServicesAddRemoveSubscribers(t *testing.T) {
	id := "PBS1234"
	addFixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/business_services/" + id + "/subscribers",
		},
		Response: FixtureResponse{
			Status: 200,
			Body: map[string]any{
				"subscriptions": []any{
					map[string]any{
						"subscriber_id":   "PU1234",
						"subscriber_type": "user",
						"result":          "success",
					},
				},
			},
		},
	}
	removeFixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/business_services/" + id + "/unsubscribe",
		},
		Response: FixtureResponse{Status: 204},
	}

	server := NewFixtureServer(t, addFixture, removeFixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Add a user and team subscriber — same shape cmd/business-services.go
	// builds from --user-ids / --team-ids flags.
	addBody := map[string]any{
		"subscribers": []map[string]string{
			{"subscriber_id": "PU1234", "subscriber_type": "user"},
			{"subscriber_id": "PT9999", "subscriber_type": "team"},
		},
	}
	payload, _ := json.Marshal(addBody)
	raw, err := client.DoRaw(ctx, "POST", "/business_services/"+id+"/subscribers", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("add-subscribers: %v", err)
	}
	var addResp map[string]any
	if err := json.Unmarshal(raw, &addResp); err != nil {
		t.Fatalf("add-subscribers JSON: %v", err)
	}
	if _, ok := addResp["subscriptions"].([]any); !ok {
		t.Errorf("add-subscribers response missing 'subscriptions'")
	}

	// Remove the same subscribers.
	removeBody := map[string]any{
		"subscribers": []map[string]string{
			{"subscriber_id": "PU1234", "subscriber_type": "user"},
		},
	}
	payload, _ = json.Marshal(removeBody)
	if _, err := client.DoRaw(ctx, "POST", "/business_services/"+id+"/unsubscribe", nil, strings.NewReader(string(payload))); err != nil {
		t.Fatalf("remove-subscribers: %v", err)
	}
}

// TestBusinessServicesSetAndDeletePriorityThresholds covers the mutating
// priority_thresholds endpoints with hand-written fixtures — recording these
// against staging would mutate account-level state.
func TestBusinessServicesSetAndDeletePriorityThresholds(t *testing.T) {
	setFixture := Fixture{
		Request: FixtureRequest{
			Method: "PUT",
			Path:   "/business_services/priority_thresholds",
		},
		Response: FixtureResponse{
			Status: 200,
			Body: map[string]any{
				"global_threshold": map[string]any{
					"id":    "PRIO123",
					"order": float64(2),
				},
			},
		},
	}
	deleteFixture := Fixture{
		Request: FixtureRequest{
			Method: "DELETE",
			Path:   "/business_services/priority_thresholds",
		},
		Response: FixtureResponse{Status: 204},
	}

	server := NewFixtureServer(t, setFixture, deleteFixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	body := map[string]any{
		"global_threshold": map[string]any{
			"id":    "PRIO123",
			"order": 2,
		},
	}
	payload, _ := json.Marshal(body)
	raw, err := client.DoRaw(ctx, "PUT", "/business_services/priority_thresholds", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("set-priority-thresholds: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("set-priority-thresholds JSON: %v", err)
	}
	gt, ok := resp["global_threshold"].(map[string]any)
	if !ok || gt["id"] != "PRIO123" {
		t.Errorf("global_threshold = %v", resp["global_threshold"])
	}

	if _, err := client.DoRaw(ctx, "DELETE", "/business_services/priority_thresholds", nil, nil); err != nil {
		t.Fatalf("delete-priority-thresholds: %v", err)
	}
}
