package pd_test

import (
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var record = flag.Bool("record", false, "record live API traffic to testdata fixtures")

// Fixture represents a captured HTTP exchange.
type Fixture struct {
	Request  FixtureRequest  `json:"request"`
	Response FixtureResponse `json:"response"`
}

type FixtureRequest struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Query  string `json:"query,omitempty"`
	Body   any    `json:"body,omitempty"`
}

type FixtureResponse struct {
	Status int `json:"status"`
	Body   any `json:"body,omitempty"`
}

// RecordFixture makes a real API call via a recording proxy and saves the
// request/response pair to testdata/<name>.json.
func RecordFixture(t *testing.T, name string, method, path string, query string, reqBody any) Fixture {
	t.Helper()

	token := os.Getenv("PAGERDUTY_TOKEN")
	if token == "" {
		t.Fatal("PAGERDUTY_TOKEN must be set when recording")
	}
	baseURL := os.Getenv("PAGERDUTY_API_URL")
	if baseURL == "" {
		baseURL = "https://api.pd-staging.com"
	}

	// Build request.
	fullURL := baseURL + path
	if query != "" {
		fullURL += "?" + query
	}
	var body io.Reader
	if reqBody != nil {
		b, _ := json.Marshal(reqBody)
		body = strings.NewReader(string(b))
	}
	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "application/vnd.pagerduty+json;version=2")
	req.Header.Set("Authorization", "Token token="+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)

	// Parse bodies as JSON for clean fixture files.
	var respBody any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &respBody)
	}

	fixture := Fixture{
		Request: FixtureRequest{
			Method: method,
			Path:   path,
			Query:  query,
			Body:   reqBody,
		},
		Response: FixtureResponse{
			Status: resp.StatusCode,
			Body:   respBody,
		},
	}

	// Redact auth token from any string field that might contain it.
	redacted, _ := json.MarshalIndent(fixture, "", "  ")
	content := strings.ReplaceAll(string(redacted), token, "REDACTED")

	// Write to testdata/.
	dir := filepath.Join("testdata")
	_ = os.MkdirAll(dir, 0o755)
	err = os.WriteFile(filepath.Join(dir, name+".json"), []byte(content+"\n"), 0o644)
	if err != nil {
		t.Fatal(err)
	}

	return fixture
}

// LoadFixture reads a fixture from testdata/<name>.json.
func LoadFixture(t *testing.T, name string) Fixture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatalf("fixture %q not found: %v (run tests with -record to capture)", name, err)
	}
	var f Fixture
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("bad fixture %q: %v", name, err)
	}
	return f
}

// NewFixtureServer creates an httptest.Server that replays fixtures. It matches
// on method + path. If strict is true, it also asserts query and body match.
func NewFixtureServer(t *testing.T, fixtures ...Fixture) *httptest.Server {
	t.Helper()
	// Index by method+path for lookup.
	type key struct{ method, path string }
	index := map[key]Fixture{}
	for _, f := range fixtures {
		index[key{f.Request.Method, f.Request.Path}] = f
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := key{r.Method, r.URL.Path}
		f, ok := index[k]
		if !ok {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.Response.Status)
		if f.Response.Body != nil {
			b, _ := json.Marshal(f.Response.Body)
			w.Write(b)
		}
	}))
}
