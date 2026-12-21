package geo_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/geo"
)

func TestBordersAndTopology(t *testing.T) {
	br := geo.Neighbors("BR")
	if len(br) != 10 {
		t.Fatalf("expected 10 land neighbors for BR, got %d: %v", len(br), br)
	}
	for _, want := range []choros.Alpha2{"AR", "BO", "CO", "GF", "GY", "PE", "PY", "SR", "UY", "VE"} {
		if !geo.SharesBorder("BR", want) || !geo.SharesBorder(want, "BR") {
			t.Errorf("expected symmetric border BR <-> %s", want)
		}
	}
	if geo.SharesBorder("BR", "CL") || geo.SharesBorder("BR", "EC") {
		t.Fatal("BR does not share a land border with CL or EC")
	}

	// Full graph symmetry & validity invariant across all countries.
	for c := range choros.AllSeq() {
		for _, n := range geo.Neighbors(c.Alpha2) {
			if !n.IsValid() {
				t.Errorf("invalid neighbor %q for %s", n, c.Alpha2)
			}
			if !geo.SharesBorder(n, c.Alpha2) {
				t.Errorf("asymmetric border: %s -> %s without reverse edge", c.Alpha2, n)
			}
		}
	}

	// Landlocked & Island checks.
	for _, ll := range []choros.Alpha2{"CH", "AT", "BO", "PY", "NP", "ET", "KZ", "XK"} {
		if !geo.IsLandlocked(ll) {
			t.Errorf("expected %s to be landlocked", ll)
		}
	}
	for _, coastal := range []choros.Alpha2{"BR", "US", "JP", "GB"} {
		if geo.IsLandlocked(coastal) {
			t.Errorf("did not expect %s to be landlocked", coastal)
		}
	}
	for _, borderless := range []choros.Alpha2{"JP", "IS", "AU", "NZ", "MG", "CU"} {
		if geo.HasLandBorders(borderless) {
			t.Errorf("did not expect %s to have land borders", borderless)
		}
	}
	if !geo.HasLandBorders("GB") || !geo.HasLandBorders("BR") || geo.HasLandBorders("XX") {
		t.Fatal("unexpected HasLandBorders result for GB, BR, or XX")
	}

	// LandlockedSeq parity.
	llAll := geo.Landlocked()
	llSeq := slices.Collect(geo.LandlockedSeq())
	if !slices.Equal(llAll, llSeq) || len(llAll) < 40 {
		t.Fatalf("Landlocked/LandlockedSeq mismatch: len=%d vs %d", len(llAll), len(llSeq))
	}

	// Defensive copy check.
	n1 := geo.Neighbors("US")
	n1[0] = "ZZ"
	if geo.Neighbors("US")[0] == "ZZ" {
		t.Fatal("Neighbors mutated static catalog")
	}

	// NeighborCountries check.
	usNeighbors := geo.NeighborCountries("US")
	if len(usNeighbors) != 2 {
		t.Fatalf("expected 2 NeighborCountries for US, got %d", len(usNeighbors))
	}
}

func TestSpatialCalculations(t *testing.T) {
	// Distance between London (GB) and Paris (FR) capitals/zone coords ~ 340 km.
	km, ok := geo.DistanceKm("GB", "FR")
	if !ok || km < 200 || km > 600 {
		t.Fatalf("DistanceKm(GB, FR) = %.1f, ok=%v", km, ok)
	}
	mi, ok := geo.DistanceMiles("GB", "FR")
	if !ok || mi < 120 || mi > 400 {
		t.Fatalf("DistanceMiles(GB, FR) = %.1f, ok=%v", mi, ok)
	}
	if _, ok := geo.DistanceKm("XX", "BR"); ok {
		t.Fatal("expected ok=false for invalid country")
	}
	// Territories without reference coordinates (0, 0) must return ok=false.
	if _, ok := geo.DistanceKm(choros.BV, choros.US); ok {
		t.Fatal("expected ok=false for DistanceKm with zero-coordinate territory BV")
	}
	if _, ok := geo.DistanceMiles(choros.HM, choros.AU); ok {
		t.Fatal("expected ok=false for DistanceMiles with zero-coordinate territory HM")
	}
	if _, ok := geo.Bearing(choros.BV, choros.NO); ok {
		t.Fatal("expected ok=false for Bearing with zero-coordinate territory BV")
	}

	// Bearing from equator/prime meridian due east -> 90 deg, due north -> 0 deg.
	origin := choros.Coordinates{Latitude: 0, Longitude: 0}
	north := choros.Coordinates{Latitude: 10, Longitude: 0}
	east := choros.Coordinates{Latitude: 0, Longitude: 10}
	if b := origin.Bearing(north); b > 0.1 && b < 359.9 {
		t.Errorf("Bearing due north = %.2f, want ~0", b)
	}
	if b := origin.Bearing(east); b < 89.9 || b > 90.1 {
		t.Errorf("Bearing due east = %.2f, want ~90", b)
	}

	// Nearest to Tokyo coordinates -> JP, and BR coordinates -> BR.
	nearest, dist := geo.Nearest(choros.Coordinates{Latitude: 35.6762, Longitude: 139.6503})
	if nearest.Alpha2 != "JP" || dist > 50 {
		t.Fatalf("Nearest(Tokyo) = %s (%.1f km), want JP", nearest.Alpha2, dist)
	}
	br, _ := choros.ByAlpha2(choros.BR)
	if nearestBR, d := geo.Nearest(br.Coordinates); nearestBR.Alpha2 != choros.BR || d > 0.01 {
		t.Fatalf("Nearest(BR.Coordinates) = %s (%.4f km)", nearestBR.Alpha2, d)
	}
}

func BenchmarkNeighbors(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if len(geo.Neighbors("BR")) != 10 {
			b.Fatal("expected 10 neighbors")
		}
	}
}

func BenchmarkNearest(b *testing.B) {
	coords := choros.Coordinates{Latitude: 35.6762, Longitude: 139.6503}
	b.ReportAllocs()
	for b.Loop() {
		geo.Nearest(coords)
	}
}

func TestNearestReturnsIndependentCountry(t *testing.T) {
	coords := choros.Coordinates{Latitude: 35.6762, Longitude: 139.6503}
	first, _ := geo.Nearest(coords)
	first.Currencies[0] = ""
	second, _ := geo.Nearest(coords)
	if second.Alpha2 != choros.JP || second.Currencies[0] != "JPY" {
		t.Fatalf("unexpected country after modifying first result: %+v", second)
	}
}
