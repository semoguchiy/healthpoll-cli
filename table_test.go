package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFormatTableAligned(t *testing.T) {
	results := []Result{
		{Name: "api", Status: 200, Latency: 12 * time.Millisecond},
		{Name: "cache", Latency: 4 * time.Millisecond, Err: errors.New("timeout")},
	}
	out := FormatTable(results)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected header plus two rows, got %d lines", len(lines))
	}
	if !strings.HasPrefix(lines[0], "ENDPOINT") {
		t.Fatalf("missing header: %q", lines[0])
	}
	if !strings.Contains(lines[2], "cache") || !strings.Contains(lines[2], "fail") {
		t.Fatalf("unexpected row: %q", lines[2])
	}
}
