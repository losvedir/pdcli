package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestLogEntries(t *testing.T) {
	var entryID string

	if *record {
		listFix := RecordFixture(t, "log_entries_list", "GET", "/log_entries", "", nil)
		resp, _ := listFix.Response.Body.(map[string]any)
		entries, _ := resp["log_entries"].([]any)
		if len(entries) == 0 {
			t.Fatal("list response has no log entries")
		}
		first, _ := entries[0].(map[string]any)
		entryID, _ = first["id"].(string)
		if entryID == "" {
			t.Fatalf("log entry missing id: %v", first)
		}
		RecordFixture(t, "log_entries_get", "GET", "/log_entries/"+entryID, "", nil)
	}

	listFix := LoadFixture(t, "log_entries_list")
	getFix := LoadFixture(t, "log_entries_get")

	// Extract ID from fixture for replay.
	if entryID == "" {
		resp, _ := listFix.Response.Body.(map[string]any)
		entries, _ := resp["log_entries"].([]any)
		first, _ := entries[0].(map[string]any)
		entryID, _ = first["id"].(string)
	}

	server := NewFixtureServer(t, listFix, getFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// List.
	raw, err := client.DoRaw(ctx, "GET", "/log_entries", nil, nil)
	if err != nil {
		t.Fatalf("list log entries: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("parse list response: %v", err)
	}
	entries, _ := listResp["log_entries"].([]any)
	if len(entries) == 0 {
		t.Error("expected at least one log entry")
	}

	// Get.
	raw, err = client.DoRaw(ctx, "GET", "/log_entries/"+entryID, nil, nil)
	if err != nil {
		t.Fatalf("get log entry: %v", err)
	}
	var getResp map[string]any
	if err := json.Unmarshal(raw, &getResp); err != nil {
		t.Fatalf("parse get response: %v", err)
	}
	entry, _ := getResp["log_entry"].(map[string]any)
	if entry["id"] != entryID {
		t.Errorf("got id %v, want %v", entry["id"], entryID)
	}

	// 404 test.
	t.Run("not found", func(t *testing.T) {
		notFoundFix := Fixture{
			Request:  FixtureRequest{Method: "GET", Path: "/log_entries/NOTEXIST"},
			Response: FixtureResponse{Status: 404, Body: map[string]any{"error": map[string]any{"message": "Not Found", "code": 2100}}},
		}
		s := NewFixtureServer(t, notFoundFix)
		defer s.Close()
		c := pd.NewClient("test-token")
		c.BaseURL = s.URL
		_, err := c.DoRaw(ctx, "GET", "/log_entries/NOTEXIST", nil, nil)
		var apiErr *pd.APIError
		if !strings.Contains(err.Error(), "404") {
			_ = apiErr
			t.Errorf("expected 404 error, got: %v", err)
		}
	})
}
