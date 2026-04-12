# TODO

## Record change-events test fixtures

The staging account has no change events yet. Before the tests can be recorded:

1. Create a change event via the V2 Events API (`POST https://events.pd-staging.com/v2/change/enqueue`) using a routing key from a service integration on the staging account.
2. Record all fixtures:
   ```
   PAGERDUTY_TOKEN=... go test ./internal/pd/ -run TestChangeEventsLifecycle -record -v
   PAGERDUTY_TOKEN=... go test ./internal/pd/ -run TestChangeEventsListForService -record -v
   PAGERDUTY_TOKEN=... go test ./internal/pd/ -run TestChangeEventsListForIncident -record -v
   ```
3. Run `go test ./internal/pd/` to verify replay works.

The command file (`cmd/change-events.go`) and test file (`internal/pd/change_events_test.go`) are already written and compile cleanly.

## Record event-orchestrations service tests

The service orchestration endpoints need a known service ID from the staging
account. Once a services command exists (or a service ID is available), record
fixtures for:

- `get-service` / `update-service`
- `get-service-active` / `update-service-active`
- Service cache variable CRUD (`list-service-cache-variables`, `create-service-cache-variable`, `get-service-cache-variable`, `update-service-cache-variable`, `delete-service-cache-variable`)
- Service cache variable data (`get-service-cache-variable-data`, `update-service-cache-variable-data`, `delete-service-cache-variable-data`)
