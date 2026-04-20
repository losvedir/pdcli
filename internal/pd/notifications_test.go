package pd_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestNotifications(t *testing.T) {
	if *record {
		RecordFixture(t, "notifications_list", "GET", "/notifications", "since=2026-01-01T00:00:00Z&until=2026-04-19T00:00:00Z", nil)
	}

	listFix := LoadFixture(t, "notifications_list")

	server := NewFixtureServer(t, listFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	// List.
	raw, err := client.DoRaw(ctx, "GET", "/notifications", nil, nil)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	var listResp map[string]any
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("parse list response: %v", err)
	}
	notifications, _ := listResp["notifications"].([]any)
	if len(notifications) == 0 {
		t.Error("expected at least one notification")
	}

	// 404 test.
	t.Run("not found", func(t *testing.T) {
		notFoundFix := Fixture{
			Request:  FixtureRequest{Method: "GET", Path: "/notifications/NOTEXIST"},
			Response: FixtureResponse{Status: 404, Body: map[string]any{"error": map[string]any{"message": "Not Found", "code": 2100}}},
		}
		s := NewFixtureServer(t, notFoundFix)
		defer s.Close()
		c := pd.NewClient("test-token")
		c.BaseURL = s.URL
		_, err := c.DoRaw(ctx, "GET", "/notifications/NOTEXIST", nil, nil)
		if !strings.Contains(err.Error(), "404") {
			t.Errorf("expected 404 error, got: %v", err)
		}
	})
}
