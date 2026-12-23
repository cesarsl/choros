//go:build go1.27

package timezone

import (
	"encoding/json/jsontext"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (z ID) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(z))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (z *ID) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.DecodeJSONStringFrom(dec, "timezone: invalid JSON")
	if err != nil {
		return err
	}
	return z.UnmarshalText([]byte(s))
}
