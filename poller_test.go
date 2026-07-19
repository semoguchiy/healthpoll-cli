package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbeAllAndFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/down") {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	eps := []Endpoint{
		{Name: "up", URL: srv.URL + "/up", Timeout: time.Second, Expect: 200},
		{Name: "down", URL: srv.URL + "/down", Timeout: time.Second, Expect: 200},
	}
	results := NewPoller().ProbeAll(context.Background(), eps)
	if len(results) != 2 {
		t.Fatalf("got %d results", len(results))
	}
	if results[0].Name != "down" || results[0].OK() {
		t.Fatalf("down endpoint should fail first: %+v", results[0])
	}
	if !results[1].OK() {
		t.Fatalf("up endpoint should pass: %+v", results[1])
	}
	if !AnyFailed(results) {
		t.Fatal("expected AnyFailed true")
	}
	table := FormatTable(results)
	if !strings.Contains(table, "ENDPOINT") || !strings.Contains(table, "fail") {
		t.Fatalf("unexpected table:\n%s", table)
	}
}

func TestProbeTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
	}))
	defer srv.Close()

	eps := []Endpoint{{Name: "slow", URL: srv.URL, Timeout: 10 * time.Millisecond, Expect: 200}}
	results := NewPoller().ProbeAll(context.Background(), eps)
	if results[0].OK() {
		t.Fatal("expected timeout failure")
	}
}
