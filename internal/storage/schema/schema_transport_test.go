package schema

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// hx-jcu (design hx-soi, review CHANGE 2): the classifier must be TRANSPORT-ONLY.
// It must match connection/transport failures and must NOT match the server-side
// conditions that isRetryableError also matches (migration lock / read-only /
// no-root-value) — reclassifying those as "unreachable" would recreate the very
// wrong-label class this fix removes.
func TestIsTransportError_TransportOnly(t *testing.T) {
	transport := []error{
		errors.New("invalid connection"),
		errors.New("driver: bad connection"),
		errors.New("read tcp 127.0.0.1:51245->127.0.0.1:3308: i/o timeout"),
		errors.New("dial tcp 127.0.0.1:3308: connect: connection refused"),
		errors.New("read tcp: connection reset by peer"),
		errors.New("write tcp: broken pipe"),
		io.EOF,
		io.ErrUnexpectedEOF,
		// wrapped transport errors must still be detected.
		fmt.Errorf("probing schema_migrations existence: %w", errors.New("invalid connection")),
	}
	for _, err := range transport {
		if !isTransportError(err) {
			t.Errorf("expected transport=true for %v", err)
		}
	}
	nonTransport := []error{
		errors.New("database is read only"),
		errors.New("no root value found"),
		errors.New("migration lock is held by another process"),
		errors.New("Unknown column 'x' in 'field list'"),
		errors.New("schema version mismatch"),
		nil,
	}
	for _, err := range nonTransport {
		if isTransportError(err) {
			t.Errorf("expected transport=false for %v", err)
		}
	}
}

// A transport failure at a schema-check wrapper must be reported as "check did
// not run", never as a schema verdict, and must carry no drift/skew label.
func TestSchemaCheckWrap_TransportSaysNotRun(t *testing.T) {
	for _, label := range []string{"schema skew check", "schema behind-drift check", "schema drift check"} {
		err := schemaCheckWrap(label, errors.New("invalid connection"))
		msg := err.Error()
		if !strings.Contains(msg, "schema check NOT RUN") {
			t.Fatalf("[%s] want 'schema check NOT RUN', got %q", label, msg)
		}
		for _, verdict := range []string{"schema drift", "schema skew", "behind-drift"} {
			if strings.Contains(msg, verdict) {
				t.Fatalf("[%s] transport error must not carry schema label %q: %q", label, verdict, msg)
			}
		}
	}
}

// Negative assertion (hx-soi): a NON-transport error must keep the caller's
// drift/skew label — the fix must not silence the genuine verdict the check
// exists for. (The version-ahead path still returns *SchemaSkewError via
// forwardDriftError, unchanged.)
func TestSchemaCheckWrap_NonTransportKeepsLabel(t *testing.T) {
	for _, label := range []string{"schema skew check", "schema behind-drift check", "schema drift check"} {
		err := schemaCheckWrap(label, errors.New("Unknown column 'x' in 'field list'"))
		if !strings.Contains(err.Error(), label) {
			t.Fatalf("non-transport error must keep label %q, got %q", label, err.Error())
		}
		if strings.Contains(err.Error(), "NOT RUN") {
			t.Fatalf("non-transport error must not say NOT RUN: %q", err.Error())
		}
	}
}

// The transport case is a typed *SchemaCheckNotRunError so the open-path caller
// can identify it and append the server address (hx-soi acceptance: name the
// address). A non-transport error must NOT be typed as NOT-RUN.
func TestSchemaCheckNotRunError_Typed(t *testing.T) {
	err := schemaCheckWrap("schema drift check", errors.New("invalid connection"))
	if !IsSchemaCheckNotRun(err) {
		t.Fatalf("transport error should be a SchemaCheckNotRunError, got %T", err)
	}
	if !IsSchemaCheckNotRun(fmt.Errorf("open: %w", err)) {
		t.Fatalf("wrapped NOT-RUN error should still be detected")
	}
	nonTransport := schemaCheckWrap("schema drift check", errors.New("Unknown column 'x'"))
	if IsSchemaCheckNotRun(nonTransport) {
		t.Fatalf("non-transport error must not be typed as NOT-RUN")
	}
}
