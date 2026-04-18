package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestIncidentCustomFieldsLifecycle exercises create → get → update → delete
// using the real ID returned by the create step.
func TestIncidentCustomFieldsLifecycle(t *testing.T) {
	createBody := map[string]any{
		"field": map[string]any{
			"data_type":    "string",
			"name":         "environment",
			"display_name": "Environment",
			"field_type":   "single_value",
		},
	}
	updateBody := map[string]any{
		"field": map[string]any{
			"display_name": "New Display Name",
			"description":  "Updated description",
		},
	}

	if *record {
		f := RecordFixture(t, "incident_custom_fields_create", "POST", "/incidents/custom_fields", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		field, _ := resp["field"].(map[string]any)
		id, _ := field["id"].(string)
		if id == "" {
			t.Fatalf("create response missing field.id: %v", f.Response.Body)
		}
		RecordFixture(t, "incident_custom_fields_get", "GET", "/incidents/custom_fields/"+id, "", nil)
		RecordFixture(t, "incident_custom_fields_update", "PUT", "/incidents/custom_fields/"+id, "", updateBody)
		RecordFixture(t, "incident_custom_fields_delete", "DELETE", "/incidents/custom_fields/"+id, "", nil)
	}

	createFix := LoadFixture(t, "incident_custom_fields_create")
	getFix := LoadFixture(t, "incident_custom_fields_get")
	updateFix := LoadFixture(t, "incident_custom_fields_update")
	deleteFix := LoadFixture(t, "incident_custom_fields_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/incidents/custom_fields", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	field, ok := createResp["field"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'field' key")
	}
	id, _ := field["id"].(string)
	if id == "" {
		t.Fatal("create response missing field.id")
	}
	if field["name"] != "environment" {
		t.Errorf("create name = %q, want %q", field["name"], "environment")
	}
	if field["display_name"] != "Environment" {
		t.Errorf("create display_name = %q, want %q", field["display_name"], "Environment")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/custom_fields/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotField, ok := getResp["field"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'field' key")
	}
	if gotField["id"] != id {
		t.Errorf("get id = %q, want %q", gotField["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incidents/custom_fields/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedField, ok := updateResp["field"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'field' key")
	}
	if updatedField["display_name"] != "New Display Name" {
		t.Errorf("update display_name = %q, want %q", updatedField["display_name"], "New Display Name")
	}
	if updatedField["description"] != "Updated description" {
		t.Errorf("update description = %q, want %q", updatedField["description"], "Updated description")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/custom_fields/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestIncidentCustomFieldsList verifies the list endpoint returns a fields array.
func TestIncidentCustomFieldsList(t *testing.T) {
	if *record {
		RecordFixture(t, "incident_custom_fields_list", "GET", "/incidents/custom_fields", "", nil)
	}

	fixture := LoadFixture(t, "incident_custom_fields_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/incidents/custom_fields", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["fields"].([]any); !ok {
		t.Errorf("response missing 'fields' array")
	}
}

// TestIncidentCustomFieldsFieldOptionLifecycle exercises create-option →
// list-options → update-option → delete-option. It first creates a
// single_value_fixed field (required for field options), runs the options
// lifecycle, then deletes the field.
func TestIncidentCustomFieldsFieldOptionLifecycle(t *testing.T) {
	createFieldBody := map[string]any{
		"field": map[string]any{
			"data_type":    "string",
			"name":         "region",
			"display_name": "Region",
			"field_type":   "single_value_fixed",
			"field_options": []any{
				map[string]any{"data": map[string]any{"data_type": "string", "value": "us-east"}},
			},
		},
	}
	createOptionBody := map[string]any{
		"field_option": map[string]any{
			"data": map[string]any{
				"data_type": "string",
				"value":     "production",
			},
		},
	}
	updateOptionBody := map[string]any{
		"field_option": map[string]any{
			"data": map[string]any{
				"data_type": "string",
				"value":     "prod",
			},
		},
	}

	if *record {
		// Create a single_value_fixed field to host the options.
		ff := RecordFixture(t, "incident_custom_fields_options_create_field", "POST", "/incidents/custom_fields", "", createFieldBody)
		fieldResp, _ := ff.Response.Body.(map[string]any)
		field, _ := fieldResp["field"].(map[string]any)
		fieldID, _ := field["id"].(string)
		if fieldID == "" {
			t.Fatalf("create field response missing field.id: %v", ff.Response.Body)
		}

		f := RecordFixture(t, "incident_custom_fields_create_option", "POST", "/incidents/custom_fields/"+fieldID+"/field_options", "", createOptionBody)
		resp, _ := f.Response.Body.(map[string]any)
		opt, _ := resp["field_option"].(map[string]any)
		optID, _ := opt["id"].(string)
		if optID == "" {
			t.Fatalf("create option response missing field_option.id: %v", f.Response.Body)
		}
		RecordFixture(t, "incident_custom_fields_list_options", "GET", "/incidents/custom_fields/"+fieldID+"/field_options", "", nil)
		RecordFixture(t, "incident_custom_fields_update_option", "PUT", "/incidents/custom_fields/"+fieldID+"/field_options/"+optID, "", updateOptionBody)
		RecordFixture(t, "incident_custom_fields_delete_option", "DELETE", "/incidents/custom_fields/"+fieldID+"/field_options/"+optID, "", nil)
		RecordFixture(t, "incident_custom_fields_options_delete_field", "DELETE", "/incidents/custom_fields/"+fieldID, "", nil)
	}

	createFieldFix := LoadFixture(t, "incident_custom_fields_options_create_field")
	createFix := LoadFixture(t, "incident_custom_fields_create_option")
	listFix := LoadFixture(t, "incident_custom_fields_list_options")
	updateFix := LoadFixture(t, "incident_custom_fields_update_option")
	deleteFix := LoadFixture(t, "incident_custom_fields_delete_option")
	deleteFieldFix := LoadFixture(t, "incident_custom_fields_options_delete_field")

	server := NewFixtureServer(t, createFieldFix, createFix, listFix, updateFix, deleteFix, deleteFieldFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create field.
	payload, _ := json.Marshal(createFieldBody)
	raw, err := client.DoRaw(ctx, "POST", "/incidents/custom_fields", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	var fieldCreateResp map[string]any
	if err := json.Unmarshal(raw, &fieldCreateResp); err != nil {
		t.Fatalf("create field response JSON: %v", err)
	}
	field, ok := fieldCreateResp["field"].(map[string]any)
	if !ok {
		t.Fatal("create field response missing 'field' key")
	}
	fieldID, _ := field["id"].(string)
	if fieldID == "" {
		t.Fatal("create field response missing field.id")
	}

	// Create option.
	payload, _ = json.Marshal(createOptionBody)
	raw, err = client.DoRaw(ctx, "POST", "/incidents/custom_fields/"+fieldID+"/field_options", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create option: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create option response JSON: %v", err)
	}
	opt, ok := createResp["field_option"].(map[string]any)
	if !ok {
		t.Fatal("create option response missing 'field_option' key")
	}
	optID, _ := opt["id"].(string)
	if optID == "" {
		t.Fatal("create option response missing field_option.id")
	}
	optData, _ := opt["data"].(map[string]any)
	if optData["value"] != "production" {
		t.Errorf("create option value = %q, want %q", optData["value"], "production")
	}

	// List options.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/custom_fields/"+fieldID+"/field_options", nil, nil)
	if err != nil {
		t.Fatalf("list options: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list options response JSON: %v", err)
	}
	if _, ok := listResp["field_options"].([]any); !ok {
		t.Errorf("list options response missing 'field_options' array")
	}

	// Update option.
	payload, _ = json.Marshal(updateOptionBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incidents/custom_fields/"+fieldID+"/field_options/"+optID, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update option: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update option response JSON: %v", err)
	}
	updatedOpt, ok := updateResp["field_option"].(map[string]any)
	if !ok {
		t.Fatal("update option response missing 'field_option' key")
	}
	updatedData, _ := updatedOpt["data"].(map[string]any)
	if updatedData["value"] != "prod" {
		t.Errorf("update option value = %q, want %q", updatedData["value"], "prod")
	}

	// Delete option.
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/custom_fields/"+fieldID+"/field_options/"+optID, nil, nil); err != nil {
		t.Fatalf("delete option: %v", err)
	}

	// Delete field.
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/custom_fields/"+fieldID, nil, nil); err != nil {
		t.Fatalf("delete field: %v", err)
	}
}

// TestIncidentCustomFieldsNotFound verifies that a 404 surfaces as a *pd.APIError.
func TestIncidentCustomFieldsNotFound(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "GET",
			Path:   "/incidents/custom_fields/NOTEXIST",
		},
		Response: FixtureResponse{
			Status: 404,
			Body: map[string]any{
				"error": map[string]any{
					"message": "Not Found",
					"code":    2100,
				},
			},
		},
	}

	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	_, err := client.DoRaw(context.Background(), "GET", "/incidents/custom_fields/NOTEXIST", nil, nil)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	apiErr, ok := err.(*pd.APIError)
	if !ok {
		t.Fatalf("expected *pd.APIError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("status = %d, want 404", apiErr.StatusCode)
	}
}
