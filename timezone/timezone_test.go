package timezone_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/timezone"
)

func TestTimezones(t *testing.T) {
	sp, ok := timezone.ByID("America/Sao_Paulo")
	if !ok {
		t.Fatal("expected America/Sao_Paulo")
	}
	if !slices.Contains(sp.Countries, "BR") {
		t.Fatalf("expected BR in America/Sao_Paulo countries: %v", sp.Countries)
	}
	if sp.Coordinates.Latitude == 0 && sp.Coordinates.Longitude == 0 {
		t.Fatal("expected non-zero coordinates for America/Sao_Paulo")
	}

	loc, err := sp.ID.LoadLocation()
	if err != nil || loc.String() != "America/Sao_Paulo" {
		t.Fatalf("LoadLocation() = %v, err=%v", loc, err)
	}

	brZones := timezone.ByCountry(choros.Alpha2("BR"))
	if len(brZones) < 10 {
		t.Fatalf("expected >=10 timezones for BR, got %d", len(brZones))
	}

	zurichCountries := timezone.CountriesFor("Europe/Zurich")
	if !slices.Contains(zurichCountries, "CH") || !slices.Contains(zurichCountries, "DE") || !slices.Contains(zurichCountries, "LI") {
		t.Fatalf("unexpected Europe/Zurich countries: %v", zurichCountries)
	}

	var id timezone.ZoneID
	if err := json.Unmarshal([]byte(`"America/New_York"`), &id); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if id != "America/New_York" || !id.IsValid() {
		t.Fatalf("unexpected ZoneID %q", id)
	}
	if err := json.Unmarshal([]byte(`"Mars/Olympus_Mons"`), &id); err == nil {
		t.Fatal("expected error for invalid ZoneID")
	}

	all := timezone.All()
	if len(all) < 300 {
		t.Fatalf("expected >=300 canonical IANA timezones, got %d", len(all))
	}
}

func BenchmarkTimezoneByID(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := timezone.ByID("America/Sao_Paulo"); !ok {
			b.Fatal("expected America/Sao_Paulo")
		}
	}
}
