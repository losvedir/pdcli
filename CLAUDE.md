# pdcli

A CLI tool for the PagerDuty API, written in Go.

## Project structure

```
main.go                         Entry point
cmd/
  root.go                       Root cobra command, requireToken()
  <tag>.go                      One file per PagerDuty API tag (see below)
internal/pd/
  client.go                     HTTP client (auth, DoRaw)
  recorder_test.go              Test infrastructure (record/replay fixtures)
  <tag>_test.go                 Tests per tag, using recorded fixtures
  testdata/                     Recorded API fixtures (JSON)
spec/
  openapiv3.json                PagerDuty OpenAPI v3 spec (reference copy)
```

## Adding a new resource (tag)

Each PagerDuty API tag gets one file: `cmd/<kebab-name>.go`. The tag name is
kebab-cased for the subcommand (e.g. "Alert Grouping Settings" →
`alert-grouping-settings`).

### Process

1. **Look up the tag in the spec.** Find all paths/methods tagged with it in
   `spec/openapiv3.json`. Note each operation's method, path, summary,
   parameters, and request body schema.

2. **Create `cmd/<tag>.go`.** Define a parent command with `Use` = kebab tag
   name, `Short` = one-line tag description, `Long` = fuller description.

3. **Add one subcommand per operation.** Name it from the leading verb of the
   summary (e.g. "List incidents" → `list`, "Create an incident" → `create`,
   "Test an ability" → `test`). Use judgment — override when the summary verb
   is awkward.

4. **Map parameters to flags.** This is the main design work:
   - **Path params** → positional args. Name them in `Use` (e.g. `get <id>`).
   - **Query params** → string/bool/stringSlice flags. Kebab-case the flag
     name (`service_ids[]` → `--service-ids`).
   - **Request body fields** → flags that are more ergonomic than raw JSON.
     Collapse reference wrappers: `{"id": "X", "type": "service_reference"}`
     becomes `--service-id X`. Flatten nested objects:
     `conference_bridge.conference_number` → `--conference-bridge-number`.
     Hide fixed-value `type` fields — the CLI fills those in.
   - **Bulk/array operations** (manage, manage-alerts, update-custom-field-values)
     use `--body` flag or stdin since per-item flags don't make sense. Auto-wrap
     bare JSON arrays in the expected key.
   - Use `MarkFlagRequired` for required fields.

5. **Write help text.** Include:
   - `Long` description with OAuth scope requirement
   - Concrete `Examples` showing real usage
   - No redundant operations list (cobra's Available Commands handles that)

6. **Register** the subcommands in `init()` and add the parent to `rootCmd`.

### Do not invent API details

Never guess endpoint paths, query param names, or response shapes from memory.
Always consult the spec. Response JSON is passed through raw — we don't define
Go types for responses.

## API client

`internal/pd/client.go` has one main method:

```go
func (c *Client) DoRaw(ctx, method, path string, query url.Values, body io.Reader) ([]byte, error)
```

It handles auth headers, Content-Type, and returns raw response bytes.
Non-2xx responses return `*pd.APIError`.

Currently pointing at `api.pd-staging.com` (staging environment).

## Testing

Tests use a record/replay approach with real API fixtures.

### Recording fixtures

```
PAGERDUTY_TOKEN=... go test ./internal/pd/ -run TestName -record -v
```

This hits the real API, saves request/response pairs to
`internal/pd/testdata/<name>.json`, and redacts the auth token.

### Running tests (replay)

```
go test ./internal/pd/
```

No API key needed — tests replay from saved fixtures via `httptest.Server`.

### Writing a test

```go
func TestSomething(t *testing.T) {
    reqBody := map[string]any{...}

    if *record {
        RecordFixture(t, "fixture_name", "POST", "/path", "", reqBody)
    }

    fixture := LoadFixture(t, "fixture_name")
    server := NewFixtureServer(t, fixture)
    defer server.Close()

    client := pd.NewClient("test-token")
    client.BaseURL = server.URL

    // make request, assert on response
}
```

Recording tests should clean up after themselves (e.g. resolve incidents they
create).

## Build

```
go build -o pdcli .
```

## Auth

Set `PAGERDUTY_TOKEN` environment variable. The `.env` file is loaded by direnv.
