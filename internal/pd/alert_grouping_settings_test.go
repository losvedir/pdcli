package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestAlertGroupingSettingsLifecycle exercises create → get → update → delete
// using the real ID returned from create, so recorded fixtures stay
// self-consistent.
func TestAlertGroupingSettingsLifecycle(t *testing.T) {
	createBody := map[string]any{
		"alert_grouping_setting": map[string]any{
			"type":        "content_based",
			"name":        "pdcli test grouping",
			"description": "Created by pdcli tests",
			"config": map[string]any{
				"aggregate":   "all",
				"fields":      []string{"summary", "component"},
				"time_window": 900,
			},
			"services": []map[string]string{
				{"id": "PPVUD2L"},
			},
		},
	}
	updateBody := map[string]any{
		"alert_grouping_setting": map[string]any{
			"type": "content_based",
			"name": "pdcli test grouping (updated)",
			"config": map[string]any{
				"aggregate":   "any",
				"fields":      []string{"summary"},
				"time_window": 1800,
			},
		},
	}

	if *record {
		f := RecordFixture(t, "alert_grouping_settings_create", "POST", "/alert_grouping_settings", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		setting, _ := resp["alert_grouping_setting"].(map[string]any)
		id, _ := setting["id"].(string)
		if id == "" {
			t.Fatalf("create response missing alert_grouping_setting.id: %v", f.Response.Body)
		}
		RecordFixture(t, "alert_grouping_settings_get", "GET", "/alert_grouping_settings/"+id, "", nil)
		RecordFixture(t, "alert_grouping_settings_update", "PUT", "/alert_grouping_settings/"+id, "", updateBody)
		RecordFixture(t, "alert_grouping_settings_delete", "DELETE", "/alert_grouping_settings/"+id, "", nil)
	}

	createFix := LoadFixture(t, "alert_grouping_settings_create")
	getFix := LoadFixture(t, "alert_grouping_settings_get")
	updateFix := LoadFixture(t, "alert_grouping_settings_update")
	deleteFix := LoadFixture(t, "alert_grouping_settings_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Create.
	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/alert_grouping_settings", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create response JSON: %v", err)
	}
	setting, ok := createResp["alert_grouping_setting"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'alert_grouping_setting' key")
	}
	id, _ := setting["id"].(string)
	if id == "" {
		t.Fatal("create response missing alert_grouping_setting.id")
	}
	if setting["name"] != "pdcli test grouping" {
		t.Errorf("create name = %q, want %q", setting["name"], "pdcli test grouping")
	}
	if setting["type"] != "content_based" {
		t.Errorf("create type = %q, want %q", setting["type"], "content_based")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/alert_grouping_settings/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotSetting, ok := getResp["alert_grouping_setting"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'alert_grouping_setting' key")
	}
	if gotSetting["id"] != id {
		t.Errorf("get id = %q, want %q", gotSetting["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/alert_grouping_settings/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedSetting, ok := updateResp["alert_grouping_setting"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'alert_grouping_setting' key")
	}
	if updatedSetting["name"] != "pdcli test grouping (updated)" {
		t.Errorf("update name = %q, want %q", updatedSetting["name"], "pdcli test grouping (updated)")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/alert_grouping_settings/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestAlertGroupingSettingsList(t *testing.T) {
	fixtureName := "alert_grouping_settings_list"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/alert_grouping_settings", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/alert_grouping_settings", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["alert_grouping_settings"].([]any); !ok {
		t.Errorf("response missing 'alert_grouping_settings' array")
	}
}
