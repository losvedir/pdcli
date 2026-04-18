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

// Incident Types have no DELETE endpoint; lifecycle tests disable the type
// they create (PUT enabled=false) as cleanup so staging doesn't accumulate
// active types from re-recording.

// TestIncidentTypesList verifies the list endpoint returns an incident_types array.
func TestIncidentTypesList(t *testing.T) {
	if *record {
		RecordFixture(t, "incident_types_list", "GET", "/incidents/types", "", nil)
	}

	fixture := LoadFixture(t, "incident_types_list")
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/incidents/types", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["incident_types"].([]any); !ok {
		t.Errorf("response missing 'incident_types' array")
	}
}

// TestIncidentTypesLifecycle exercises create → get → update on an incident
// type, using the id from create for subsequent calls. Cleanup disables the
// type.
func TestIncidentTypesLifecycle(t *testing.T) {
	name := fmt.Sprintf("pdcli_lifecycle_%d", time.Now().Unix())
	createBody := map[string]any{
		"incident_type": map[string]any{
			"name":         name,
			"display_name": "CLI Lifecycle",
			"parent_type":  "incident_default",
		},
	}
	updateBody := map[string]any{
		"incident_type": map[string]any{
			"display_name": "CLI Lifecycle Updated",
			"description":  "Updated description",
		},
	}
	disableBody := map[string]any{
		"incident_type": map[string]any{
			"enabled": false,
		},
	}

	if *record {
		f := RecordFixture(t, "incident_types_create", "POST", "/incidents/types", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		it, _ := resp["incident_type"].(map[string]any)
		id, _ := it["id"].(string)
		if id == "" {
			t.Fatalf("create response missing incident_type.id: %v", f.Response.Body)
		}
		RecordFixture(t, "incident_types_get", "GET", "/incidents/types/"+id, "", nil)
		RecordFixture(t, "incident_types_update", "PUT", "/incidents/types/"+id, "", updateBody)
		// Cleanup: disable the type so it doesn't clutter future staging lists.
		RecordFixture(t, "incident_types_disable", "PUT", "/incidents/types/"+id, "", disableBody)
	}

	createFix := LoadFixture(t, "incident_types_create")
	getFix := LoadFixture(t, "incident_types_get")
	updateFix := LoadFixture(t, "incident_types_update")

	// Replay uses method+path keys, so the two PUT fixtures collide. Only
	// replay the update PUT here — the disable PUT exists solely to keep the
	// recording session clean.
	server := NewFixtureServer(t, createFix, getFix, updateFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/incidents/types", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	it, ok := createResp["incident_type"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'incident_type' key")
	}
	id, _ := it["id"].(string)
	if id == "" {
		t.Fatal("create response missing incident_type.id")
	}
	if _, ok := it["parent"].(map[string]any); !ok {
		t.Errorf("create response missing parent reference")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/types/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotIT, ok := getResp["incident_type"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'incident_type' key")
	}
	if gotIT["id"] != id {
		t.Errorf("get id = %q, want %q", gotIT["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incidents/types/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedIT, ok := updateResp["incident_type"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'incident_type' key")
	}
	if updatedIT["display_name"] != "CLI Lifecycle Updated" {
		t.Errorf("update display_name = %q, want %q", updatedIT["display_name"], "CLI Lifecycle Updated")
	}
	if updatedIT["description"] != "Updated description" {
		t.Errorf("update description = %q, want %q", updatedIT["description"], "Updated description")
	}
}

// TestIncidentTypesCustomFieldLifecycle creates an incident type, then runs
// the custom field lifecycle (create → get → update → list → delete) on it.
// Disables the incident type as cleanup.
func TestIncidentTypesCustomFieldLifecycle(t *testing.T) {
	typeName := fmt.Sprintf("pdcli_cf_type_%d", time.Now().Unix())
	createTypeBody := map[string]any{
		"incident_type": map[string]any{
			"name":         typeName,
			"display_name": "CLI CF Type",
			"parent_type":  "incident_default",
		},
	}
	createFieldBody := map[string]any{
		"field": map[string]any{
			"name":         "environment",
			"display_name": "Environment",
			"data_type":    "string",
			"field_type":   "single_value",
		},
	}
	updateFieldBody := map[string]any{
		"field": map[string]any{
			"display_name": "Environment Updated",
			"description":  "Where the incident happened",
		},
	}
	disableBody := map[string]any{
		"incident_type": map[string]any{
			"enabled": false,
		},
	}

	if *record {
		tf := RecordFixture(t, "incident_types_cf_create_type", "POST", "/incidents/types", "", createTypeBody)
		typeResp, _ := tf.Response.Body.(map[string]any)
		it, _ := typeResp["incident_type"].(map[string]any)
		typeID, _ := it["id"].(string)
		if typeID == "" {
			t.Fatalf("create type response missing id: %v", tf.Response.Body)
		}

		ff := RecordFixture(t, "incident_types_cf_create_field", "POST", "/incidents/types/"+typeID+"/custom_fields", "", createFieldBody)
		fieldResp, _ := ff.Response.Body.(map[string]any)
		field, _ := fieldResp["field"].(map[string]any)
		fieldID, _ := field["id"].(string)
		if fieldID == "" {
			t.Fatalf("create field response missing id: %v", ff.Response.Body)
		}

		RecordFixture(t, "incident_types_cf_get_field", "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, "", nil)
		RecordFixture(t, "incident_types_cf_update_field", "PUT", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, "", updateFieldBody)
		RecordFixture(t, "incident_types_cf_list_fields", "GET", "/incidents/types/"+typeID+"/custom_fields", "", nil)
		RecordFixture(t, "incident_types_cf_delete_field", "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, "", nil)
		// Cleanup: disable the incident type.
		RecordFixture(t, "incident_types_cf_disable_type", "PUT", "/incidents/types/"+typeID, "", disableBody)
	}

	createTypeFix := LoadFixture(t, "incident_types_cf_create_type")
	createFieldFix := LoadFixture(t, "incident_types_cf_create_field")
	getFieldFix := LoadFixture(t, "incident_types_cf_get_field")
	updateFieldFix := LoadFixture(t, "incident_types_cf_update_field")
	listFieldsFix := LoadFixture(t, "incident_types_cf_list_fields")
	deleteFieldFix := LoadFixture(t, "incident_types_cf_delete_field")

	server := NewFixtureServer(t, createTypeFix, createFieldFix, getFieldFix, updateFieldFix, listFieldsFix, deleteFieldFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create type.
	payload, _ := json.Marshal(createTypeBody)
	raw, err := client.DoRaw(ctx, "POST", "/incidents/types", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create type: %v", err)
	}
	var typeCreateResp map[string]any
	if err := json.Unmarshal(raw, &typeCreateResp); err != nil {
		t.Fatalf("create type JSON: %v", err)
	}
	it, ok := typeCreateResp["incident_type"].(map[string]any)
	if !ok {
		t.Fatal("create type missing 'incident_type' key")
	}
	typeID, _ := it["id"].(string)
	if typeID == "" {
		t.Fatal("create type missing incident_type.id")
	}

	// Create field.
	payload, _ = json.Marshal(createFieldBody)
	raw, err = client.DoRaw(ctx, "POST", "/incidents/types/"+typeID+"/custom_fields", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	var fieldCreateResp map[string]any
	if err := json.Unmarshal(raw, &fieldCreateResp); err != nil {
		t.Fatalf("create field JSON: %v", err)
	}
	field, ok := fieldCreateResp["field"].(map[string]any)
	if !ok {
		t.Fatal("create field missing 'field' key")
	}
	fieldID, _ := field["id"].(string)
	if fieldID == "" {
		t.Fatal("create field missing field.id")
	}
	if field["name"] != "environment" {
		t.Errorf("create field name = %q, want %q", field["name"], "environment")
	}

	// Get field.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, nil, nil)
	if err != nil {
		t.Fatalf("get field: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get field JSON: %v", err)
	}
	gotField, ok := getResp["field"].(map[string]any)
	if !ok {
		t.Fatal("get field missing 'field' key")
	}
	if gotField["id"] != fieldID {
		t.Errorf("get field id = %q, want %q", gotField["id"], fieldID)
	}

	// Update field.
	payload, _ = json.Marshal(updateFieldBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update field: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update field JSON: %v", err)
	}
	updated, ok := updateResp["field"].(map[string]any)
	if !ok {
		t.Fatal("update field missing 'field' key")
	}
	if updated["display_name"] != "Environment Updated" {
		t.Errorf("update display_name = %q, want %q", updated["display_name"], "Environment Updated")
	}

	// List fields.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/types/"+typeID+"/custom_fields", nil, nil)
	if err != nil {
		t.Fatalf("list fields: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list fields JSON: %v", err)
	}
	if _, ok := listResp["fields"].([]any); !ok {
		t.Errorf("list response missing 'fields' array")
	}

	// Delete field.
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, nil, nil); err != nil {
		t.Fatalf("delete field: %v", err)
	}
}

// TestIncidentTypesFieldOptionLifecycle creates an incident type + a
// single_value_fixed custom field (required for field options) and exercises
// the field_options endpoints: create → get → list → update → delete.
func TestIncidentTypesFieldOptionLifecycle(t *testing.T) {
	typeName := fmt.Sprintf("pdcli_fo_type_%d", time.Now().Unix())
	createTypeBody := map[string]any{
		"incident_type": map[string]any{
			"name":         typeName,
			"display_name": "CLI FO Type",
			"parent_type":  "incident_default",
		},
	}
	createFieldBody := map[string]any{
		"field": map[string]any{
			"name":         "region",
			"display_name": "Region",
			"data_type":    "string",
			"field_type":   "single_value_fixed",
			"field_options": []any{
				map[string]any{"data": map[string]any{"data_type": "string", "value": "us-east"}},
			},
		},
	}
	createOptionBody := map[string]any{
		"field_option": map[string]any{
			"data": map[string]any{"data_type": "string", "value": "production"},
		},
	}
	updateOptionBody := map[string]any{
		"field_option": map[string]any{
			"data": map[string]any{"data_type": "string", "value": "prod"},
		},
	}
	disableBody := map[string]any{
		"incident_type": map[string]any{
			"enabled": false,
		},
	}

	if *record {
		tf := RecordFixture(t, "incident_types_fo_create_type", "POST", "/incidents/types", "", createTypeBody)
		typeResp, _ := tf.Response.Body.(map[string]any)
		it, _ := typeResp["incident_type"].(map[string]any)
		typeID, _ := it["id"].(string)
		if typeID == "" {
			t.Fatalf("create type response missing id: %v", tf.Response.Body)
		}

		ff := RecordFixture(t, "incident_types_fo_create_field", "POST", "/incidents/types/"+typeID+"/custom_fields", "", createFieldBody)
		fieldResp, _ := ff.Response.Body.(map[string]any)
		field, _ := fieldResp["field"].(map[string]any)
		fieldID, _ := field["id"].(string)
		if fieldID == "" {
			t.Fatalf("create field response missing id: %v", ff.Response.Body)
		}

		of := RecordFixture(t, "incident_types_fo_create_option", "POST", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options", "", createOptionBody)
		optResp, _ := of.Response.Body.(map[string]any)
		opt, _ := optResp["field_option"].(map[string]any)
		optID, _ := opt["id"].(string)
		if optID == "" {
			t.Fatalf("create option response missing id: %v", of.Response.Body)
		}

		RecordFixture(t, "incident_types_fo_get_option", "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, "", nil)
		RecordFixture(t, "incident_types_fo_list_options", "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options", "", nil)
		RecordFixture(t, "incident_types_fo_update_option", "PUT", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, "", updateOptionBody)
		RecordFixture(t, "incident_types_fo_delete_option", "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, "", nil)
		RecordFixture(t, "incident_types_fo_delete_field", "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, "", nil)
		// Cleanup: disable the incident type.
		RecordFixture(t, "incident_types_fo_disable_type", "PUT", "/incidents/types/"+typeID, "", disableBody)
	}

	createTypeFix := LoadFixture(t, "incident_types_fo_create_type")
	createFieldFix := LoadFixture(t, "incident_types_fo_create_field")
	createOptFix := LoadFixture(t, "incident_types_fo_create_option")
	getOptFix := LoadFixture(t, "incident_types_fo_get_option")
	listOptsFix := LoadFixture(t, "incident_types_fo_list_options")
	updateOptFix := LoadFixture(t, "incident_types_fo_update_option")
	deleteOptFix := LoadFixture(t, "incident_types_fo_delete_option")
	deleteFieldFix := LoadFixture(t, "incident_types_fo_delete_field")

	server := NewFixtureServer(t, createTypeFix, createFieldFix, createOptFix, getOptFix, listOptsFix, updateOptFix, deleteOptFix, deleteFieldFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create type.
	payload, _ := json.Marshal(createTypeBody)
	raw, err := client.DoRaw(ctx, "POST", "/incidents/types", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create type: %v", err)
	}
	var typeCreateResp map[string]any
	if err := json.Unmarshal(raw, &typeCreateResp); err != nil {
		t.Fatalf("create type JSON: %v", err)
	}
	typeIT, _ := typeCreateResp["incident_type"].(map[string]any)
	typeID, _ := typeIT["id"].(string)
	if typeID == "" {
		t.Fatal("create type missing id")
	}

	// Create field.
	payload, _ = json.Marshal(createFieldBody)
	raw, err = client.DoRaw(ctx, "POST", "/incidents/types/"+typeID+"/custom_fields", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create field: %v", err)
	}
	var fieldCreateResp map[string]any
	if err := json.Unmarshal(raw, &fieldCreateResp); err != nil {
		t.Fatalf("create field JSON: %v", err)
	}
	field, _ := fieldCreateResp["field"].(map[string]any)
	fieldID, _ := field["id"].(string)
	if fieldID == "" {
		t.Fatal("create field missing id")
	}

	// Create option.
	payload, _ = json.Marshal(createOptionBody)
	raw, err = client.DoRaw(ctx, "POST", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create option: %v", err)
	}
	var optCreateResp map[string]any
	if err := json.Unmarshal(raw, &optCreateResp); err != nil {
		t.Fatalf("create option JSON: %v", err)
	}
	opt, ok := optCreateResp["field_option"].(map[string]any)
	if !ok {
		t.Fatal("create option missing 'field_option' key")
	}
	optID, _ := opt["id"].(string)
	if optID == "" {
		t.Fatal("create option missing id")
	}
	optData, _ := opt["data"].(map[string]any)
	if optData["value"] != "production" {
		t.Errorf("create option value = %q, want %q", optData["value"], "production")
	}

	// Get option.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, nil, nil)
	if err != nil {
		t.Fatalf("get option: %v", err)
	}
	var getOptResp map[string]any
	if err := json.Unmarshal(raw, &getOptResp); err != nil {
		t.Fatalf("get option JSON: %v", err)
	}
	gotOpt, _ := getOptResp["field_option"].(map[string]any)
	if gotOpt["id"] != optID {
		t.Errorf("get option id = %q, want %q", gotOpt["id"], optID)
	}

	// List options.
	raw, err = client.DoRaw(ctx, "GET", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options", nil, nil)
	if err != nil {
		t.Fatalf("list options: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list options JSON: %v", err)
	}
	if _, ok := listResp["field_options"].([]any); !ok {
		t.Errorf("list options missing 'field_options' array")
	}

	// Update option.
	payload, _ = json.Marshal(updateOptionBody)
	raw, err = client.DoRaw(ctx, "PUT", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update option: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update option JSON: %v", err)
	}
	updatedOpt, _ := updateResp["field_option"].(map[string]any)
	updatedData, _ := updatedOpt["data"].(map[string]any)
	if updatedData["value"] != "prod" {
		t.Errorf("update option value = %q, want %q", updatedData["value"], "prod")
	}

	// Delete option, then delete field.
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID+"/field_options/"+optID, nil, nil); err != nil {
		t.Fatalf("delete option: %v", err)
	}
	if _, err := client.DoRaw(ctx, "DELETE", "/incidents/types/"+typeID+"/custom_fields/"+fieldID, nil, nil); err != nil {
		t.Fatalf("delete field: %v", err)
	}
}

// TestIncidentTypesNotFound verifies a 404 surfaces as a *pd.APIError.
func TestIncidentTypesNotFound(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "GET",
			Path:   "/incidents/types/NOTEXIST",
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

	_, err := client.DoRaw(context.Background(), "GET", "/incidents/types/NOTEXIST", nil, nil)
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
