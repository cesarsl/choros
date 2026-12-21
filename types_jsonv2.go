//go:build go1.27

package choros

import (
	"encoding/json/jsontext"
	"fmt"

	"github.com/tabularium-orbis/choros/internal/codec"
)

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (a Alpha2) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(a))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (a *Alpha2) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid alpha-2 JSON: %w", err)
	}
	return a.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (a Alpha3) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(a))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (a *Alpha3) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid alpha-3 JSON: %w", err)
	}
	return a.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (n Numeric) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(n))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (n *Numeric) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid numeric JSON: %w", err)
	}
	return n.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (r RegionCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(r))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (r *RegionCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid region code JSON: %w", err)
	}
	return r.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (c CallingCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(c))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with validation.
func (c *CallingCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid calling code JSON: %w", err)
	}
	return c.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (c CurrencyCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(c))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with format validation.
func (c *CurrencyCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid currency code JSON: %w", err)
	}
	return c.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (l LanguageCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(l))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with format validation.
func (l *LanguageCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	s, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid language code JSON: %w", err)
	}
	return l.UnmarshalText([]byte(s))
}

// MarshalJSONTo implements encoding/json/v2.MarshalerTo.
func (s ScriptCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	return codec.MarshalStringTo(enc, string(s))
}

// UnmarshalJSONFrom implements encoding/json/v2.UnmarshalerFrom with format validation.
func (s *ScriptCode) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	str, err := codec.UnmarshalStringFrom(dec)
	if err != nil {
		return fmt.Errorf("choros: invalid script code JSON: %w", err)
	}
	return s.UnmarshalText([]byte(str))
}
