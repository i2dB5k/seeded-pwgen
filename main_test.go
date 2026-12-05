package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunWritesRequestedLength(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--length", "12", "--seed", "3"}, &out); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	password := strings.TrimSpace(out.String())
	if len(password) != 12 {
		t.Fatalf("password length = %d, want 12", len(password))
	}
}

func TestRunRejectsExtraArguments(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"extra"}, &out); err == nil {
		t.Fatal("extra positional argument should be rejected")
	}
}

func TestRunRejectsUnknownCharset(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--charset", "bogus"}, &out); err == nil {
		t.Fatal("unknown charset should be rejected")
	}
}
