package random

import (
	"encoding/base32"
	"regexp"
	"testing"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.Length != min_length {
		t.Fatalf("Unexpected default length: %d", opts.Length)
	}

	if opts.Chars != 0 {
		t.Fatalf("Unexpected default chars: %d", opts.Chars)
	}

	if opts.ASCII {
		t.Fatalf("ASCII should be false by default")
	}

	if opts.AlphaNumeric {
		t.Fatalf("AlphaNumeric should be false by default")
	}

	if opts.Base32 {
		t.Fatalf("Base32 should be false by default")
	}
}

func TestRandom(t *testing.T) {
	opts := DefaultOptions()

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create string, %v", err)
	}

	if len(s) != opts.Length {
		t.Fatalf("Invalid string length")
	}
}

func TestRandomNilOptions(t *testing.T) {
	s, err := String(nil)
	if err != nil {
		t.Fatalf("Failed to create string with nil options, %v", err)
	}

	if len(s) != min_length {
		t.Fatalf("Unexpected string length for nil options: %d", len(s))
	}
}

func TestRandomASCII(t *testing.T) {
	opts := DefaultOptions()
	opts.Length = 64
	opts.ASCII = true

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create ASCII string, %v", err)
	}

	for _, r := range s {
		if r > 127 {
			t.Fatalf("Non-ASCII rune found: %q", r)
		}
	}
}

func TestRandomBase32(t *testing.T) {
	opts := DefaultOptions()
	opts.Length = 24
	opts.Base32 = true

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create base32 string, %v", err)
	}

	decoded, err := base32.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatalf("Failed to decode base32 string %q, %v", s, err)
	}

	if len(decoded) != opts.Length {
		t.Fatalf("Decoded string length mismatch: %d != %d", len(decoded), opts.Length)
	}
}

func TestAlphaNumeric(t *testing.T) {
	opts := DefaultOptions()
	opts.Length = 10
	opts.AlphaNumeric = true

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create string, %v", err)
	}

	if len(s) != opts.Length {
		t.Fatalf("Invalid string length")
	}

	re, err := regexp.Compile(`^[a-zA-Z0-9]+$`)
	if err != nil {
		t.Fatalf("Failed to compile alphnumeric regexp, %v", err)
	}

	if !re.MatchString(s) {
		t.Fatalf("%q is not alphanumeric", s)
	}
}

func TestRandIntnInvalid(t *testing.T) {
	_, err := randIntn(0)
	if err == nil {
		t.Fatalf("Expected randIntn(0) to fail")
	}

	_, err = randIntn(-7)
	if err == nil {
		t.Fatalf("Expected randIntn(-7) to fail")
	}
}

func FuzzString(f *testing.F) {
	f.Add(0, false, false, false)
	f.Add(1, true, false, false)
	f.Add(16, false, true, false)
	f.Add(32, true, true, false)
	f.Add(32, false, false, true)

	f.Fuzz(func(t *testing.T, length int, ascii bool, alphaNumeric bool, base32Enabled bool) {
		if length < 0 {
			length = -length
		}

		length = length % 128

		opts := DefaultOptions()
		opts.Length = length
		opts.ASCII = ascii
		opts.AlphaNumeric = alphaNumeric
		opts.Base32 = base32Enabled

		s, err := String(opts)
		if err != nil {
			t.Fatalf("Failed to generate random string: %v", err)
		}

		if opts.Base32 {
			decoded, err := base32.StdEncoding.DecodeString(s)
			if err != nil {
				t.Fatalf("Invalid base32 output %q: %v", s, err)
			}

			if len(decoded) != opts.Length {
				t.Fatalf("Decoded length mismatch: %d != %d", len(decoded), opts.Length)
			}
			return
		}

		if len(s) != opts.Length {
			t.Fatalf("Unexpected string byte length: %d != %d", len(s), opts.Length)
		}

		for _, r := range s {
			if opts.ASCII && r > 127 {
				t.Fatalf("Non-ASCII rune in ASCII string: %q", r)
			}

			if opts.AlphaNumeric {
				if !((r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
					t.Fatalf("Non-alphanumeric rune in alphanumeric string: %q", r)
				}
			}
		}
	})
}
