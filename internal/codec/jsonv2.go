//go:build go1.27

package codec

import (
	"encoding/json/jsontext"
	"fmt"
)

// MarshalStringTo writes s as a JSON string token to enc.
func MarshalStringTo(enc *jsontext.Encoder, s string) error {
	return enc.WriteToken(jsontext.String(s))
}

// UnmarshalStringFrom reads a single JSON string value from dec.
// If the next value is not a JSON string, it skips the value and returns an error.
func UnmarshalStringFrom(dec *jsontext.Decoder) (string, error) {
	if kind := dec.PeekKind(); kind != '"' {
		if err := dec.SkipValue(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("expected JSON string, got %v", kind)
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return "", err
	}
	return tok.String(), nil
}

// DecodeJSONStringFrom is the streaming counterpart of DecodeJSONString.
func DecodeJSONStringFrom(dec *jsontext.Decoder, label string) (string, error) {
	s, err := UnmarshalStringFrom(dec)
	if err != nil {
		return "", fmt.Errorf("%s: %w", label, err)
	}
	return s, nil
}
