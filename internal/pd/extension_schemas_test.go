package pd_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestExtensionSchemasList(t *testing.T) {
	fixtureName := "extension_schemas_list"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/extension_schemas", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/extension_schemas", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["extension_schemas"].([]any); !ok {
		t.Errorf("response missing 'extension_schemas' array")
	}
}

func TestExtensionSchemasGet(t *testing.T) {
	fixtureName := "extension_schemas_get"
	id := "PVW3TPM"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/extension_schemas/"+id, "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/extension_schemas/"+id, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	schema, ok := resp["extension_schema"].(map[string]any)
	if !ok {
		t.Fatalf("response missing 'extension_schema' object")
	}
	if schema["id"] != id {
		t.Errorf("expected id %q, got %v", id, schema["id"])
	}
}
