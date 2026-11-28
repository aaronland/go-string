package random

import (
	"encoding/base32"
	"encoding/base64"
	"regexp"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestEmoji(t *testing.T) {

	check := func(s string) {
		for _, r := range s {
			if r < 127744 || r > 128317 {
				t.Fatalf("%q contains non-emoji rune %U", s, r)
			}
		}
	}

	opts := DefaultOptions()
	opts.Emoji = true

	s, err := String(opts)
	if err != nil {
		t.Fatalf("Failed to create emoji string, %v", err)
	}

	if len(s) != 32 || utf8.RuneCountInString(s) != 8 {
		t.Fatalf("Unexpected emoji string %q (%d bytes)", s, len(s))
	}

	check(s)

	// Length is rounded down to a multiple of 4
	opts.Length = 10

	s, err = String(opts)
	if err != nil {
		t.Fatalf("Failed to create emoji string, %v", err)
	}

	if utf8.RuneCountInString(s) != 2 {
		t.Fatalf("Unexpected emoji count in %q", s)
	}

	check(s)

	opts.Length = 0
	opts.Chars = 5

	s, err = String(opts)
	if err != nil {
		t.Fatalf("Failed to create emoji string, %v", err)
	}

	if utf8.RuneCountInString(s) != 5 {
		t.Fatalf("Unexpected emoji count in %q", s)
	}

	check(s)
}

func TestEmojiInvalidOptions(t *testing.T) {
	tests := []*Options{
		&Options{Length: 3, Emoji: true},
		&Options{Length: 32, Emoji: true, ASCII: true},
		&Options{Length: 32, Emoji: true, AlphaNumeric: true},
	}

	for _, opts := range tests {

		_, err := String(opts)
		if err == nil {
			t.Fatalf("Expected error for %+v", opts)
		}
	}
}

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

func TestAlphabet(t *testing.T) {
	seen := make(map[rune]bool)

	for _, r := range runes {

		if seen[r] {
			t.Fatalf("Duplicate rune %q in alphabet", r)
		}

		seen[r] = true

		if unicode.Is(unicode.Cf, r) || unicode.IsControl(r) || unicode.IsSpace(r) || unicode.IsMark(r) {
			t.Fatalf("Invisible or unprintable rune U+%04X in alphabet", r)
		}
	}

	if seen['\u00ad'] {
		t.Fatalf("Soft hyphen should not be in the alphabet")
	}

	// Both ends of each code point range are inclusive
	for _, r := range []rune{'ÿ', 127744, 128317} {

		if !seen[r] {
			t.Fatalf("Expected U+%04X to be in the alphabet", r)
		}
	}

	if len(alpha_numeric_runes) != 62 {
		t.Fatalf("Unexpected alphanumeric alphabet size: %d", len(alpha_numeric_runes))
	}
}

func TestBytes(t *testing.T) {
	b, err := Bytes(32)
	if err != nil {
		t.Fatalf("Failed to read bytes, %v", err)
	}

	if len(b) != 32 {
		t.Fatalf("Unexpected number of bytes: %d", len(b))
	}

	for _, n := range []int{0, -1, max_length + 1} {

		_, err := Bytes(n)
		if err == nil {
			t.Fatalf("Expected Bytes(%d) to fail", n)
		}
	}
}

func TestToken(t *testing.T) {
	tests := map[int]int{
		1:   2,  // 1 byte
		8:   2,  // 1 byte
		9:   3,  // 2 bytes
		128: 22, // 16 bytes
		256: 43, // 32 bytes
	}

	for bits, expected := range tests {

		s, err := Token(bits)
		if err != nil {
			t.Fatalf("Failed to create %d bit token, %v", bits, err)
		}

		if len(s) != expected {
			t.Fatalf("Unexpected length for %d bit token: %d != %d", bits, len(s), expected)
		}

		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatalf("Token %q is not URL-safe base64, %v", s, err)
		}

		if len(b)*8 < bits {
			t.Fatalf("Token has %d bits, expected at least %d", len(b)*8, bits)
		}
	}

	for _, bits := range []int{0, -1, max_length*8 + 1} {

		_, err := Token(bits)
		if err == nil {
			t.Fatalf("Expected Token(%d) to fail", bits)
		}
	}

	a, _ := Token(128)
	b, _ := Token(128)

	if a == b {
		t.Fatalf("Expected unique tokens")
	}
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
	f.Add(0, 0, false, false, false, false)
	f.Add(1, 0, true, false, false, false)
	f.Add(16, 0, false, true, false, false)
	f.Add(32, 0, true, true, false, false)
	f.Add(32, 0, false, false, true, false)
	f.Add(0, 12, false, false, false, false)
	f.Add(32, 0, false, false, false, true)
	f.Add(10, 0, false, false, true, true)

	f.Fuzz(func(t *testing.T, length int, chars int, ascii bool, alpha_numeric bool, base32_enabled bool, emoji bool) {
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
		opts.Emoji = emoji

		s, err := String(opts)

		if emoji && (ascii || alpha_numeric) {
			if err == nil {
				t.Fatalf("Expected error combining emoji with ascii or alphanumeric")
			}
			return
		}

		if length == 0 && chars == 0 {
			if err == nil {
				t.Fatalf("Expected error for zero length and chars")
			}
			return
		}

		if emoji && chars == 0 && length < 4 {
			if err == nil {
				t.Fatalf("Expected error for emoji length %d", length)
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
		} else if emoji {
			if len(s) != length-length%4 {
				t.Fatalf("Unexpected emoji byte length: %d for %d", len(s), length)
			}
		} else if len(s) != length {
			t.Fatalf("Unexpected string byte length: %d != %d", len(s), length)
		}

		for _, r := range s {
			if emoji && (r < 127744 || r > 128317) {
				t.Fatalf("Non-emoji rune in emoji string: %q", r)
			}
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
