// Package subdivision provides ISO 3166-2 country subdivisions (states, provinces,
// regions, and districts) linked to parent choros.Alpha2 country codes.
package subdivision

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/codec"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Code represents an ISO 3166-2 subdivision code (e.g. "BR-SP", "US-CA").
type Code string

// String returns the string representation of the Code.
func (s Code) String() string { return string(s) }

// Country returns the parent ISO 3166-1 alpha-2 country code prefix,
// or "" if s does not start with a recognized country code followed by '-'.
func (s Code) Country() choros.Alpha2 {
	prefix, _, ok := strings.Cut(string(s), "-")
	if !ok {
		return ""
	}
	a2 := choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(prefix)))
	if !a2.IsValid() {
		return ""
	}
	return a2
}

// IsValid reports whether s is a recognized ISO 3166-2 subdivision code.
func (s Code) IsValid() bool {
	_, ok := byCode[s]
	return ok
}

// AppendText implements encoding.TextAppender.
func (s Code) AppendText(b []byte) ([]byte, error) {
	return append(b, s...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (s Code) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (s *Code) UnmarshalText(text []byte) error {
	candidate := Code(textfold.UpperASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("subdivision: invalid ISO 3166-2 code %q", string(text))
	}
	*s = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (s Code) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(s))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (s *Code) UnmarshalJSON(data []byte) error {
	str, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("subdivision: invalid JSON: %w", err)
	}
	return s.UnmarshalText([]byte(str))
}

// Value implements driver.Valuer.
func (s Code) Value() (driver.Value, error) {
	return string(s), nil
}

// Scan implements sql.Scanner with validation.
func (s *Code) Scan(src any) error {
	return codec.ScanString(src, "subdivision.Code", s.UnmarshalText)
}

// Subdivision represents an ISO 3166-2 administrative subdivision.
type Subdivision struct {
	Code     Code          `json:"code"`
	Country  choros.Alpha2 `json:"country"`
	Name     string        `json:"name"`
	Category string        `json:"category,omitempty"`
	Parent   Code          `json:"parent,omitempty"`
}

func normCountry(country choros.Alpha2) choros.Alpha2 {
	if _, ok := byCountry[country]; ok {
		return country
	}
	return choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))
}

func normCode(code Code) Code {
	if _, ok := byCode[code]; ok {
		return code
	}
	return Code(textfold.UpperASCII(strings.TrimSpace(string(code))))
}

// ByCode returns the Subdivision matching the given ISO 3166-2 code in O(1) time.
func ByCode(code Code) (Subdivision, bool) {
	idx, ok := byCode[normCode(code)]
	if !ok {
		return Subdivision{}, false
	}
	return allSubdivisions[idx], true
}

// ByCountry returns all ISO 3166-2 subdivisions belonging to the given country.
func ByCountry(country choros.Alpha2) []Subdivision {
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Subdivision, len(codes))
	for i, c := range codes {
		out[i] = allSubdivisions[byCode[c]]
	}
	return out
}

// ByName finds a subdivision within a country by name (case- and diacritic-insensitive).
// Exact names take precedence over bracketed alternate names (such as "Cataluña"
// in "Catalunya [Cataluña]") and leading names before comma qualifiers (such as
// "Madrid" in "Madrid, Comunidad de").
func ByName(country choros.Alpha2, name string) (Subdivision, bool) {
	key := textfold.Fold(name)
	if key == "" {
		return Subdivision{}, false
	}
	codes := byCountry[normCountry(country)]
	for _, c := range codes {
		sub := allSubdivisions[byCode[c]]
		if textfold.Fold(sub.Name) == key {
			return sub, true
		}
	}
	for _, c := range codes {
		sub := allSubdivisions[byCode[c]]
		if before, rest, ok := strings.Cut(sub.Name, "["); ok {
			if textfold.Fold(before) == key {
				return sub, true
			}
			if alt, _, ok := strings.Cut(rest, "]"); ok && textfold.Fold(alt) == key {
				return sub, true
			}
		}
		if before, _, ok := strings.Cut(sub.Name, ","); ok && textfold.Fold(before) == key {
			return sub, true
		}
	}
	return Subdivision{}, false
}

// TopLevel returns all top-level subdivisions (those without a Parent) for the given country.
func TopLevel(country choros.Alpha2) []Subdivision {
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	var out []Subdivision
	for _, c := range codes {
		if sub := allSubdivisions[byCode[c]]; sub.Parent == "" {
			out = append(out, sub)
		}
	}
	return out
}

// Children returns all direct child subdivisions whose Parent matches parent.
func Children(parent Code) []Subdivision {
	codes := byParent[normCode(parent)]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Subdivision, len(codes))
	for i, c := range codes {
		out[i] = allSubdivisions[byCode[c]]
	}
	return out
}

// ByCategory returns all subdivisions in country matching the given category (case-insensitive,
// e.g. "State", "Province", "Department", "Region").
func ByCategory(country choros.Alpha2, category string) []Subdivision {
	cat := strings.ToLower(strings.TrimSpace(category))
	if cat == "" {
		return nil
	}
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	var out []Subdivision
	for _, c := range codes {
		if sub := allSubdivisions[byCode[c]]; strings.ToLower(sub.Category) == cat {
			out = append(out, sub)
		}
	}
	return out
}

// All returns a copy of all ISO 3166-2 subdivisions.
func All() []Subdivision {
	return slices.Clone(allSubdivisions)
}

// AllSeq returns an iterator over all ISO 3166-2 subdivisions without allocating the full slice.
func AllSeq() iter.Seq[Subdivision] {
	return func(yield func(Subdivision) bool) {
		for _, sub := range allSubdivisions {
			if !yield(sub) {
				return
			}
		}
	}
}
