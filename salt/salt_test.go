package salt

import (
	"sync"
	"testing"
)

func TestDefaultSaltOptions(t *testing.T) {
	opts := DefaultSaltOptions()

	if opts.Length != min_length {
		t.Fatalf("Unexpected default salt length: %d", opts.Length)
	}

	if !opts.ASCII {
		t.Fatalf("ASCII should be true by default")
	}
}

func TestNewRandomSaltNilOptions(t *testing.T) {
	s, err := NewRandomSalt(nil)
	if err != nil {
		t.Fatalf("Failed to create salt with nil options, %v", err)
	}

	if len(s.Bytes()) != min_length {
		t.Fatalf("Unexpected salt length: %d", len(s.Bytes()))
	}
}

func TestNewRandomSaltInvalidLength(t *testing.T) {
	opts := DefaultSaltOptions()
	opts.Length = -1

	_, err := NewRandomSalt(opts)
	if err == nil {
		t.Fatalf("Expected negative salt length to fail")
	}

	opts.Length = min_length - 1

	_, err = NewRandomSalt(opts)
	if err == nil {
		t.Fatalf("Expected short salt length to fail")
	}
}

func TestSalt(t *testing.T) {
	opts := DefaultSaltOptions()

	s, err := NewRandomSalt(opts)
	if err != nil {
		t.Fatalf("Failed to create string, %v", err)
	}

	if len(s.Bytes()) != opts.Length {
		t.Fatalf("Invalid string length")
	}

	is_valid, err := IsValidSalt(s.String())
	if err != nil {
		t.Fatalf("Failed to validate salt, %v", err)
	}

	if !is_valid {
		t.Fatalf("Invalid salt")
	}
}

func TestNewRandomSaltASCII(t *testing.T) {
	opts := DefaultSaltOptions()
	opts.Length = 64
	opts.ASCII = true

	s, err := NewRandomSalt(opts)
	if err != nil {
		t.Fatalf("Failed to create ASCII salt, %v", err)
	}

	for _, r := range s.String() {
		if r > 127 {
			t.Fatalf("Non-ASCII rune found in salt: %q", r)
		}
	}
}

func TestNewSaltFromStringTooShort(t *testing.T) {
	_, err := NewSaltFromString("too-short")
	if err == nil {
		t.Fatalf("Expected short salt validation to fail")
	}
}

func TestNewSaltFromStringRoundTrip(t *testing.T) {
	seed := "12345678901234567890123456789012"

	s, err := NewSaltFromString(seed)
	if err != nil {
		t.Fatalf("Expected valid salt from string, got %v", err)
	}

	if s.String() != seed {
		t.Fatalf("Unexpected salt roundtrip value: %q", s.String())
	}

	if string(s.Bytes()) != seed {
		t.Fatalf("Unexpected salt bytes value: %q", string(s.Bytes()))
	}
}

func TestSaltConcurrent(t *testing.T) {
	shared, err := NewRandomSalt(nil)
	if err != nil {
		t.Fatalf("Failed to create salt, %v", err)
	}

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {

		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {

				s, err := NewRandomSalt(DefaultSaltOptions())
				if err != nil {
					t.Errorf("Failed to create salt, %v", err)
					return
				}

				_, err = IsValidSalt(s.String())
				if err != nil {
					t.Errorf("Failed to validate salt, %v", err)
					return
				}

				if len(shared.Bytes()) != min_length || len(shared.String()) != min_length {
					t.Errorf("Unexpected shared salt length")
					return
				}
			}
		}()
	}

	wg.Wait()
}

func FuzzNewSaltFromString(f *testing.F) {
	f.Add("12345678901234567890123456789012")
	f.Add("too-short")
	f.Add("")

	f.Fuzz(func(t *testing.T, input string) {
		s, err := NewSaltFromString(input)
		if len(input) < min_length {
			if err == nil {
				t.Fatalf("Expected validation error for short salt %q", input)
			}
			return
		}

		if err != nil {
			t.Fatalf("Unexpected error for valid-length salt %q: %v", input, err)
		}

		if s.String() != input {
			t.Fatalf("Unexpected roundtrip string: %q != %q", s.String(), input)
		}
	})
}
