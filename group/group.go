// Package group provides geopolitical, economic, customs, and regional country
// groupings (such as EU, EZ, UN, EEA, Schengen, SEPA, MERCOSUR, ASEAN, G7, G20,
// OECD, NATO, BRICS, and Commonwealth), with O(1) membership lookups.
package group

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
)

// GroupCode identifies a geopolitical or economic country grouping (e.g. "EU", "EZ", "SCHENGEN").
type GroupCode string

// Code is a non-stuttering alias for GroupCode.
type Code = GroupCode

// String returns the string representation of the GroupCode.
func (g GroupCode) String() string { return string(g) }

// IsValid reports whether g is a recognized grouping code in the dataset.
func (g GroupCode) IsValid() bool {
	_, ok := byCode[g]
	return ok
}

// AppendText implements encoding.TextAppender.
func (g GroupCode) AppendText(b []byte) ([]byte, error) {
	return append(b, g...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (g GroupCode) MarshalText() ([]byte, error) {
	return []byte(g), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (g *GroupCode) UnmarshalText(text []byte) error {
	candidate := GroupCode(strings.ToUpper(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("group: invalid group code %q", string(text))
	}
	*g = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (g GroupCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(g))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (g *GroupCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("group: invalid JSON: %w", err)
	}
	return g.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (g GroupCode) Value() (driver.Value, error) {
	return string(g), nil
}

// Scan implements sql.Scanner with validation.
func (g *GroupCode) Scan(src any) error {
	return codec.ScanString(src, "group.GroupCode", g.UnmarshalText)
}

// Group represents a geopolitical, economic, customs, or regional bloc.
type Group struct {
	Code     GroupCode       `json:"code"`
	Name     string          `json:"name"`
	Category string          `json:"category,omitempty"`
	Members  []choros.Alpha2 `json:"members"`
}

func cloneGroup(g Group) Group {
	g.Members = slices.Clone(g.Members)
	return g
}

// ByCode returns the Group matching the given code (case-insensitive) in O(1) time.
func ByCode(code GroupCode) (Group, bool) {
	idx, ok := byCode[code]
	if !ok {
		norm := GroupCode(strings.ToUpper(strings.TrimSpace(string(code))))
		idx, ok = byCode[norm]
		if !ok {
			return Group{}, false
		}
	}
	return cloneGroup(allGroups[idx]), true
}

// Members returns a copy of the ISO 3166-1 alpha-2 country codes belonging to the given group.
func Members(code GroupCode) []choros.Alpha2 {
	g, ok := ByCode(code)
	if !ok {
		return nil
	}
	return g.Members
}

// MemberCountries returns full choros.Country entries for all members of the given group.
func MemberCountries(code GroupCode) []choros.Country {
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

// IsMember reports whether country belongs to the given group in O(1) time.
func IsMember(country choros.Alpha2, code GroupCode) bool {
	set, ok := memberSet[code]
	if !ok {
		norm := GroupCode(strings.ToUpper(strings.TrimSpace(string(code))))
		set, ok = memberSet[norm]
		if !ok {
			return false
		}
	}
	return set[country]
}

// Of returns all groups to which the given country belongs.
func Of(country choros.Alpha2) []Group {
	codes := byCountry[country]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Group, len(codes))
	for i, code := range codes {
		out[i] = cloneGroup(allGroups[byCode[code]])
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
