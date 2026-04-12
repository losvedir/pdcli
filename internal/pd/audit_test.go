package pd_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestAuditList(t *testing.T) {
	fixtureName := "audit_list"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/audit/records", "", nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/audit/records", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["records"].([]any); !ok {
		t.Errorf("response missing 'records' array")
	}
}

func TestAuditListFiltered(t *testing.T) {
	fixtureName := "audit_list_filtered"
	query := "limit=5&root_resource_types%5B%5D=users"

	if *record {
		RecordFixture(t, fixtureName, "GET", "/audit/records", query, nil)
	}

	fixture := LoadFixture(t, fixtureName)
	server := NewFixtureServer(t, fixture)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL

	raw, err := client.DoRaw(context.Background(), "GET", "/audit/records", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]any
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("bad response JSON: %v", err)
	}
	if _, ok := resp["records"].([]any); !ok {
		t.Errorf("response missing 'records' array")
	}
}
