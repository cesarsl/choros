//go:build go1.27

package locale

import (
	"encoding/json/jsontext"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (t Tag) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, t.String())
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (t *Tag) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.DecodeJSONStringFrom(dec, "locale: invalid BCP 47 tag JSON")
	if err != nil {
		return err
	}
	return t.UnmarshalText([]byte(s))
}
