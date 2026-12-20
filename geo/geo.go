// Package geo provides country-level geographic topology and spatial queries:
// land border adjacency (Neighbors, SharesBorder), landlocked/island classification,
// inter-country great-circle distances and bearings, and nearest-country lookup.
package geo

import (
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
)

func normCountry(country choros.Alpha2) choros.Alpha2 {
	if country.IsValid() {
		return country
	}
	return choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))
}

// Neighbors returns a sorted copy of the ISO 3166-1 alpha-2 codes of countries and
// territories that share a land border with country.
func Neighbors(country choros.Alpha2) []choros.Alpha2 {
	return slices.Clone(byCountry[normCountry(country)])
}

// NeighborCountries returns full choros.Country entries for all land-border neighbors of country.
func NeighborCountries(country choros.Alpha2) []choros.Country {
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	out := make([]choros.Country, 0, len(codes))
	for _, a2 := range codes {
		if c, ok := choros.ByAlpha2(a2); ok {
			out = append(out, c)
		}
	}
	return out
}

// SharesBorder reports whether countries a and b share a land border.
func SharesBorder(a, b choros.Alpha2) bool {
	return slices.Contains(byCountry[normCountry(a)], normCountry(b))
}

// IsLandlocked reports whether country has no direct access to the open ocean.
func IsLandlocked(country choros.Alpha2) bool {
	return landlockedSet[normCountry(country)]
}

// IsIsland reports whether country is a recognized country/territory with no land borders.
// Note: this tests borderlessness rather than island geography, so territories on shared
// islands (e.g. GB, IE, ID, CY) return false while borderless continents (AU, AQ) return true.
func IsIsland(country choros.Alpha2) bool {
	c := normCountry(country)
	return c.IsValid() && len(byCountry[c]) == 0
}

// Landlocked returns a sorted copy of all landlocked country/territory codes.
func Landlocked() []choros.Alpha2 {
	return slices.Clone(allLandlocked)
}

// LandlockedSeq returns an iterator over all landlocked country/territory codes.
func LandlockedSeq() iter.Seq[choros.Alpha2] {
	return func(yield func(choros.Alpha2) bool) {
		for _, a2 := range allLandlocked {
			if !yield(a2) {
				return
			}
		}
	}
}

func hasCoords(c choros.Coordinates) bool {
	return c.Latitude != 0 || c.Longitude != 0
}

// DistanceKm returns the great-circle distance in kilometers between the reference
// coordinates of countries a and b. Returns false if either country is unknown or
// lacks reference coordinates.
func DistanceKm(a, b choros.Alpha2) (float64, bool) {
	ca, okA := choros.ByAlpha2(a)
	cb, okB := choros.ByAlpha2(b)
	if !okA || !okB || !hasCoords(ca.Coordinates) || !hasCoords(cb.Coordinates) {
		return 0, false
	}
	return ca.Coordinates.DistanceKm(cb.Coordinates), true
}

// DistanceMiles returns the great-circle distance in statute miles between the reference
// coordinates of countries a and b. Returns false if either country is unknown or
// lacks reference coordinates.
func DistanceMiles(a, b choros.Alpha2) (float64, bool) {
	ca, okA := choros.ByAlpha2(a)
	cb, okB := choros.ByAlpha2(b)
	if !okA || !okB || !hasCoords(ca.Coordinates) || !hasCoords(cb.Coordinates) {
		return 0, false
	}
	return ca.Coordinates.DistanceMiles(cb.Coordinates), true
}

// Bearing returns the initial compass bearing in degrees [0, 360) from country a to country b.
// Returns false if either country is unknown or lacks reference coordinates.
func Bearing(a, b choros.Alpha2) (float64, bool) {
	ca, okA := choros.ByAlpha2(a)
	cb, okB := choros.ByAlpha2(b)
	if !okA || !okB || !hasCoords(ca.Coordinates) || !hasCoords(cb.Coordinates) {
		return 0, false
	}
	return ca.Coordinates.Bearing(cb.Coordinates), true
}

// Nearest returns the country or territory whose reference coordinates are closest
// to coords, along with the great-circle distance in kilometers.
func Nearest(coords choros.Coordinates) (choros.Country, float64) {
	return choros.Nearest(coords)
}
