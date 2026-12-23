// Package codec provides shared JSON and SQL marshaling helpers for choros domain types.
package codec

import (
	"encoding/json"
	"fmt"
)

// MarshalString encodes a string value as a JSON string.
func MarshalString(s string) ([]byte, error) {
	return json.Marshal(s)
}

// UnmarshalString decodes a JSON string into a Go string.
func UnmarshalString(data []byte) (string, error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return "", err
	}
	return s, nil
}

// ScanString scans a database/sql value (string or []byte) and validates it via unmarshal.
func ScanString(src any, typeName string, unmarshal func([]byte) error) error {
	switch v := src.(type) {
	case string:
		return unmarshal([]byte(v))
	case []byte:
		return unmarshal(v)
	case nil:
		return fmt.Errorf("%s: cannot scan NULL", typeName)
	default:
		return fmt.Errorf("%s: cannot scan %T", typeName, src)
	}
}

// StoreText stores candidate, the normalized form of text, in *dst when valid
// accepts it. Otherwise it returns "<label> <quoted text>" and leaves *dst
// unchanged. Callers normalize inline, which avoids an extra allocation.
func StoreText[T ~string](dst *T, candidate T, text []byte, valid func(T) bool, label string) error {
	if !valid(candidate) {
		return fmt.Errorf("%s %q", label, string(text))
	}
	*dst = candidate
	return nil
}

// DecodeJSONString decodes a JSON string for a code type. A decoding failure returns
// "<label>: <cause>".
func DecodeJSONString(data []byte, label string) (string, error) {
	s, err := UnmarshalString(data)
	if err != nil {
		return "", fmt.Errorf("%s: %w", label, err)
	}
	return s, nil
}
