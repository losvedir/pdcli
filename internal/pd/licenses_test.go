package pd_test

import (
	"context"
	"testing"

	"github.com/losvedir/pdcli/internal/pd"
)

func TestLicenses(t *testing.T) {
	if *record {
		RecordFixture(t, "licenses_list", "GET", "/licenses", "", nil)
		RecordFixture(t, "licenses_list_allocations", "GET", "/license_allocations", "", nil)
	}

	listFix := LoadFixture(t, "licenses_list")
	allocFix := LoadFixture(t, "licenses_list_allocations")

	server := NewFixtureServer(t, listFix, allocFix)
	defer server.Close()

	client := pd.NewClient("test-token")
	client.BaseURL = server.URL
	ctx := context.Background()

	raw, err := client.DoRaw(ctx, "GET", "/licenses", nil, nil)
	if err != nil {
		t.Fatalf("list licenses: %v", err)
	}
	if len(raw) == 0 {
		t.Error("list licenses: empty response")
	}

	raw, err = client.DoRaw(ctx, "GET", "/license_allocations", nil, nil)
	if err != nil {
		t.Fatalf("list allocations: %v", err)
	}
	if len(raw) == 0 {
		t.Error("list allocations: empty response")
	}
}
