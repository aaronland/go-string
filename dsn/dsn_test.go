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
	valid := DSN{"foo": "bar", "empty": "", "eq": "a=b", "a b": "c d=evil"}

	if err := valid.Validate(); err != nil {
		t.Fatalf("Expected valid DSN, got %v", err)
	}

	d := DSN{"": "bar"}

	if err := d.Validate(); err == nil {
		t.Fatalf("Expected DSN with empty key to be invalid")
	}
}

func TestDSNInjection(t *testing.T) {
	d := DSN{"user": "alice evil=1", "pass": "x"}

	str_dsn := d.String()

	if str_dsn != `pass=x user=alice\ evil=1` {
		t.Fatalf("Unexpected escaped DSN: %s", str_dsn)
	}

	reparsed, err := StringToDSN(str_dsn)
	if err != nil {
		t.Fatalf("Failed to parse %q, %v", str_dsn, err)
	}

	if len(reparsed) != 2 || reparsed["user"] != "alice evil=1" {
		t.Fatalf("Unexpected reparsed DSN: %v", reparsed)
	}

	if _, ok := reparsed["evil"]; ok {
		t.Fatalf("Injected key should not appear")
	}
}

func TestDSNEscaping(t *testing.T) {
	tests := []DSN{
		DSN{"a b": "c d"},
		DSN{"a=b": "c=d"},
		DSN{`back\slash`: `v\`},
		DSN{`k\`: `\ `, "z": " "},
		DSN{"k": "=leading"},
		DSN{"k": ""},
		DSN{"tab\tkey": "new\nline"},
	}

	for _, d := range tests {

		reparsed, err := StringToDSN(d.String())
		if err != nil {
			t.Fatalf("Failed to parse %q, %v", d.String(), err)
		}

		if !reflect.DeepEqual(map[string]string(reparsed), map[string]string(d)) {
			t.Fatalf("Round trip mismatch for %q: %v != %v", d.String(), reparsed, d)
		}
	}
}

func TestStringToDSNEscapedInput(t *testing.T) {
	d, err := StringToDSN(`name=foo\ bar path=C:\temp\\x\=y literal=a\b`)
	if err != nil {
		t.Fatalf("Failed to parse escaped DSN, %v", err)
	}

	expected := DSN{
		"name":    "foo bar",
		"path":    `C:\temp\x=y`,
		"literal": `a\b`,
	}

	if !reflect.DeepEqual(map[string]string(d), map[string]string(expected)) {
		t.Fatalf("Unexpected DSN: %v", d)
	}

	d, err = StringToDSN(`k=trailing\ `)
	if err != nil {
		t.Fatalf("Failed to parse DSN with escaped trailing space, %v", err)
	}

	if d["k"] != "trailing " {
		t.Fatalf("Unexpected value: %q", d["k"])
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

func FuzzDSNRoundTrip(f *testing.F) {
	f.Add("k", "v", "k2", "v2")
	f.Add("a b", "c d=evil", "x=y", `\`)
	f.Add(`k\`, ` `, "", "")

	f.Fuzz(func(t *testing.T, k1 string, v1 string, k2 string, v2 string) {
		if k1 == "" || k2 == "" || k1 == k2 {
			return
		}

		d := DSN{k1: v1, k2: v2}

		reparsed, err := StringToDSN(d.String())
		if err != nil {
			t.Fatalf("Failed to parse %q, %v", d.String(), err)
		}

		if !reflect.DeepEqual(map[string]string(reparsed), map[string]string(d)) {
			t.Fatalf("Round trip mismatch for %q: %v != %v", d.String(), reparsed, d)
		}
	})
}

func FuzzStringToDSN(f *testing.F) {
	seeds := []string{
		"foo=bar",
		"foo=bar hello=world",
		"foo",
		"foo=bar foo=baz",
		"foo=bar  baz=wub",
		`foo=bar\ baz`,
		`a\=b=c`,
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
