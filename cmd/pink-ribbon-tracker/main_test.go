package main

import (
	"bytes"
	"testing"
	"time"
)

func TestParseOptionsDefaults(t *testing.T) {
	parsed, err := parseOptions(&bytes.Buffer{}, nil)
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}

	if len(parsed.windows) != 2 {
		t.Fatalf("no --window must mean the two default windows, got %v", parsed.windows)
	}

	if parsed.windows[0].String() != "19:00-21:00" || parsed.windows[1].String() != "01:00-03:00" {
		t.Fatalf("unexpected default windows %v", parsed.windows)
	}

	if parsed.seat != "seat0" || parsed.fast != 1400 || parsed.hold != 600*time.Millisecond ||
		parsed.calm != 400*time.Millisecond {
		t.Fatalf("unexpected defaults %+v", parsed)
	}
}

func TestParseOptionsCustom(t *testing.T) {
	parsed, err := parseOptions(&bytes.Buffer{}, []string{
		"--fast", "900", "--hold", "1.5s", "--calm", "250ms", "--disarm", "700",
		"--window", "17:00-18:00", "-window", "03:30-04:00", "-v", "-seat", "seat1",
	})
	if err != nil {
		t.Fatalf("custom: %v", err)
	}

	if parsed.fast != 900 || parsed.hold != 1500*time.Millisecond || parsed.calm != 250*time.Millisecond ||
		parsed.disarm != 700 {
		t.Fatalf("custom values not applied: %+v", parsed)
	}

	if len(parsed.windows) != 2 || parsed.windows[0].String() != "17:00-18:00" ||
		parsed.windows[1].String() != "03:30-04:00" {
		t.Fatalf("windows not applied: %v", parsed.windows)
	}

	if !parsed.verbose || parsed.seat != "seat1" {
		t.Fatalf("verbose or seat not applied: %+v", parsed)
	}
}

func TestParseOptionsRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"--window", "25:00-26:00"},
		{"--hold", "soon"},
		{"--fast", "quick"},
		{"--no-such-flag"},
	} {
		if _, err := parseOptions(&bytes.Buffer{}, args); err == nil {
			t.Errorf("%v must be refused", args)
		}
	}
}
