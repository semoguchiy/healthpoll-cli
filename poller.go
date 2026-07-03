package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Result captures the outcome of one probe.
type Result struct {
	Name    string
	Status  int
	Latency time.Duration
	Err     error
}

// OK reports whether the probe matched its expected status.
func (r Result) OK() bool {
	return r.Err == nil
}

// Poller probes a fixed endpoint list with a shared HTTP client.
type Poller struct {
	Client *http.Client
}

// NewPoller builds a poller using the default transport.
func NewPoller() *Poller {
	return &Poller{Client: &http.Client{}}
}

// Probe performs a single GET against ep and records the latency.
func (p *Poller) Probe(ctx context.Context, ep Endpoint) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.URL, nil)
	if err != nil {
		return Result{Name: ep.Name, Latency: time.Since(start), Err: err}
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return Result{Name: ep.Name, Latency: time.Since(start), Err: err}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	res := Result{Name: ep.Name, Status: resp.StatusCode, Latency: time.Since(start)}
	if resp.StatusCode != ep.Expect {
		res.Err = fmt.Errorf("status %d, want %d", resp.StatusCode, ep.Expect)
	}
	return res
}

// ProbeAll fans out probes concurrently and returns results sorted by name.
func (p *Poller) ProbeAll(ctx context.Context, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	done := make(chan int, len(endpoints))
	for i, ep := range endpoints {
		go func(i int, ep Endpoint) {
			ctx, cancel := context.WithTimeout(ctx, ep.Timeout)
			defer cancel()
			results[i] = p.Probe(ctx, ep)
			done <- i
		}(i, ep)
	}
	for range endpoints {
		<-done
	}
	sort.Slice(results, func(a, b int) bool { return results[a].Name < results[b].Name })
	return results
}

// FormatTable renders results as an aligned status table.
func FormatTable(results []Result) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-16s %-6s %-9s %s\n", "ENDPOINT", "CODE", "LATENCY", "STATE"))
	for _, r := range results {
		code := "-"
		if r.Status != 0 {
			code = fmt.Sprintf("%d", r.Status)
		}
		state := "ok"
		if r.Err != nil {
			state = "fail"
		}
		b.WriteString(fmt.Sprintf("%-16s %-6s %-9s %s\n", r.Name, code, r.Latency.Round(time.Millisecond), state))
	}
	return b.String()
}

// AnyFailed reports whether at least one result failed.
func AnyFailed(results []Result) bool {
	for _, r := range results {
		if r.Err != nil {
			return true
		}
	}
	return false
}
