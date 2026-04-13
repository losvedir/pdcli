package pd_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func recordExtensionPrereqs(t *testing.T) (string, string) {
	t.Helper()

	client := pd.NewClient(requireRecordToken(t))
	ctx := context.Background()

	raw, err := client.DoRaw(ctx, "GET", "/services", nil, nil)
	if err != nil {
		t.Fatalf("list services for recording: %v", err)
	}
	var servicesResp map[string]any
	if err := json.Unmarshal(raw, &servicesResp); err != nil {
		t.Fatalf("decode services response: %v", err)
	}
	services, _ := servicesResp["services"].([]any)
	if len(services) == 0 {
		t.Fatal("recording extensions fixtures requires at least one staging service")
	}
	service, _ := services[0].(map[string]any)
	serviceID, _ := service["id"].(string)
	if serviceID == "" {
		t.Fatal("first service response missing id")
	}

	raw, err = client.DoRaw(ctx, "GET", "/extension_schemas", nil, nil)
	if err != nil {
		t.Fatalf("list extension schemas for recording: %v", err)
	}
	var schemasResp map[string]any
	if err := json.Unmarshal(raw, &schemasResp); err != nil {
		t.Fatalf("decode extension_schemas response: %v", err)
	}
	schemas, _ := schemasResp["extension_schemas"].([]any)
	if len(schemas) == 0 {
		t.Fatal("recording extensions fixtures requires at least one staging extension schema")
	}
	schema, _ := schemas[0].(map[string]any)
	schemaID, _ := schema["id"].(string)
	if schemaID == "" {
		t.Fatal("first extension schema response missing id")
	}

	return serviceID, schemaID
}

func requireRecordToken(t *testing.T) string {
	t.Helper()
	token := strings.TrimSpace(os.Getenv("PAGERDUTY_TOKEN"))
	if token == "" {
		t.Fatal("PAGERDUTY_TOKEN must be set when recording")
	}
	return token
}

func TestExtensionsLifecycle(t *testing.T) {
	createBody := map[string]any{
		"extension": map[string]any{
			"type":         "extension",
			"endpoint_url": "https://example.com/receive_a_pagerduty_webhook",
			"name":         "pdcli test extension",
			"config": map[string]any{
				"headers": []map[string]string{
					{
						"name":  "Authorization",
						"value": "Token token=super_secret_token_value",
					},
				},
			},
		},
	}
	updateBody := map[string]any{
		"extension": map[string]any{
			"type":         "extension",
			"endpoint_url": "https://example.com/updated_webhook",
			"name":         "pdcli test extension updated",
			"config": map[string]any{
				"headers": []map[string]string{
					{
						"name":  "Authorization",
						"value": "Token token=updated_secret",
					},
				},
			},
		},
	}

	if *record {
		serviceID, schemaID := recordExtensionPrereqs(t)

		createBody["extension"].(map[string]any)["extension_schema"] = map[string]any{
			"id":   schemaID,
			"type": "extension_schema_reference",
		}
		createBody["extension"].(map[string]any)["extension_objects"] = []map[string]string{
			{
				"id":   serviceID,
				"type": "service_reference",
			},
		}
		updateBody["extension"].(map[string]any)["extension_schema"] = map[string]any{
			"id":   schemaID,
			"type": "extension_schema_reference",
		}
		updateBody["extension"].(map[string]any)["extension_objects"] = []map[string]string{
			{
				"id":   serviceID,
				"type": "service_reference",
			},
		}

		f := RecordFixture(t, "extensions_create", "POST", "/extensions", "", createBody)
		resp, _ := f.Response.Body.(map[string]any)
		ext, _ := resp["extension"].(map[string]any)
		id, _ := ext["id"].(string)
		if id == "" {
			t.Fatalf("create response missing extension.id: %v", f.Response.Body)
		}
		RecordFixture(t, "extensions_get", "GET", "/extensions/"+id, "", nil)
		RecordFixture(t, "extensions_update", "PUT", "/extensions/"+id, "", updateBody)
		RecordFixture(t, "extensions_list", "GET", "/extensions", "", nil)
		RecordFixture(t, "extensions_enable", "POST", "/extensions/"+id+"/enable", "", nil)
		RecordFixture(t, "extensions_delete", "DELETE", "/extensions/"+id, "", nil)
	}

	createFix := LoadFixture(t, "extensions_create")
	getFix := LoadFixture(t, "extensions_get")
	updateFix := LoadFixture(t, "extensions_update")
	listFix := LoadFixture(t, "extensions_list")
	enableFix := LoadFixture(t, "extensions_enable")
	deleteFix := LoadFixture(t, "extensions_delete")

	server := NewFixtureServer(t, createFix, getFix, updateFix, listFix, enableFix, deleteFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	payload, _ := json.Marshal(createBody)
	raw, err := client.DoRaw(ctx, "POST", "/extensions", nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var createResp map[string]any
	if err := json.Unmarshal(raw, &createResp); err != nil {
		t.Fatalf("create JSON: %v", err)
	}
	created, ok := createResp["extension"].(map[string]any)
	if !ok {
		t.Fatal("create response missing 'extension'")
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatal("create response missing extension.id")
	}

	raw, err = client.DoRaw(ctx, "GET", "/extensions/"+id, nil, nil)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("get JSON: %v", err)
	}
	got, ok := getResp["extension"].(map[string]any)
	if !ok {
		t.Fatal("get response missing 'extension'")
	}
	if got["id"] != id {
		t.Errorf("get id = %v, want %q", got["id"], id)
	}

	payload, _ = json.Marshal(updateBody)
	raw, err = client.DoRaw(ctx, "PUT", "/extensions/"+id, nil, strings.NewReader(string(payload)))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var updateResp map[string]any
	if err := json.Unmarshal(raw, &updateResp); err != nil {
		t.Fatalf("update JSON: %v", err)
	}
	updated, ok := updateResp["extension"].(map[string]any)
	if !ok {
		t.Fatal("update response missing 'extension'")
	}
	if updated["name"] != "pdcli test extension updated" {
		t.Errorf("update name = %q, want %q", updated["name"], "pdcli test extension updated")
	}

	raw, err = client.DoRaw(ctx, "GET", "/extensions", nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if _, ok := listResp["extensions"].([]any); !ok {
		t.Errorf("list response missing 'extensions' array")
	}

	raw, err = client.DoRaw(ctx, "POST", "/extensions/"+id+"/enable", nil, nil)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	var enableResp map[string]any
	if err := json.Unmarshal(raw, &enableResp); err != nil {
		t.Fatalf("enable JSON: %v", err)
	}
	enabled, ok := enableResp["extension"].(map[string]any)
	if !ok {
		t.Fatal("enable response missing 'extension'")
	}
	if enabled["id"] != id {
		t.Errorf("enable id = %v, want %q", enabled["id"], id)
	}

	if _, err := client.DoRaw(ctx, "DELETE", "/extensions/"+id, nil, nil); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestExtensionsCreateAPIError(t *testing.T) {
	fixture := Fixture{
		Request: FixtureRequest{
			Method: "POST",
			Path:   "/extensions",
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

	payload := `{"extension":{"type":"extension","name":"x","extension_schema":{"id":"PJFWPEP","type":"extension_schema_reference"},"extension_objects":[{"id":"PIJ90N7","type":"service_reference"}],"config":"bad"}}`
	_, err := client.DoRaw(context.Background(), "POST", "/extensions", nil, strings.NewReader(payload))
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
