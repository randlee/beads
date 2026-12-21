package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// captureStderrForIDTest runs fn with os.Stderr replaced by a pipe and returns
// everything written to it. Used to assert hx-9hx id delivery is on stderr.
func captureStderrForIDTest(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	done := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	_ = w.Close()
	os.Stderr = old
	return <-done
}

// hx-9hx: the created id must be delivered on stderr as a marked line, so a
// closed/broken stdout cannot lose it and callers that treat stderr as failure
// do not mistake a bare id for a diagnostic (design hx-soi, review CHANGE 1).
func TestEmitCreatedID_MarkedLineOnStderr(t *testing.T) {
	out := captureStderrForIDTest(t, func() { emitCreatedID("hx-abc") })
	if !strings.Contains(out, "bd-created-id: hx-abc") {
		t.Fatalf("expected marked id line 'bd-created-id: hx-abc' on stderr, got %q", out)
	}
}

// The marked line must be greppable and carry exactly the id (no extra tokens
// on the line that would break `grep -o 'bd-created-id: .*'` extraction).
func TestEmitCreatedID_LineIsExactlyTheMarkedID(t *testing.T) {
	out := captureStderrForIDTest(t, func() { emitCreatedID("pbm-123") })
	line := strings.TrimSpace(out)
	if line != "bd-created-id: pbm-123" {
		t.Fatalf("expected exactly 'bd-created-id: pbm-123', got %q", line)
	}
}
