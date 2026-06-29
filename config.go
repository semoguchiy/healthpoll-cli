package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Endpoint is a single health check target parsed from the config file.
type Endpoint struct {
	Name    string
	URL     string
	Timeout time.Duration
	Expect  int
}

// ParseConfig reads an INI-style endpoint list from r.
func ParseConfig(r io.Reader) ([]Endpoint, error) {
	scanner := bufio.NewScanner(r)
	endpoints := []Endpoint{}
	var current *Endpoint
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", lineNo)
			}
			endpoints = append(endpoints, Endpoint{Name: name, Timeout: 3 * time.Second, Expect: 200})
			current = &endpoints[len(endpoints)-1]
			continue
		}
		if current == nil {
			return nil, fmt.Errorf("line %d: key outside section", lineNo)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected key=value", lineNo)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "url":
			current.URL = value
		case "timeout":
			d, err := time.ParseDuration(value)
			if err != nil {
				return nil, fmt.Errorf("line %d: bad timeout: %w", lineNo, err)
			}
			current.Timeout = d
		case "expect":
			var code int
			if _, err := fmt.Sscanf(value, "%d", &code); err != nil {
				return nil, fmt.Errorf("line %d: bad expect code", lineNo)
			}
			current.Expect = code
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	for _, ep := range endpoints {
		if ep.URL == "" {
			return nil, fmt.Errorf("endpoint %q has no url", ep.Name)
		}
	}
	return endpoints, nil
}

// LoadConfig opens a config file from disk and parses it.
func LoadConfig(path string) ([]Endpoint, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseConfig(f)
}
