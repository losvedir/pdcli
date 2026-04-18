# Adding commands for a new tag — field notes

`CLAUDE.md` has the process. This doc captures the non-obvious gotchas and
patterns I've hit while actually doing it. Start there, come here when
something surprises you.

## Before writing code: read the spec carefully

- **Enumerate every path + method tagged with your tag.** `Grep` for the tag
  name in `spec/openapiv3.json` — each hit is either a tag definition or an
  operation. Read each operation's summary, parameters (resolve `$ref`s),
  request body schema, and response shape before planning subcommand names.
- **Look up parameter `$ref`s** (`#/components/parameters/foo`) to learn the
  wire name, `in` (path/query/header), required flag, and enum values. Don't
  guess from the summary.
- **Notice what's missing.** Some resources lack a DELETE (e.g. incident
  types). That changes your test cleanup strategy (disable instead of delete)
  and whether a `delete` subcommand even exists.

## Picking subcommand names

- Default to the leading verb of the summary: "List X" → `list`, "Create an X"
  → `create`, "Test an ability" → `test`.
- For nested resources (e.g. custom fields under incident types), append a
  noun to disambiguate: `create-custom-field`, `list-field-options`. Each
  op still goes under the parent tag's cobra command — don't invent new
  parent commands per nesting level.
- Resist auto-generating from `operationId`. Names like
  `createIncidentTypeCustomFieldFieldOptions` make bad CLI verbs.

## Mapping request bodies to flags

Most of your time goes here. Rules of thumb:

- **Collapse reference wrappers.** `{"id":"X","type":"service_reference"}`
  in the body → `--service-id X`. The CLI fills in `type`.
- **Flatten single-nested objects.**
  `conference_bridge.conference_number` → `--conference-bridge-number`.
- **Hide fixed-value `type` discriminators.** The CLI always sets them.
- **Required body fields → `MarkFlagRequired`.** Optional fields → gate with
  `cmd.Flags().Changed("foo")` so you only send what the user supplied.
- **Array-of-structs / bulk payloads → single JSON flag.** When individual
  flags don't compose well (e.g. `field_options: [{data:{data_type,value}}]`),
  expose one `--field-options '[...]'` flag that takes a raw JSON array.
  `json.Unmarshal` it and embed it in the body. Don't try to invent per-item
  flag syntax.
- **Booleans with explicit false.** `cmd.Flags().GetBool` always returns a
  value, so gate emission on `Flags().Changed(...)` when the API treats
  "absent" differently from "false".

## Query params

- Kebab-case the flag, snake_case the wire name: `service_ids[]` →
  `--service-ids` → `q.Add("service_ids[]", v)` in a loop.
- `include[]` is always a `StringSlice` with an `Add`-loop (not `Set`).
- Only add to `url.Values` when the flag was set — avoid sending empty
  strings that PagerDuty might interpret as a literal filter.

## Writing tests

- **Use fixture IDs, not names.** After create, read the `id` out of the
  recorded response and use it to build subsequent paths. Don't rely on names
  being unique across re-records.
- **Make recording idempotent-ish.** Names created in staging must be unique
  per record run. `fmt.Sprintf("pdcli_foo_%d", time.Now().Unix())` is enough;
  respect the spec's `maxLength`.
- **Respect the API's validation rules when choosing test data.** PagerDuty
  rejects display names with prefixes `PD`, `PagerDuty`, `Default` (Incident
  Types endpoint). Rules like this aren't in the spec parameter docs — you
  find them by failing a record and reading the 400 response. Avoid them in
  test fixtures.
- **Remember to update assertions when you change test data.** A renamed
  `display_name` in the request body needs the same rename in the post-update
  `t.Errorf` check.
- **Fixture server matches method + path only.** If your lifecycle has two
  PUTs to the same URL (e.g. one to update, one to disable as cleanup), only
  one can be replayed from `NewFixtureServer`. Record both (so the live call
  during `-record` actually disables), but only load/replay the one your test
  asserts on.
- **Clean up in staging.** If the resource has DELETE, delete it at the end
  of the record block. If not (incident types), PUT it disabled so it doesn't
  clutter future default-filtered lists.
- **404 test doesn't need recording.** Build a synthetic `Fixture{}` inline
  and assert the error is `*pd.APIError` with `StatusCode == 404`.

## Validation workflow

1. `go build -o pdcli .` after drafting the cobra file — cheap and catches
   flag-name typos.
2. `pdcli <new-tag> --help` and `pdcli <new-tag> <sub> --help` — verifies
   flags render, required flags are marked, examples are readable.
3. `go vet ./... && go build ./...` before recording.
4. `PAGERDUTY_TOKEN=... go test ./internal/pd/ -run TestMyTag -record -v`.
   Expect to re-record once after hitting a validation rule you didn't know
   about.
5. `go test ./internal/pd/ -run TestMyTag` (no token) to confirm replay
   works against the saved fixtures.
6. One live CLI call (`./pdcli <tag> list` etc.) as a last smoke test — the
   CLI wiring is separate from the pd client tests.

## What `.env` and direnv give you

`PAGERDUTY_TOKEN` is loaded by direnv from `.env` automatically in the
project shell. For a one-shot recording run from a different shell:
`set -a; . .env; set +a; go test ...`. The token is staging-only; the
recorder redacts it from saved fixtures.

## Pre-existing failures aren't yours

`go test ./...` currently fails in `TestChangeEvents*` because some fixtures
were never committed. Don't chase those while adding a new tag — scope to
`-run TestYourTag`.
