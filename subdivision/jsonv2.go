//go:build go1.27

package subdivision

import (
	"encoding/json/jsontext"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (s Code) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(s))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (s *Code) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	str, err := codec.DecodeJSONStringFrom(dec, "subdivision: invalid JSON")
	if err != nil {
		return err
	}
	return s.UnmarshalText([]byte(str))
}
