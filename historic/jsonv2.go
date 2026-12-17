//go:build go1.27

package historic

import (
	"encoding/json/jsontext"
	"fmt"

	"github.com/cesarsl/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (h HistoricCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(h))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (h *HistoricCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("historic: invalid JSON: %w", err)
	}
	return h.UnmarshalText([]byte(s))
}
