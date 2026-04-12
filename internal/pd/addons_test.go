package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

// TestAddonsLifecycle exercises install → get → update → delete using the real
// ID returned by the install step, so recorded fixtures are self-consistent.
func TestAddonsLifecycle(t *testing.T) {
	installBody := map[string]any{
		"addon": map[string]any{
			"type": "full_page_addon",
			"name": "Test Addon from pdcli",
			"src":  "https://example.com/status",
		},
	}
	updateBody := map[string]any{
		"addon": map[string]any{
			"type": "full_page_addon",
			"name": "Updated Addon Name",
			"src":  "https://example.com/updated",
		},
	}

	if *record {
		f := RecordFixture(t, "addons_install", "POST", "/addons", "", installBody)
		resp, _ := f.Response.Body.(map[string]any)
		addon, _ := resp["addon"].(map[string]any)
		id, _ := addon["id"].(string)
		if id == "" {
			t.Fatalf("install response missing addon.id: %v", f.Response.Body)
		}
		RecordFixture(t, "addons_get", "GET", "/addons/"+id, "", nil)
		RecordFixture(t, "addons_update", "PUT", "/addons/"+id, "", updateBody)
		RecordFixture(t, "addons_delete", "DELETE", "/addons/"+id, "", nil)
	}

	installFix := LoadFixture(t, "addons_install")
	getFix := LoadFixture(t, "addons_get")
	updateFix := LoadFixture(t, "addons_update")
	deleteFix := LoadFixture(t, "addons_delete")

	server := NewFixtureServer(t, installFix, getFix, updateFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// Install.
	payload, _ := json.Marshal(installBody)
	raw, err := client.DoRaw(ctx, "POST", "/addons", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	var installResp map[string]any
	if err := json.Unmarshal(raw, &installResp); err != nil {
		t.Fatalf("install response JSON: %v", err)
	}
	addon, ok := installResp["addon"].(map[string]any)
	if !ok {
		t.Fatal("install response missing 'addon' key")
	}
	id, _ := addon["id"].(string)
	if id == "" {
		t.Fatal("install response missing addon.id")
	}
	if addon["name"] != "Test Addon from pdcli" {
		t.Errorf("install name = %q, want %q", addon["name"], "Test Addon from pdcli")
	}
	if addon["type"] != "full_page_addon" {
		t.Errorf("install type = %q, want %q", addon["type"], "full_page_addon")
	}
	if addon["src"] != "https://example.com/status" {
		t.Errorf("install src = %q, want %q", addon["src"], "https://example.com/status")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/addons/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get response JSON: %v", err)
	}
	gotAddon, ok := getResp["addon"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'addon' key")
	}
	if gotAddon["id"] != id {
		t.Errorf("get id = %q, want %q", gotAddon["id"], id)
	}

	// Update.
	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/addons/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update response JSON: %v", err)
	}
	updatedAddon, ok := updateResp["addon"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'addon' key")
	}
	if updatedAddon["name"] != "Updated Addon Name" {
		t.Errorf("update name = %q, want %q", updatedAddon["name"], "Updated Addon Name")
	}
	if updatedAddon["src"] != "https://example.com/updated" {
		t.Errorf("update src = %q, want %q", updatedAddon["src"], "https://example.com/updated")
	}

	// Delete.
	if _, err := client.DoRaw(ctx, "DELETE", "/addons/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestAddonsList(t *testing.T) {
	fixtureName := "addons_list"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/addons", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/addons", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["addons"].([]any); !ok {
		t.Errorf("response missing 'addons' array")
	}
}

func TestAddonsInstallAPIError(t *testing.T) {
	// Simulate a 400 error (e.g. non-HTTPS src). Hand-written fixture — no
	// recording needed.
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/addons",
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

	payload := `{"addon":{"type":"full_page_addon","name":"x","src":"http://insecure.example.com"}}`
	_, err := client.DoRaw(context.Background(), "POST", "/addons", nil, strings.NewReader(payload))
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
