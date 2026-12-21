// Package geo provides country-level geographic topology and spatial queries:
// land border adjacency (Neighbors, SharesBorder, HasLandBorders), landlocked
// classification, inter-country great-circle distances and bearings, and
// nearest-country lookup.
package geo

import (
	"iter"
	"math"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

func normCountry(country choros.Alpha2) choros.Alpha2 {
	if country.IsValid() {
		return country
	}
	return choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))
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

// HasLandBorders reports whether country shares at least one land border
// with another country or territory.
func HasLandBorders(country choros.Alpha2) bool {
	return len(byCountry[normCountry(country)]) > 0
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

type referencePoint struct {
	code   choros.Alpha2
	coords choros.Coordinates
}

// Keep only the fields used by the distance scan. ByAlpha2 copies the winner.
var referencePoints = lazy.Value[[]referencePoint]{Build: func() []referencePoint {
	var points []referencePoint
	for c := range choros.AllSeq() {
		if hasCoords(c.Coordinates) {
			points = append(points, referencePoint{c.Alpha2, c.Coordinates})
		}
	}
	return points
}}

// Nearest returns the country or territory whose reference coordinates are closest
// to coords, along with the great-circle distance in kilometers.
// For nonfinite coordinates or values outside ±90° latitude and ±180°
// longitude, both return values are zero.
func Nearest(coords choros.Coordinates) (choros.Country, float64) {
	if !(math.Abs(coords.Latitude) <= 90 && math.Abs(coords.Longitude) <= 180) {
		return choros.Country{}, 0
	}
	var best choros.Alpha2
	bestDist := math.MaxFloat64
	for _, point := range referencePoints.Get() {
		if d := coords.DistanceKm(point.coords); d < bestDist {
			bestDist = d
			best = point.code
		}
	}
	country, ok := choros.ByAlpha2(best)
	if !ok {
		return choros.Country{}, 0
	}
	return country, bestDist
}
