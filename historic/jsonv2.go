//go:build go1.27

package historic

import (
	"encoding/json/jsontext"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (h Code) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(h))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (h *Code) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.DecodeJSONStringFrom(dec, "historic: invalid JSON")
	if err != nil {
		return err
	}
	return h.UnmarshalText([]byte(s))
}
