// Package integration contains end-to-end HTTP integration tests for the
// FlowState API.
//
// The real test suite lives in api_integration_test.go and is guarded by the
// `integration` build tag because it needs a real PostgreSQL instance:
//
//	go test -tags=integration ./integration/... -v
//
// Set INTEGRATION_DATABASE_URL to the target database. The suite creates an
// isolated PostgreSQL schema, applies migrations/, runs the tests and drops the
// schema afterwards, so it never touches the default `public` schema.
package integration
