package main

import (
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	opts := Options{Length: 24, Seed: 9460116, Charset: "default"}
	first, err := Generate(opts)
	if err != nil {
		t.Fatalf("first generation failed: %v", err)
	}
	second, err := Generate(opts)
	if err != nil {
		t.Fatalf("second generation failed: %v", err)
	}
	if first != second {
		t.Fatalf("same seed produced different output: %q vs %q", first, second)
	}
	if len(first) != opts.Length {
		t.Fatalf("length = %d, want %d", len(first), opts.Length)
	}
}

func TestGenerateUsesSelectedCharset(t *testing.T) {
	charset, err := Charset("digits")
	if err != nil {
		t.Fatalf("charset lookup failed: %v", err)
	}
	password, err := Generate(Options{Length: 64, Seed: 7, Charset: "digits"})
	if err != nil {
		t.Fatalf("generation failed: %v", err)
	}
	for _, r := range password {
		if !strings.ContainsRune(charset, r) {
			t.Fatalf("character %q is outside the digits preset", r)
		}
	}
}

func TestGenerateRejectsBadLength(t *testing.T) {
	for _, length := range []int{0, 129} {
		if _, err := Generate(Options{Length: length, Seed: 1, Charset: "default"}); err == nil {
			t.Fatalf("length %d should be rejected", length)
		}
	}
}

func TestCharsetRejectsUnknownPreset(t *testing.T) {
	if _, err := Charset("bogus"); err == nil {
		t.Fatal("unknown preset should be rejected")
	}
}

func TestPresetsSorted(t *testing.T) {
	got := Presets()
	want := []string{"alnum", "alpha", "default", "digits"}
	if len(got) != len(want) {
		t.Fatalf("preset count = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("preset %d = %q, want %q", i, got[i], want[i])
		}
	}
}
