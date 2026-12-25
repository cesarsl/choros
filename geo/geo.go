// Package geo provides country-level geographic topology and spatial queries:
// land border adjacency (Neighbors, SharesBorder, HasLandBorders), landlocked
// classification, inter-country great-circle distances and bearings, and
// nearest-country lookup.
package geo

import (
	"iter"
	"math"
	"slices"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

func normCountry(country choros.Alpha2) choros.Alpha2 {
	return textfold.CodeOr(country, choros.Alpha2.IsValid)
}

// Neighbors returns a sorted copy of the ISO 3166-1 alpha-2 codes of countries and
// territories that share a land border with country.
func Neighbors(country choros.Alpha2) []choros.Alpha2 {
	codes, _ := byCountry.Get(normCountry(country))
	return slices.Clone(codes)
}

// NeighborCountries returns full choros.Country entries for all land-border neighbors of country.
func NeighborCountries(country choros.Alpha2) []choros.Country {
	codes, _ := byCountry.Get(normCountry(country))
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
	codes, _ := byCountry.Get(normCountry(a))
	return slices.Contains(codes, normCountry(b))
}

// IsLandlocked reports whether country has no direct access to the open ocean.
func IsLandlocked(country choros.Alpha2) bool {
	_, ok := slices.BinarySearch(allLandlocked, normCountry(country))
	return ok
}

// HasLandBorders reports whether country shares at least one land border
// with another country or territory.
func HasLandBorders(country choros.Alpha2) bool {
	codes, _ := byCountry.Get(normCountry(country))
	return len(codes) > 0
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

// endpoints returns the reference coordinates of a and b, and false when either
// country is unknown or has none.
func endpoints(a, b choros.Alpha2) (from, to choros.Coordinates, ok bool) {
	ca, okA := choros.ByAlpha2(a)
	cb, okB := choros.ByAlpha2(b)
	from, to = ca.Coordinates, cb.Coordinates
	return from, to, okA && okB && hasCoords(from) && hasCoords(to)
}

// DistanceKm returns the great-circle distance in kilometers between the reference
// coordinates of countries a and b. Returns false if either country is unknown or
// lacks reference coordinates.
func DistanceKm(a, b choros.Alpha2) (float64, bool) {
	from, to, ok := endpoints(a, b)
	if !ok {
		return 0, false
	}
	return from.DistanceKm(to), true
}

// DistanceMiles returns the great-circle distance in statute miles between the reference
// coordinates of countries a and b. Returns false if either country is unknown or
// lacks reference coordinates.
func DistanceMiles(a, b choros.Alpha2) (float64, bool) {
	from, to, ok := endpoints(a, b)
	if !ok {
		return 0, false
	}
	return from.DistanceMiles(to), true
}

// Bearing returns the initial compass bearing in degrees [0, 360) from country a to country b.
// Returns false if either country is unknown or lacks reference coordinates.
func Bearing(a, b choros.Alpha2) (float64, bool) {
	from, to, ok := endpoints(a, b)
	if !ok {
		return 0, false
	}
	return from.Bearing(to), true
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
