//go:build go1.27

package subdivision

import (
	"encoding/json/jsontext"
	"fmt"

	"github.com/cesarsl/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (s SubdivisionCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(s))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (s *SubdivisionCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	str, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("subdivision: invalid JSON: %w", err)
	}
	return s.UnmarshalText([]byte(str))
}
