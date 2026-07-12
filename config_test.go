package main

import (
	"strings"
	"testing"
	"time"
)

func TestParseConfigDefaults(t *testing.T) {
	src := "[api]\nurl = http://127.0.0.1:8080/healthz\n\n[web]\nurl = http://127.0.0.1:9000/ready\nexpect = 204\n"
	eps, err := ParseConfig(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(eps) != 2 {
		t.Fatalf("got %d endpoints", len(eps))
	}
	if eps[0].Timeout != 3*time.Second || eps[0].Expect != 200 {
		t.Fatalf("defaults not applied: %+v", eps[0])
	}
	if eps[1].Expect != 204 {
		t.Fatalf("expect override lost: %+v", eps[1])
	}
}

func TestParseConfigErrors(t *testing.T) {
	cases := map[string]string{
		"key outside section": "url = /health\n",
		"missing url":         "[api]\nexpect = 200\n",
		"bad timeout":         "[api]\nurl = /h\ntimeout = soon\n",
		"unknown key":         "[api]\nurl = /h\nretries = 3\n",
	}
	for name, src := range cases {
		if _, err := ParseConfig(strings.NewReader(src)); err == nil {
			t.Fatalf("%s: expected error", name)
		}
	}
}
