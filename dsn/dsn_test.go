package dsn

import (
	"reflect"
	"sync"
	"testing"
)

func TestDSN(t *testing.T) {
	str_dsn := "foo=bar hello=world"

	d, err := StringToDSN(str_dsn)
	if err != nil {
		t.Fatalf("Failed to parse %q, %v", str_dsn, err)
	}

	if d.String() != str_dsn {
		t.Fatalf("Unexpected string value: %s", d.String())
	}

	d, err = StringToDSNWithKeys(str_dsn, "hello", "foo")
	if err != nil {
		t.Fatalf("Failed to parse %q with keys, %v", str_dsn, err)
	}

	_, err = StringToDSNWithKeys(str_dsn, "hello", "world")
	if err == nil {
		t.Fatalf("Expected %q to fail parsing with keys but did not", str_dsn)
	}
}

func TestDSNKeysSorted(t *testing.T) {
	d := DSN{
		"z": "last",
		"a": "first",
		"m": "middle",
	}

	expected := []string{"a", "m", "z"}
	if !reflect.DeepEqual(d.Keys(), expected) {
		t.Fatalf("Unexpected key order, got %v expected %v", d.Keys(), expected)
	}

	if d.String() != "a=first m=middle z=last" {
		t.Fatalf("Unexpected DSN string value: %s", d.String())
	}
}

func TestStringToDSNTrimmedInput(t *testing.T) {
	d, err := StringToDSN("   foo=bar hello=world   ")
	if err != nil {
		t.Fatalf("Expected trimmed DSN to parse, got %v", err)
	}

	if d.String() != "foo=bar hello=world" {
		t.Fatalf("Unexpected parsed string: %s", d.String())
	}
}

func TestStringToDSNErrors(t *testing.T) {
	tests := []string{
		"",
		"foo",
		"foo=bar foo=baz",
		"foo=bar  baz=wub",
		"=bar",
	}

	for _, tc := range tests {
		_, err := StringToDSN(tc)
		if err == nil {
			t.Fatalf("Expected error for %q", tc)
		}
	}
}

func TestDSNValidate(t *testing.T) {
	valid := DSN{"foo": "bar", "empty": "", "eq": "a=b"}

	if err := valid.Validate(); err != nil {
		t.Fatalf("Expected valid DSN, got %v", err)
	}

	invalid := []DSN{
		DSN{"": "bar"},
		DSN{"a b": "c"},
		DSN{"a=b": "c"},
		DSN{"a": "b c=evil"},
	}

	for _, d := range invalid {

		if err := d.Validate(); err == nil {
			t.Fatalf("Expected %v to be invalid", d)
		}
	}
}

func TestDSNInjection(t *testing.T) {
	d := DSN{"user": "alice evil=1"}

	if err := d.Validate(); err == nil {
		t.Fatalf("Expected injectable DSN to be invalid")
	}

	reparsed, err := StringToDSN(d.String())
	if err != nil {
		t.Fatalf("Failed to parse %q, %v", d.String(), err)
	}

	if _, ok := reparsed["evil"]; !ok {
		t.Fatalf("Expected injected key to appear when Validate is skipped")
	}
}

func TestDSNConcurrent(t *testing.T) {
	shared := DSN{"foo": "bar", "hello": "world"}

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {

		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {

				d, err := StringToDSNWithKeys("foo=bar hello=world", "foo", "hello")
				if err != nil {
					t.Errorf("Failed to parse DSN, %v", err)
					return
				}

				if d.String() != shared.String() || shared.Validate() != nil || len(shared.Keys()) != 2 {
					t.Errorf("Unexpected DSN value")
					return
				}
			}
		}()
	}

	wg.Wait()
}

func FuzzStringToDSN(f *testing.F) {
	seeds := []string{
		"foo=bar",
		"foo=bar hello=world",
		"foo",
		"foo=bar foo=baz",
		"foo=bar  baz=wub",
		"",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		d, err := StringToDSN(input)
		if err != nil {
			return
		}

		err = d.Validate()
		if err != nil {
			t.Fatalf("Parsed DSN %q failed validation: %v", input, err)
		}

		roundTrip, err := StringToDSN(d.String())
		if err != nil {
			t.Fatalf("Roundtrip parse failed for %q: %v", d.String(), err)
		}

		if len(roundTrip) != len(d) {
			t.Fatalf("Roundtrip map length mismatch: %d != %d", len(roundTrip), len(d))
		}

		for k, v := range d {
			if roundTrip[k] != v {
				t.Fatalf("Roundtrip value mismatch for key %q: %q != %q", k, roundTrip[k], v)
			}
		}
	})
}
