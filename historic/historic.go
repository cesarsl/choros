// Package historic provides ISO 3166-3 formerly used country codes (e.g. "SUHH", "YUCS")
// with validity periods, withdrawal dates, and successor ISO 3166-1 alpha-2 codes.
package historic

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
)

// HistoricCode represents an ISO 3166-3 4-letter formerly used country code (e.g. "SUHH", "YUCS").
type HistoricCode string

// Code is a non-stuttering alias for HistoricCode.
type Code = HistoricCode

// String returns the string representation of the HistoricCode.
func (h HistoricCode) String() string { return string(h) }

// IsValid reports whether h is a recognized ISO 3166-3 code.
func (h HistoricCode) IsValid() bool {
	_, ok := byCode[h]
	return ok
}

// AppendText implements encoding.TextAppender.
func (h HistoricCode) AppendText(b []byte) ([]byte, error) {
	return append(b, h...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (h HistoricCode) MarshalText() ([]byte, error) {
	return []byte(h), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (h *HistoricCode) UnmarshalText(text []byte) error {
	candidate := HistoricCode(strings.ToUpper(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("historic: invalid ISO 3166-3 code %q", string(text))
	}
	*h = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (h HistoricCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(h))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (h *HistoricCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("historic: invalid JSON: %w", err)
	}
	return h.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (h HistoricCode) Value() (driver.Value, error) {
	return string(h), nil
}

// Scan implements sql.Scanner with validation.
func (h *HistoricCode) Scan(src any) error {
	return codec.ScanString(src, "historic.HistoricCode", h.UnmarshalText)
}

// HistoricCountry represents an ISO 3166-3 formerly used country entry.
type HistoricCountry struct {
	Code       HistoricCode    `json:"code"`
	Alpha2     choros.Alpha2   `json:"alpha2"`
	Alpha3     choros.Alpha3   `json:"alpha3"`
	Numeric    choros.Numeric  `json:"numeric"`
	Name       string          `json:"name"`
	Validity   string          `json:"validity,omitempty"`
	Withdrawn  string          `json:"withdrawn,omitempty"`
	Successors []choros.Alpha2 `json:"successors,omitempty"`
}

// Country is a non-stuttering alias for HistoricCountry.
type Country = HistoricCountry

func cloneHistoric(h HistoricCountry) HistoricCountry {
	h.Successors = slices.Clone(h.Successors)
	return h
}

// ByCode returns the HistoricCountry matching the given ISO 3166-3 code in O(1) time.
func ByCode(code HistoricCode) (HistoricCountry, bool) {
	idx, ok := byCode[code]
	if !ok {
		return HistoricCountry{}, false
	}
	return cloneHistoric(allHistoric[idx]), true
}

// ByFormerAlpha2 returns the HistoricCountry that formerly held the given alpha-2 code.
func ByFormerAlpha2(code choros.Alpha2) (HistoricCountry, bool) {
	idx, ok := byFormerAlpha2[code]
	if !ok {
		return HistoricCountry{}, false
	}
	return cloneHistoric(allHistoric[idx]), true
}

// BySuccessor returns all historic countries that transitioned into the given successor alpha-2 code.
func BySuccessor(code choros.Alpha2) []HistoricCountry {
	codes := bySuccessor[code]
	if len(codes) == 0 {
		return nil
	}
	out := make([]HistoricCountry, len(codes))
	for i, c := range codes {
		out[i] = cloneHistoric(allHistoric[byCode[c]])
	}
	return out
}

// All returns a deep-copied slice of all ISO 3166-3 historic countries.
func All() []HistoricCountry {
	out := make([]HistoricCountry, len(allHistoric))
	for i, h := range allHistoric {
		out[i] = cloneHistoric(h)
	}
	return out
}

// AllSeq returns an iterator over all ISO 3166-3 historic countries.
func AllSeq() iter.Seq[HistoricCountry] {
	return func(yield func(HistoricCountry) bool) {
		for _, h := range allHistoric {
			if !yield(cloneHistoric(h)) {
				return
			}
		}
	}
}
