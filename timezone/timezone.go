// Package timezone provides canonical IANA Time Zone Database entries (from zone1970.tab)
// with bidirectional lookups to and from ISO 3166-1 alpha-2 country codes and ISO 6709 coordinates.
package timezone

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
)

// ID represents a canonical IANA timezone identifier (e.g. "America/Sao_Paulo", "Europe/Zurich").
type ID string

// String returns the string representation of the ID.
func (z ID) String() string { return string(z) }

// IsValid reports whether z is a recognized canonical IANA timezone identifier in the dataset.
func (z ID) IsValid() bool {
	_, ok := byID[z]
	return ok
}

// LoadLocation loads the standard library *time.Location for this ID.
func (z ID) LoadLocation() (*time.Location, error) {
	if !z.IsValid() {
		return nil, fmt.Errorf("timezone: invalid IANA zone ID %q", string(z))
	}
	return time.LoadLocation(string(z))
}

// AppendText implements encoding.TextAppender.
func (z ID) AppendText(b []byte) ([]byte, error) {
	return append(b, z...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (z ID) MarshalText() ([]byte, error) {
	return []byte(z), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (z *ID) UnmarshalText(text []byte) error {
	candidate := ID(strings.TrimSpace(string(text)))
	if !candidate.IsValid() {
		return fmt.Errorf("timezone: invalid IANA zone ID %q", string(text))
	}
	*z = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (z ID) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(z))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (z *ID) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("timezone: invalid JSON: %w", err)
	}
	return z.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (z ID) Value() (driver.Value, error) {
	return string(z), nil
}

// Scan implements sql.Scanner with validation.
func (z *ID) Scan(src any) error {
	return codec.ScanString(src, "timezone.ID", z.UnmarshalText)
}

// Zone represents a canonical IANA Time Zone Database entry.
type Zone struct {
	ID          ID                 `json:"id"`
	Countries   []choros.Alpha2    `json:"countries"`
	Coordinates choros.Coordinates `json:"coordinates"`
	Comment     string             `json:"comment,omitempty"`
}

func cloneZone(z Zone) Zone {
	z.Countries = slices.Clone(z.Countries)
	return z
}

// ByID returns the Zone matching the given canonical IANA timezone ID in O(1) time.
func ByID(id ID) (Zone, bool) {
	idx, ok := byID[id]
	if !ok {
		idx, ok = byID[ID(strings.TrimSpace(string(id)))]
		if !ok {
			return Zone{}, false
		}
	}
	return cloneZone(allZones[idx]), true
}

// Canonical resolves an IANA timezone identifier (canonical or legacy alias from IANA
// backward, e.g. "Asia/Calcutta" -> "Asia/Kolkata", "US/Eastern" -> "America/New_York",
// "Europe/Kiev" -> "Europe/Kyiv") to its canonical ID in O(1) time.
func Canonical(id string) (ID, bool) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", false
	}
	if _, ok := byID[ID(trimmed)]; ok {
		return ID(trimmed), true
	}
	if canonical, ok := aliasToCanonical[trimmed]; ok {
		return canonical, true
	}
	return "", false
}

// Resolve looks up a Zone by either its canonical IANA ID or a legacy IANA backward alias.
func Resolve(id string) (Zone, bool) {
	canonical, ok := Canonical(id)
	if !ok {
		return Zone{}, false
	}
	return ByID(canonical)
}

// IsAlias reports whether id is a recognized legacy IANA timezone alias (not a canonical ID).
func IsAlias(id string) bool {
	_, ok := aliasToCanonical[strings.TrimSpace(id)]
	return ok
}

// Aliases returns a copy of all legacy IANA backward aliases that map to the given canonical ID.
func Aliases(id ID) []string {
	if list, ok := canonicalToAliases[id]; ok {
		return slices.Clone(list)
	}
	return slices.Clone(canonicalToAliases[ID(strings.TrimSpace(string(id)))])
}

// Nearest returns the canonical IANA timezone whose reference coordinates are closest
// to coords, along with the great-circle distance in kilometers.
func Nearest(coords choros.Coordinates) (Zone, float64) {
	if len(allZones) == 0 {
		return Zone{}, 0
	}
	bestIdx := 0
	bestDist := math.MaxFloat64
	for i, z := range allZones {
		d := coords.DistanceKm(z.Coordinates)
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	return cloneZone(allZones[bestIdx]), bestDist
}

// ByCountry returns all canonical IANA timezones overlapping the given country,
// preserving the zone1970.tab ordering (most populous / primary zones first).
func ByCountry(country choros.Alpha2) []Zone {
	ids, ok := byCountry[country]
	if !ok {
		ids = byCountry[choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))]
	}
	if len(ids) == 0 {
		return nil
	}
	out := make([]Zone, len(ids))
	for i, id := range ids {
		out[i] = cloneZone(allZones[byID[id]])
	}
	return out
}

// CountriesFor returns a copy of the ISO 3166-1 alpha-2 country codes overlapping the given timezone.
func CountriesFor(id ID) []choros.Alpha2 {
	idx, ok := byID[id]
	if !ok {
		idx, ok = byID[ID(strings.TrimSpace(string(id)))]
		if !ok {
			return nil
		}
	}
	return slices.Clone(allZones[idx].Countries)
}

// All returns a deep-copied slice of all canonical IANA timezones in the dataset.
func All() []Zone {
	out := make([]Zone, len(allZones))
	for i, z := range allZones {
		out[i] = cloneZone(z)
	}
	return out
}

// AllSeq returns an iterator over all canonical IANA timezones in the dataset.
func AllSeq() iter.Seq[Zone] {
	return func(yield func(Zone) bool) {
		for _, z := range allZones {
			if !yield(cloneZone(z)) {
				return
			}
		}
	}
}
