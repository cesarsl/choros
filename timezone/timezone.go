// Package timezone provides canonical IANA Time Zone Database entries (from zone1970.tab)
// with bidirectional lookups to and from ISO 3166-1 alpha-2 country codes and ISO 6709 coordinates.
//
// [ByID] looks up geographic records. [Resolve] also accepts legacy aliases.
// [Convert] accepts both forms as well as UTC and Etc/UTC. It uses the
// transition rules available to [time.LoadLocation]. Applications without
// system zoneinfo can embed those rules by importing time/tzdata.
package timezone

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/codec"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// ID represents a canonical IANA timezone identifier (e.g. "America/Sao_Paulo", "Europe/Zurich").
type ID string

// String returns the string representation of the ID.
func (z ID) String() string { return string(z) }

// IsValid reports whether z is a catalog ID or one of the supported UTC identifiers.
func (z ID) IsValid() bool {
	_, ok := byID.Get(z)
	return ok || z == "UTC" || z == "Etc/UTC"
}

// utcID returns the UTC identifier that raw matches, ignoring case.
func utcID(raw string) (ID, bool) {
	for _, id := range [...]ID{"UTC", "Etc/UTC"} {
		if strings.EqualFold(raw, string(id)) {
			return id, true
		}
	}
	return "", false
}

// LoadLocation loads the standard library *time.Location for this ID.
// Accepts canonical IDs as well as "UTC" and "Etc/UTC".
// Unrecognized zone identifiers wrap ErrUnknownZone.
func (z ID) LoadLocation() (*time.Location, error) {
	if z == "UTC" || z == "Etc/UTC" {
		return time.UTC, nil
	}
	if !z.IsValid() {
		return nil, fmt.Errorf("%w %q", ErrUnknownZone, string(z))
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

// UnmarshalText implements encoding.TextUnmarshaler with validation. Unknown
// identifiers, including legacy aliases, wrap ErrUnknownZone and leave z unchanged.
func (z *ID) UnmarshalText(text []byte) error {
	// UTC identifiers have no geographic record in zone1970.tab.
	raw := strings.TrimSpace(string(text))
	if utc, ok := utcID(raw); ok {
		*z = utc
		return nil
	}
	canon, ok := lookupCanonicalID(ID(raw))
	if !ok {
		return fmt.Errorf("%w %q", ErrUnknownZone, string(text))
	}
	*z = canon
	return nil
}

// MarshalJSON implements json.Marshaler.
func (z ID) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(z))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (z *ID) UnmarshalJSON(data []byte) error {
	s, err := codec.DecodeJSONString(data, "timezone: invalid JSON")
	if err != nil {
		return err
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

type lowerMaps struct {
	byID      map[string]ID
	byAlias   map[string]ID
	byWindows map[string]string
}

var lowerIndex = lazy.Value[lowerMaps]{Build: func() lowerMaps {
	m := lowerMaps{
		byID:      make(map[string]ID, len(allZones)),
		byAlias:   make(map[string]ID, len(aliasToCanonical)),
		byWindows: make(map[string]string, len(windowsToIANA)),
	}
	for _, z := range allZones {
		m.byID[strings.ToLower(string(z.ID))] = z.ID
	}
	for _, row := range aliasToCanonical {
		m.byAlias[strings.ToLower(row.Key)] = row.Value
	}
	for _, row := range windowsToIANA {
		m.byWindows[strings.ToLower(row.Key)] = row.Key
	}
	return m
}}

func lookupCanonicalID(id ID) (ID, bool) {
	if _, ok := byID.Get(id); ok {
		return id, true
	}
	trimmed := strings.TrimSpace(string(id))
	if trimmed == "" {
		return "", false
	}
	if _, ok := byID.Get(ID(trimmed)); ok {
		return ID(trimmed), true
	}
	canon, ok := lowerIndex.Get().byID[textfold.LowerASCII(trimmed)]
	return canon, ok
}

// ByID returns the Zone matching the given canonical IANA timezone ID
// (case-insensitive).
func ByID(id ID) (Zone, bool) {
	canon, ok := lookupCanonicalID(id)
	if !ok {
		return Zone{}, false
	}
	idx, _ := byID.Get(canon)
	return cloneZone(allZones[idx]), true
}

// Canonical resolves an IANA timezone identifier (canonical or legacy alias from IANA
// backward, case-insensitive, e.g. "Asia/Calcutta" -> "Asia/Kolkata", "us/eastern" -> "America/New_York",
// "Europe/Kiev" -> "Europe/Kyiv") to its canonical ID.
func Canonical(id string) (ID, bool) {
	if _, ok := byID.Get(ID(id)); ok {
		return ID(id), true
	}
	if canon, ok := aliasToCanonical.Get(id); ok {
		return canon, true
	}
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", false
	}
	if _, ok := byID.Get(ID(trimmed)); ok {
		return ID(trimmed), true
	}
	if canon, ok := aliasToCanonical.Get(trimmed); ok {
		return canon, true
	}
	lower := textfold.LowerASCII(trimmed)
	idx := lowerIndex.Get()
	if canon, ok := idx.byID[lower]; ok {
		return canon, true
	}
	if canon, ok := idx.byAlias[lower]; ok {
		return canon, true
	}
	return "", false
}

// Resolve looks up a Zone by either its canonical IANA ID or a legacy IANA backward alias
// (case-insensitive).
func Resolve(id string) (Zone, bool) {
	canonical, ok := Canonical(id)
	if !ok {
		return Zone{}, false
	}
	idx, _ := byID.Get(canonical)
	return cloneZone(allZones[idx]), true
}

// IsAlias reports whether id is a recognized legacy IANA timezone alias (not a canonical ID),
// case-insensitively.
func IsAlias(id string) bool {
	if _, ok := aliasToCanonical.Get(id); ok {
		return true
	}
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return false
	}
	if _, ok := aliasToCanonical.Get(trimmed); ok {
		return true
	}
	_, ok := lowerIndex.Get().byAlias[textfold.LowerASCII(trimmed)]
	return ok
}

// Aliases returns a copy of all legacy IANA backward aliases that map to the given canonical ID.
func Aliases(id ID) []string {
	canon, ok := lookupCanonicalID(id)
	if !ok {
		return nil
	}
	aliases, _ := canonicalToAliases.Get(canon)
	return slices.Clone(aliases)
}

// FromWindows maps a Windows timezone name (e.g. "E. South America Standard Time",
// "Eastern Standard Time", "India Standard Time", "UTC") to its canonical IANA timezone
// ID using Unicode CLDR windowsZones.json. Matching is case-insensitive. When territory
// is supplied, the territory-specific mapping is preferred (falling back to the global
// "001" default). "UTC" maps to "Etc/UTC" (accepted by LoadLocation and Convert).
func FromWindows(name string, territory ...choros.Alpha2) (ID, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	winName := trimmed
	if _, ok := windowsToIANA.Get(winName); !ok {
		var found bool
		winName, found = lowerIndex.Get().byWindows[textfold.LowerASCII(trimmed)]
		if !found {
			return "", false
		}
	}
	if len(territory) > 0 {
		cc := string(textfold.Code(territory[0]))
		if cc != "" {
			if id, ok := windowsTerritoryToIANA.Get(winName + "|" + cc); ok {
				return id, true
			}
		}
	}
	id, ok := windowsToIANA.Get(winName)
	return id, ok
}

// ToWindows maps an IANA timezone ID (canonical or legacy alias, case-insensitive,
// including "UTC" and "Etc/UTC") to its primary Windows timezone name from Unicode
// CLDR windowsZones.json (e.g. "America/Sao_Paulo" -> "E. South America Standard Time").
func ToWindows(id ID) (string, bool) {
	raw := strings.TrimSpace(string(id))
	if _, ok := utcID(raw); ok {
		return "UTC", true
	}
	canon, ok := Canonical(raw)
	if !ok {
		return "", false
	}
	name, ok := ianaToWindows.Get(canon)
	return name, ok
}

// Nearest returns the canonical IANA timezone whose reference coordinates are closest
// to coords, along with the great-circle distance in kilometers.
// For nonfinite coordinates or values outside ±90° latitude and ±180°
// longitude, both return values are zero.
func Nearest(coords choros.Coordinates) (Zone, float64) {
	if !(math.Abs(coords.Latitude) <= 90 && math.Abs(coords.Longitude) <= 180) {
		return Zone{}, 0
	}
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
// Kosovo ("XK") is not in zone1970.tab; it is added as a curated supplement to
// Europe/Belgrade, which is its only zone. Its country coordinates are unchanged.
func ByCountry(country choros.Alpha2) []Zone {
	ids, _ := byCountry.Get(country)
	if ids == nil {
		ids, _ = byCountry.Get(choros.Alpha2(textfold.Code(string(country))))
	}
	if len(ids) == 0 {
		return nil
	}
	out := make([]Zone, len(ids))
	for i, id := range ids {
		idx, _ := byID.Get(id)
		out[i] = cloneZone(allZones[idx])
	}
	return out
}

// CountriesFor returns a copy of the ISO 3166-1 alpha-2 country codes overlapping the given timezone.
func CountriesFor(id ID) []choros.Alpha2 {
	canon, ok := lookupCanonicalID(id)
	if !ok {
		return nil
	}
	idx, _ := byID.Get(canon)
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
