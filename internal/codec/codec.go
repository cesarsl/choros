// Package codec provides shared JSON string marshaling helpers for choros domain types.
package codec

import "encoding/json"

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
