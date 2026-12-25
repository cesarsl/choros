// Package group provides geopolitical, economic, customs, and regional country
// groupings (such as EU, EZ, UN, EEA, Schengen, SEPA, MERCOSUR, ASEAN, G7, G20,
// OECD, NATO, BRICS, and Commonwealth), with binary-searched membership lookups.
package group

import (
	"database/sql/driver"
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/codec"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Code identifies a geopolitical or economic country grouping (e.g. "EU", "EZ", "SCHENGEN").
type Code string

// String returns the string representation of the Code.
func (g Code) String() string { return string(g) }

// IsValid reports whether g is a recognized grouping code in the dataset.
func (g Code) IsValid() bool {
	_, ok := byCode.Get(g)
	return ok
}

// AppendText implements encoding.TextAppender.
func (g Code) AppendText(b []byte) ([]byte, error) {
	return append(b, g...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (g Code) MarshalText() ([]byte, error) {
	return []byte(g), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (g *Code) UnmarshalText(text []byte) error {
	return codec.StoreText(g, textfold.Code(Code(text)), text, Code.IsValid, "group: invalid group code")
}

// MarshalJSON implements json.Marshaler.
func (g Code) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(g))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (g *Code) UnmarshalJSON(data []byte) error {
	s, err := codec.DecodeJSONString(data, "group: invalid JSON")
	if err != nil {
		return err
	}
	return g.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (g Code) Value() (driver.Value, error) {
	return string(g), nil
}

// Scan implements sql.Scanner with validation.
func (g *Code) Scan(src any) error {
	return codec.ScanString(src, "group.Code", g.UnmarshalText)
}

// Category classifies the broad purpose of a geopolitical or economic grouping.
type Category string

const (
	CategoryCustoms   Category = "customs"
	CategoryEconomic  Category = "economic"
	CategoryMilitary  Category = "military"
	CategoryPolitical Category = "political"
	CategoryRegional  Category = "regional"
)

// Group represents a geopolitical, economic, customs, or regional bloc.
type Group struct {
	Code     Code            `json:"code"`
	Name     string          `json:"name"`
	Category Category        `json:"category,omitempty"`
	Members  []choros.Alpha2 `json:"members"`
}

func groupIndex(code Code) int {
	i, _ := byCode.Get(code)
	return i
}

func cloneGroup(g Group) Group {
	g.Members = slices.Clone(g.Members)
	return g
}

// ByCode returns the Group matching the given code (case-insensitive).
func ByCode(code Code) (Group, bool) {
	idx, ok := byCode.Get(code)
	if !ok {
		idx, ok = byCode.Get(Code(textfold.Code(string(code))))
	}
	if !ok {
		return Group{}, false
	}
	return cloneGroup(allGroups[idx]), true
}

// Members returns a copy of the ISO 3166-1 alpha-2 country codes belonging to the given group.
func Members(code Code) []choros.Alpha2 {
	g, ok := ByCode(code)
	if !ok {
		return nil
	}
	return g.Members
}

// MemberCountries returns full choros.Country entries for all members of the given group.
func MemberCountries(code Code) []choros.Country {
	members := Members(code)
	if len(members) == 0 {
		return nil
	}
	out := make([]choros.Country, 0, len(members))
	for _, a2 := range members {
		if c, ok := choros.ByAlpha2(a2); ok {
			out = append(out, c)
		}
	}
	return out
}

// IsMember reports whether country belongs to the given group.
func IsMember(country choros.Alpha2, code Code) bool {
	idx, ok := byCode.Get(code)
	if !ok {
		idx, ok = byCode.Get(Code(textfold.Code(string(code))))
	}
	if !ok {
		return false
	}
	country = choros.Alpha2(textfold.Code(string(country)))
	_, ok = slices.BinarySearch(allGroups[idx].Members, country)
	return ok
}

// ByCountry returns all groups to which the given country belongs.
func ByCountry(country choros.Alpha2) []Group {
	codes, ok := byCountry.Get(country)
	if !ok {
		codes, _ = byCountry.Get(choros.Alpha2(textfold.Code(string(country))))
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Group, len(codes))
	for i, code := range codes {
		out[i] = cloneGroup(allGroups[groupIndex(code)])
	}
	return out
}

// ByCategory returns all country groupings matching category (case-insensitive,
// e.g. CategoryEconomic, CategoryRegional) sorted by Code.
func ByCategory(category Category) []Group {
	cat := Category(textfold.LowerASCII(strings.TrimSpace(string(category))))
	if cat == "" {
		return nil
	}
	var out []Group
	for _, g := range allGroups {
		if g.Category == cat {
			out = append(out, cloneGroup(g))
		}
	}
	return out
}

// All returns a deep-copied slice of all country groupings sorted by Code.
func All() []Group {
	out := make([]Group, len(allGroups))
	for i, g := range allGroups {
		out[i] = cloneGroup(g)
	}
	return out
}

// AllSeq returns an iterator over all country groupings sorted by Code.
func AllSeq() iter.Seq[Group] {
	return func(yield func(Group) bool) {
		for _, g := range allGroups {
			if !yield(cloneGroup(g)) {
				return
			}
		}
	}
}
