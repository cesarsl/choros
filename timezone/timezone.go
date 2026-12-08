// Package timezone provides canonical IANA Time Zone Database entries (from zone1970.tab)
// with bidirectional lookups to and from ISO 3166-1 alpha-2 country codes and ISO 6709 coordinates.
package timezone

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
)

// ZoneID represents a canonical IANA timezone identifier (e.g. "America/Sao_Paulo", "Europe/Zurich").
type ZoneID string

// String returns the string representation of the ZoneID.
func (z ZoneID) String() string { return string(z) }

// IsValid reports whether z is a recognized canonical IANA timezone identifier in the dataset.
func (z ZoneID) IsValid() bool {
	_, ok := byID[z]
	return ok
}

// LoadLocation loads the standard library *time.Location for this ZoneID.
func (z ZoneID) LoadLocation() (*time.Location, error) {
	if !z.IsValid() {
		return nil, fmt.Errorf("timezone: invalid IANA zone ID %q", string(z))
	}
	return time.LoadLocation(string(z))
}

// MarshalText implements encoding.TextMarshaler.
func (z ZoneID) MarshalText() ([]byte, error) {
	return []byte(z), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (z *ZoneID) UnmarshalText(text []byte) error {
	candidate := ZoneID(strings.TrimSpace(string(text)))
	if !candidate.IsValid() {
		return fmt.Errorf("timezone: invalid IANA zone ID %q", string(text))
	}
	*z = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (z ZoneID) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(z))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (z *ZoneID) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("timezone: invalid JSON: %w", err)
	}
	return z.UnmarshalText([]byte(s))
}

// Zone represents a canonical IANA Time Zone Database entry.
type Zone struct {
	ID          ZoneID             `json:"id"`
	Countries   []choros.Alpha2    `json:"countries"`
	Coordinates choros.Coordinates `json:"coordinates"`
	Comment     string             `json:"comment,omitempty"`
}

func cloneZone(z Zone) Zone {
	z.Countries = slices.Clone(z.Countries)
	return z
}

// ByID returns the Zone matching the given canonical IANA timezone ID in O(1) time.
func ByID(id ZoneID) (Zone, bool) {
	z, ok := byID[id]
	if !ok {
		return Zone{}, false
	}
	return cloneZone(z), true
}

// ByCountry returns all canonical IANA timezones overlapping the given country,
// preserving the zone1970.tab ordering (most populous / primary zones first).
func ByCountry(country choros.Alpha2) []Zone {
	ids := byCountry[country]
	if len(ids) == 0 {
		return nil
	}
	out := make([]Zone, len(ids))
	for i, id := range ids {
		out[i] = cloneZone(byID[id])
	}
	return out
}

// CountriesFor returns a copy of the ISO 3166-1 alpha-2 country codes overlapping the given timezone.
func CountriesFor(id ZoneID) []choros.Alpha2 {
	z, ok := byID[id]
	if !ok {
		return nil
	}
	return slices.Clone(z.Countries)
}

// All returns a deep-copied slice of all canonical IANA timezones in the dataset.
func All() []Zone {
	out := make([]Zone, len(allZones))
	for i, z := range allZones {
		out[i] = cloneZone(z)
	}
	return out
}
