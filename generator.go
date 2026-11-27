package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

const (
	minPasswordLength = 1
	maxPasswordLength = 128
)

var charsetPresets = map[string]string{
	"default": "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789!@#$%^&*",
	"alnum":   "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
	"alpha":   "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"digits":  "0123456789",
}

// Options controls a single password generation request.
type Options struct {
	Length  int
	Seed    int64
	Charset string
}

// Charset returns the character set for a named preset. An empty name selects
// the default preset.
func Charset(name string) (string, error) {
	if name == "" {
		name = "default"
	}
	charset, ok := charsetPresets[name]
	if !ok {
		return "", fmt.Errorf("unknown charset %q", name)
	}
	return charset, nil
}

// Generate returns a password of the requested length using a local random
// source seeded with opts.Seed.
func Generate(opts Options) (string, error) {
	if opts.Length < minPasswordLength || opts.Length > maxPasswordLength {
		return "", fmt.Errorf("length must be between %d and %d", minPasswordLength, maxPasswordLength)
	}
	charset, err := Charset(opts.Charset)
	if err != nil {
		return "", err
	}
	rng := rand.New(rand.NewSource(opts.Seed))
	var builder strings.Builder
	builder.Grow(opts.Length)
	for i := 0; i < opts.Length; i++ {
		builder.WriteByte(charset[rng.Intn(len(charset))])
	}
	return builder.String(), nil
}

// Presets returns the supported charset preset names in sorted order.
func Presets() []string {
	names := make([]string, 0, len(charsetPresets))
	for name := range charsetPresets {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
