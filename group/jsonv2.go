//go:build go1.27

package group

import (
	"encoding/json/jsontext"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (g Code) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(g))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (g *Code) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.DecodeJSONStringFrom(dec, "group: invalid JSON")
	if err != nil {
		return err
	}
	return g.UnmarshalText([]byte(s))
}
