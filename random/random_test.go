package random

import (
	"encoding/base32"
	"regexp"
	"sync"
	"testing"
	"unicode/utf8"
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

func TestRandSourceIntnInvalid(t *testing.T) {
	src := newRandSource()

	_, err := src.intn(0)
	if err == nil {
		t.Fatalf("Expected intn(0) to fail")
	}

	_, err = src.intn(-7)
	if err == nil {
		t.Fatalf("Expected intn(-7) to fail")
	}
}

func TestRandSourceIntnRange(t *testing.T) {
	src := newRandSource()

	// Enough draws to force several buffer refills
	for i := 0; i < 5000; i++ {

		for _, n := range []int{1, 2, 7, 255, 1000} {

			v, err := src.intn(n)
			if err != nil {
				t.Fatalf("Failed to read random value, %v", err)
			}

			if v < 0 || v >= n {
				t.Fatalf("Value %d out of range [0, %d)", v, n)
			}
		}
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := []*Options{
		&Options{Length: 0},
		&Options{Length: -1},
		&Options{Length: max_length + 1},
		&Options{Length: 10, Chars: -1},
		&Options{Chars: max_length + 1},
	}

	for _, opts := range tests {

		_, err := String(opts)
		if err == nil {
			t.Fatalf("Expected error for options %+v", opts)
		}
	}
}

func TestChars(t *testing.T) {
	opts := DefaultOptions()
	opts.Chars = 20

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create string, %v", err)
	}

	if utf8.RuneCountInString(s) != opts.Chars {
		t.Fatalf("Unexpected character count: %d != %d", utf8.RuneCountInString(s), opts.Chars)
	}

	opts.ASCII = true

	s, err = String(opts)
	if err != nil {
		t.Fatalf("Failed to create ASCII string, %v", err)
	}

	if len(s) != opts.Chars {
		t.Fatalf("Unexpected ASCII string length: %d != %d", len(s), opts.Chars)
	}
}

func TestRandomUnique(t *testing.T) {
	opts := DefaultOptions()
	opts.AlphaNumeric = true

	seen := make(map[string]bool)

	for i := 0; i < 100; i++ {

		s, err := String(opts)
		if err != nil {
			t.Fatalf("Failed to create string, %v", err)
		}

		if seen[s] {
			t.Fatalf("Duplicate random string %q", s)
		}

		seen[s] = true
	}
}

func TestRandomConcurrent(t *testing.T) {
	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {

		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {

				_, err := String(nil)
				if err != nil {
					t.Errorf("Failed to create string, %v", err)
					return
				}
			}
		}()
	}

	wg.Wait()
}

func BenchmarkString(b *testing.B) {
	opts := DefaultOptions()

	for i := 0; i < b.N; i++ {
		_, err := String(opts)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStringAlphaNumeric(b *testing.B) {
	opts := DefaultOptions()
	opts.AlphaNumeric = true

	for i := 0; i < b.N; i++ {
		_, err := String(opts)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzString(f *testing.F) {
	f.Add(0, 0, false, false, false)
	f.Add(1, 0, true, false, false)
	f.Add(16, 0, false, true, false)
	f.Add(32, 0, true, true, false)
	f.Add(32, 0, false, false, true)
	f.Add(0, 12, false, false, false)

	f.Fuzz(func(t *testing.T, length int, chars int, ascii bool, alpha_numeric bool, base32_enabled bool) {
		if length < 0 {
			length = -length
		}

		if chars < 0 {
			chars = -chars
		}

		length = length % 128
		chars = chars % 128

		opts := DefaultOptions()
		opts.Length = length
		opts.Chars = chars
		opts.ASCII = ascii
		opts.AlphaNumeric = alpha_numeric
		opts.Base32 = base32_enabled

		s, err := String(opts)

		if length == 0 && chars == 0 {
			if err == nil {
				t.Fatalf("Expected error for zero length and chars")
			}
			return
		}

		if err != nil {
			t.Fatalf("Failed to generate random string: %v", err)
		}

		if opts.Base32 {
			decoded, err := base32.StdEncoding.DecodeString(s)
			if err != nil {
				t.Fatalf("Invalid base32 output %q: %v", s, err)
			}

			s = string(decoded)
		}

		if chars > 0 {
			if utf8.RuneCountInString(s) != chars {
				t.Fatalf("Unexpected character count: %d != %d", utf8.RuneCountInString(s), chars)
			}
		} else if len(s) != length {
			t.Fatalf("Unexpected string byte length: %d != %d", len(s), length)
		}

		for _, r := range s {
			if opts.ASCII && r > 127 && !opts.AlphaNumeric {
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
