package main

import (
	"bytes"
	"encoding/base32"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func run_args(t *testing.T, args ...string) (string, error) {

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	err := run(args, &stdout, &stderr)

	if err != nil {
		return "", err
	}

	return strings.TrimSuffix(stdout.String(), "\n"), nil
}

func TestDefaults(t *testing.T) {
	s, err := run_args(t)
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	if len(s) != 32 {
		t.Fatalf("Unexpected default length: %d", len(s))
	}
}

func TestLength(t *testing.T) {
	s, err := run_args(t, "-length", "10", "-ascii")
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	if len(s) != 10 {
		t.Fatalf("Unexpected length: %d", len(s))
	}
}

func TestCharsTakesPrecedenceOverLength(t *testing.T) {
	s, err := run_args(t, "-length", "5", "-chars", "12")
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	if utf8.RuneCountInString(s) != 12 {
		t.Fatalf("Unexpected character count: %d", utf8.RuneCountInString(s))
	}
}

func TestAlphaNumeric(t *testing.T) {
	s, err := run_args(t, "-alphanumeric", "-length", "40")
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9]{40}$`).MatchString(s) {
		t.Fatalf("%q is not a 40 character alphanumeric string", s)
	}
}

func TestBase32(t *testing.T) {
	s, err := run_args(t, "-base32", "-ascii", "-length", "20")
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	b, err := base32.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatalf("Failed to decode %q, %v", s, err)
	}

	if len(b) != 20 {
		t.Fatalf("Unexpected decoded length: %d", len(b))
	}
}

func TestEmoji(t *testing.T) {
	s, err := run_args(t, "-emoji", "-length", "10")
	if err != nil {
		t.Fatalf("Failed to run, %v", err)
	}

	if utf8.RuneCountInString(s) != 2 {
		t.Fatalf("Unexpected emoji count in %q", s)
	}

	for _, r := range s {
		if r < 127744 || r > 128317 {
			t.Fatalf("Non-emoji rune %U in %q", r, s)
		}
	}
}

func TestInvalidArguments(t *testing.T) {
	tests := [][]string{
		[]string{"-emoji", "-length", "3"},
		[]string{"-emoji", "-ascii"},
		[]string{"-length", "0"},
		[]string{"-length", "-1"},
		[]string{"-length", "99999999"},
		[]string{"-chars", "-1"},
		[]string{"-length", "abc"},
		[]string{"-nope"},
	}

	for _, args := range tests {

		_, err := run_args(t, args...)
		if err == nil {
			t.Fatalf("Expected error for %v", args)
		}
	}
}
