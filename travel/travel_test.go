package travel_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros/travel"
)

func TestTravel(t *testing.T) {
	br, ok := travel.ByCountry("BR")
	if !ok || br.DrivingSide != travel.DrivingRight || br.Voltage != 127 || br.Frequency != 60 || !slices.Contains(br.PlugTypes, "N") {
		t.Fatalf("unexpected BR travel info: %+v, ok=%v", br, ok)
	}

	gb, ok := travel.ByCountry("GB")
	if !ok || gb.DrivingSide != travel.DrivingLeft || gb.Voltage != 230 || gb.Frequency != 50 || !slices.Contains(gb.PlugTypes, "G") {
		t.Fatalf("unexpected GB travel info: %+v, ok=%v", gb, ok)
	}

	jp, ok := travel.ByCountry("JP")
	if !ok || jp.DrivingSide != travel.DrivingLeft || jp.Voltage != 100 {
		t.Fatalf("unexpected JP travel info: %+v, ok=%v", jp, ok)
	}

	// Defensive copy check.
	orig := br.PlugTypes[0]
	br.PlugTypes[0] = "Z"
	br2, _ := travel.ByCountry("BR")
	if br2.PlugTypes[0] != orig {
		t.Fatal("ByCountry mutated static catalog")
	}

	left := travel.ByDrivingSide(travel.DrivingLeft)
	if len(left) < 50 {
		t.Fatalf("expected >=50 left-driving entries, got %d", len(left))
	}

	typeN := travel.ByPlugType("n")
	if !slices.ContainsFunc(typeN, func(i travel.Info) bool { return i.Country == "BR" }) {
		t.Fatal("expected BR in ByPlugType(n)")
	}

	all := travel.All()
	if len(all) < 230 {
		t.Fatalf("expected >=230 travel entries, got %d", len(all))
	}
}

func BenchmarkTravelByCountry(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := travel.ByCountry("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}
