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

// Validate returns an error if 'dsn' can not be safely serialized by `String` and parsed again by
// `StringToDSN`. Keys and values are not escaped so keys must not be empty or contain spaces or '='
// and values must not contain spaces. Otherwise a value could inject additional keys.
func (dsn DSN) Validate() error {

	for k, v := range dsn {

		if k == "" {
			return errors.New("DSN contains an empty key")
		}

		if strings.ContainsAny(k, " =") {
			return fmt.Errorf("Invalid DSN key '%s'", k)
		}

		if strings.Contains(v, " ") {
			return fmt.Errorf("Invalid DSN value for '%s' key", k)
		}
	}

	return nil
}

// String returns a string representation of 'dsn'. It does no escaping; see `Validate`.
func (dsn DSN) String() string {

	pairs := make([]string, 0, len(dsn))

	for _, k := range dsn.Keys() {

		pair := k + "=" + dsn[k]
		pairs = append(pairs, pair)
	}

	return strings.Join(pairs, " ")
}

// StringToDSN parses 'str_dsn` in to a `DSN` instance.
func StringToDSN(str_dsn string) (DSN, error) {

	str_dsn = strings.Trim(str_dsn, " ")
	dsn := make(map[string]string)

	// see this? it's not particularly smart (translation: not smart at all)
	// about properties with spaces in them - this should be fixed...
	// for example: foo=bar?firstname lastname baz=wubwubwub
	// (20190712/thisisaaronland)

	for _, str_pair := range strings.Split(str_dsn, " ") {

		pair := strings.SplitN(str_pair, "=", 2)

		if len(pair) != 2 {
			return nil, errors.New("Invalid DSN string")
		}

		k := pair[0]
		v := pair[1]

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
