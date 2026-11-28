// package dsn provides methods for working with data source name (DSN) strings.
package dsn

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// DSN represents a data source name (DSN) style string. As with any Go map it is safe for
// concurrent reads (`Keys`, `String`, `Validate`) but not for concurrent writes, or writes concurrent
// with reads; callers sharing a `DSN` between goroutines must synchronize modifications themselves.
// `StringToDSN` and `StringToDSNWithKeys` return a new `DSN` on each call and are safe for concurrent use.
type DSN map[string]string

// Keys returns the list of key names contained in 'dsn'.
func (dsn DSN) Keys() []string {

	keys := make([]string, 0, len(dsn))

	for k, _ := range dsn {
		keys = append(keys, k)
	}

	sort.Strings(keys)
	return keys
}

// Validate returns an error if 'dsn' can not be serialized by `String` and parsed again by
// `StringToDSN`. Keys and values are escaped by `String` so the only invalid DSN is one with an empty key.
func (dsn DSN) Validate() error {

	for k, _ := range dsn {

		if k == "" {
			return errors.New("DSN contains an empty key")
		}
	}

	return nil
}

// String returns a string representation of 'dsn'. Spaces and backslashes in keys and values, and
// '=' in keys, are escaped with a backslash so that values can not inject additional keys.
// `StringToDSN` reverses the escaping.
func (dsn DSN) String() string {

	pairs := make([]string, 0, len(dsn))

	for _, k := range dsn.Keys() {

		pair := escape(k, true) + "=" + escape(dsn[k], false)
		pairs = append(pairs, pair)
	}

	return strings.Join(pairs, " ")
}

func escape(s string, is_key bool) string {

	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {

		c := s[i]

		if c == '\\' || c == ' ' || (is_key && c == '=') {
			b.WriteByte('\\')
		}

		b.WriteByte(c)
	}

	return b.String()
}

// is_escapable returns true if 'c' is a character that can follow a backslash. Any other backslash is literal.
func is_escapable(c byte) bool {
	return c == '\\' || c == ' ' || c == '='
}

// split_unescaped splits 's' on 'sep' ignoring any 'sep' that is escaped with a backslash. The
// escape sequences are left intact. If 'once' is true 's' is split at the first 'sep' only.
func split_unescaped(s string, sep byte, once bool) []string {

	parts := make([]string, 0)
	start := 0

	for i := 0; i < len(s); i++ {

		if s[i] == '\\' && i+1 < len(s) && is_escapable(s[i+1]) {
			i++
			continue
		}

		if s[i] == sep {

			parts = append(parts, s[start:i])
			start = i + 1

			if once {
				break
			}
		}
	}

	return append(parts, s[start:])
}

func unescape(s string) string {

	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {

		if s[i] == '\\' && i+1 < len(s) && is_escapable(s[i+1]) {
			i++
		}

		b.WriteByte(s[i])
	}

	return b.String()
}

// StringToDSN parses 'str_dsn` in to a `DSN` instance. Pairs are separated by single spaces. A space
// or backslash in a key or value, and '=' in a key, may be escaped with a backslash.
func StringToDSN(str_dsn string) (DSN, error) {

	str_pairs := split_unescaped(str_dsn, ' ', false)

	// Ignore leading and trailing (unescaped) spaces
	for len(str_pairs) > 0 && str_pairs[0] == "" {
		str_pairs = str_pairs[1:]
	}

	for len(str_pairs) > 0 && str_pairs[len(str_pairs)-1] == "" {
		str_pairs = str_pairs[:len(str_pairs)-1]
	}

	if len(str_pairs) == 0 {
		return nil, errors.New("Invalid DSN string")
	}

	dsn := make(map[string]string)

	for _, str_pair := range str_pairs {

		pair := split_unescaped(str_pair, '=', true)

		if len(pair) != 2 {
			return nil, errors.New("Invalid DSN string")
		}

		k := unescape(pair[0])
		v := unescape(pair[1])

		if k == "" {
			return nil, errors.New("Invalid DSN string")
		}

		_, ok := dsn[k]

		if ok {
			msg := fmt.Sprintf("'%s' key already set", k)
			return nil, errors.New(msg)
		}

		dsn[k] = v
	}

	return dsn, nil
}

// StringToDSNWithKeys parse 'str_dsn' in to a `DSN` instance ensuring that the instance contains
// keys matching 'keys'.
func StringToDSNWithKeys(str_dsn string, keys ...string) (DSN, error) {

	dsn, err := StringToDSN(str_dsn)

	if err != nil {
		return nil, err
	}

	for _, k := range keys {

		_, ok := dsn[k]

		if !ok {
			msg := fmt.Sprintf("DSN is missing '%s=' key", k)
			return nil, errors.New(msg)
		}
	}

	return dsn, nil
}
