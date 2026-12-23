package timezone_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/timezone"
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
	if utc, err := timezone.ID("UTC").LoadLocation(); err != nil || utc.String() != "UTC" {
		t.Fatalf("LoadLocation(UTC) = %v, err=%v", utc, err)
	}
	if _, err := timezone.ID("Mars/Olympus_Mons").LoadLocation(); !errors.Is(err, timezone.ErrUnknownZone) {
		t.Fatalf("LoadLocation(invalid) err = %v, want ErrUnknownZone", err)
	}

	// Case-insensitive lookups and unmarshaling normalize to canonical ID.
	if spLower, ok := timezone.ByID("america/sao_paulo"); !ok || spLower.ID != "America/Sao_Paulo" {
		t.Fatalf("ByID(america/sao_paulo) = (%+v, %v)", spLower, ok)
	}
	if canon, ok := timezone.Canonical("us/eastern"); !ok || canon != "America/New_York" {
		t.Fatalf("Canonical(us/eastern) = (%q, %v)", canon, ok)
	}
	if res, ok := timezone.Resolve("asia/calcutta"); !ok || res.ID != "Asia/Kolkata" {
		t.Fatalf("Resolve(asia/calcutta) = (%+v, %v)", res, ok)
	}
	if !timezone.IsAlias("us/eastern") || timezone.IsAlias("america/sao_paulo") {
		t.Fatal("unexpected case-insensitive IsAlias result")
	}
	if len(timezone.Aliases("america/sao_paulo")) == 0 {
		t.Fatal("expected Aliases(america/sao_paulo) to match case-insensitively")
	}
	if !slices.Contains(timezone.CountriesFor("europe/zurich"), "CH") {
		t.Fatal("expected CountriesFor(europe/zurich) to match case-insensitively")
	}
	var normID timezone.ID
	if err := json.Unmarshal([]byte(`"america/new_york"`), &normID); err != nil || normID != "America/New_York" {
		t.Fatalf("case-insensitive JSON unmarshal = %q, err=%v", normID, err)
	}

	brZones := timezone.ByCountry(choros.Alpha2("BR"))
	if len(brZones) < 10 {
		t.Fatalf("expected >=10 timezones for BR, got %d", len(brZones))
	}

	zurichCountries := timezone.CountriesFor("Europe/Zurich")
	if !slices.Contains(zurichCountries, "CH") || !slices.Contains(zurichCountries, "DE") || !slices.Contains(zurichCountries, "LI") {
		t.Fatalf("unexpected Europe/Zurich countries: %v", zurichCountries)
	}

	var id timezone.ID
	if err := json.Unmarshal([]byte(`"America/New_York"`), &id); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if id != "America/New_York" || !id.IsValid() {
		t.Fatalf("unexpected ID %q", id)
	}
	if err := json.Unmarshal([]byte(`"Mars/Olympus_Mons"`), &id); err == nil {
		t.Fatal("expected error for invalid ZoneID")
	}

	all := timezone.All()
	if len(all) < 300 {
		t.Fatalf("expected >=300 canonical IANA timezones, got %d", len(all))
	}
	seqCount := 0
	for range timezone.AllSeq() {
		seqCount++
	}
	if seqCount != len(all) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(all))
	}

	// Legacy IANA backward aliases & canonicalization.
	aliasTests := []struct {
		alias string
		want  timezone.ID
	}{
		{"Asia/Calcutta", "Asia/Kolkata"},
		{"US/Eastern", "America/New_York"},
		{"Europe/Kiev", "Europe/Kyiv"},
		{"America/Buenos_Aires", "America/Argentina/Buenos_Aires"},
		{"Brazil/East", "America/Sao_Paulo"},
	}
	for _, tc := range aliasTests {
		if !timezone.IsAlias(tc.alias) {
			t.Errorf("expected IsAlias(%q) == true", tc.alias)
		}
		canon, ok := timezone.Canonical(tc.alias)
		if !ok || canon != tc.want {
			t.Errorf("Canonical(%q) = (%q, %v), want %q", tc.alias, canon, ok, tc.want)
		}
		resolved, ok := timezone.Resolve(tc.alias)
		if !ok || resolved.ID != tc.want {
			t.Errorf("Resolve(%q) = (%q, %v), want %q", tc.alias, resolved.ID, ok, tc.want)
		}
		if !slices.Contains(timezone.Aliases(tc.want), tc.alias) {
			t.Errorf("Aliases(%q) missing %q", tc.want, tc.alias)
		}
		if !slices.Contains(timezone.Aliases(" "+tc.want+" "), tc.alias) {
			t.Errorf("Aliases(padded %q) missing %q", tc.want, tc.alias)
		}
	}
	if timezone.IsAlias("America/Sao_Paulo") {
		t.Fatal("canonical zone must not report IsAlias == true")
	}
	if canon, ok := timezone.Canonical("America/Sao_Paulo"); !ok || canon != "America/Sao_Paulo" {
		t.Fatalf("Canonical(canonical) = (%q, %v)", canon, ok)
	}

	// Nearest timezone lookup (São Paulo coordinates).
	nearest, dist := timezone.Nearest(choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333})
	if nearest.ID != "America/Sao_Paulo" || dist > 20 {
		t.Fatalf("Nearest(SP) = %s (%.1f km), want America/Sao_Paulo", nearest.ID, dist)
	}
}

func TestTimezoneAppendTextAndSQL(t *testing.T) {
	var (
		_ sql.Scanner   = (*timezone.ID)(nil)
		_ driver.Valuer = timezone.ID("")
	)
	got, err := timezone.ID("America/Sao_Paulo").AppendText([]byte("tz:"))
	if err != nil || string(got) != "tz:America/Sao_Paulo" {
		t.Fatalf("AppendText = %q, err=%v", got, err)
	}
	var z timezone.ID
	if err := z.Scan("America/New_York"); err != nil || z != "America/New_York" {
		t.Fatalf("Scan(string) = %q, err=%v", z, err)
	}
	if err := z.Scan([]byte("Europe/Zurich")); err != nil || z != "Europe/Zurich" {
		t.Fatalf("Scan([]byte) = %q, err=%v", z, err)
	}
	if v, err := z.Value(); err != nil || v != "Europe/Zurich" {
		t.Fatalf("Value() = %v, err=%v", v, err)
	}
	if err := z.Scan(nil); err == nil {
		t.Fatal("expected error scanning nil")
	}
	if err := z.Scan("Mars/Olympus_Mons"); err == nil {
		t.Fatal("expected error scanning invalid zone")
	}
}

func BenchmarkTimezoneByID(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := timezone.ByID("America/Sao_Paulo"); !ok {
			b.Fatal("expected America/Sao_Paulo")
		}
	}
}

func TestWindowsZones(t *testing.T) {
	tests := []struct {
		win       string
		territory choros.Alpha2
		want      timezone.ID
	}{
		{"E. South America Standard Time", "", "America/Sao_Paulo"},
		{"e. south america standard time", "", "America/Sao_Paulo"},
		{"India Standard Time", "", "Asia/Kolkata"},
		{"Eastern Standard Time", "", "America/New_York"},
		{"Eastern Standard Time", choros.CA, "America/Toronto"},
		{"Alaskan Standard Time", "", "America/Anchorage"},
		{"UTC", "", "Etc/UTC"},
	}
	for _, tc := range tests {
		var got timezone.ID
		var ok bool
		if tc.territory == "" {
			got, ok = timezone.FromWindows(tc.win)
		} else {
			got, ok = timezone.FromWindows(tc.win, tc.territory)
		}
		if !ok || got != tc.want {
			t.Errorf("FromWindows(%q, %q) = (%q, %v), want %q", tc.win, tc.territory, got, ok, tc.want)
		}
	}
	if _, ok := timezone.FromWindows("Not A Real Zone"); ok {
		t.Fatal("expected unknown Windows zone to fail")
	}
	if _, ok := timezone.FromWindows("   "); ok {
		t.Fatal("expected blank Windows zone to fail")
	}

	revTests := map[timezone.ID]string{
		"America/Sao_Paulo": "E. South America Standard Time",
		"Asia/Kolkata":      "India Standard Time",
		"Asia/Calcutta":     "India Standard Time",
		"America/New_York":  "Eastern Standard Time",
		"america/new_york":  "Eastern Standard Time",
		"UTC":               "UTC",
		"Etc/UTC":           "UTC",
	}
	for id, want := range revTests {
		if got, ok := timezone.ToWindows(id); !ok || got != want {
			t.Errorf("ToWindows(%q) = (%q, %v), want %q", id, got, ok, want)
		}
	}
	if _, ok := timezone.ToWindows("Mars/Olympus_Mons"); ok {
		t.Fatal("expected unknown IANA zone to fail ToWindows")
	}
}

func TestUTCIdentifiers(t *testing.T) {
	win, ok := timezone.FromWindows("UTC")
	if !ok || win != "Etc/UTC" {
		t.Fatalf("FromWindows(UTC) = (%q, %v)", win, ok)
	}
	for _, id := range []timezone.ID{"UTC", win} {
		if !id.IsValid() {
			t.Errorf("%q should be valid", id)
		}
		data, err := json.Marshal(id)
		if err != nil {
			t.Fatal(err)
		}
		var got timezone.ID
		if err := json.Unmarshal(data, &got); err != nil || got != id {
			t.Errorf("JSON round trip of %q = (%q, %v)", id, got, err)
		}
		if _, ok := timezone.ByID(id); ok || len(timezone.CountriesFor(id)) != 0 {
			t.Errorf("unexpected geographical data for %q", id)
		}
	}
	var got timezone.ID
	if err := got.Scan(" etc/utc "); err != nil || got != win {
		t.Errorf("Scan = (%q, %v)", got, err)
	}
}

func TestIDCodecErrors(t *testing.T) {
	var id timezone.ID
	if err := id.UnmarshalJSON([]byte(`"etc/utc"`)); err != nil {
		t.Fatal(err)
	}
	if data, err := id.MarshalJSON(); err != nil || string(data) != `"Etc/UTC"` {
		t.Fatalf("encoded ID = %s, err=%v", data, err)
	}
	if text, err := id.MarshalText(); err != nil || string(text) != "Etc/UTC" {
		t.Fatalf("text ID = %s, err=%v", text, err)
	}
	for _, input := range []string{"42", `" "`, `"Unknown/Place"`} {
		if err := id.UnmarshalJSON([]byte(input)); err == nil || id != "Etc/UTC" {
			t.Errorf("decoding %s left %q, err=%v", input, id, err)
		}
	}
	if err := id.Scan(nil); err == nil || id != "Etc/UTC" {
		t.Errorf("scanning NULL left %q, err=%v", id, err)
	}
}

func TestUnknownZoneUnmarshalErrors(t *testing.T) {
	const start = timezone.ID("Europe/Zurich")
	for _, input := range []string{"Mars/Olympus_Mons", "Asia/Calcutta"} {
		id := start
		err := id.UnmarshalText([]byte(input))
		if !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("UnmarshalText(%q) err = %v, want ErrUnknownZone", input, err)
		}
		if err != nil && strings.Contains(err.Error(), "timezone: timezone:") {
			t.Errorf("UnmarshalText(%q) duplicated prefix: %v", input, err)
		}
		if id != start {
			t.Errorf("UnmarshalText(%q) changed receiver to %q", input, id)
		}

		id = start
		err = id.UnmarshalJSON([]byte(`"` + input + `"`))
		if !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("UnmarshalJSON(%q) err = %v, want ErrUnknownZone", input, err)
		}
		if err != nil && strings.Contains(err.Error(), "timezone: timezone:") {
			t.Errorf("UnmarshalJSON(%q) duplicated prefix: %v", input, err)
		}
		if id != start {
			t.Errorf("UnmarshalJSON(%q) changed receiver to %q", input, id)
		}

		id = start
		err = id.Scan(input)
		if !errors.Is(err, timezone.ErrUnknownZone) {
			t.Errorf("Scan(%q) err = %v, want ErrUnknownZone", input, err)
		}
		if err != nil && strings.Contains(err.Error(), "timezone: timezone:") {
			t.Errorf("Scan(%q) duplicated prefix: %v", input, err)
		}
		if id != start {
			t.Errorf("Scan(%q) changed receiver to %q", input, id)
		}
	}
}

func TestByCountryKosovoSupplement(t *testing.T) {
	zones := timezone.ByCountry("XK")
	if len(zones) != 1 || zones[0].ID != "Europe/Belgrade" {
		t.Fatalf("ByCountry(XK) = %v, want [Europe/Belgrade]", zones)
	}
	if got := timezone.ByCountry("xk"); len(got) != 1 || got[0].ID != "Europe/Belgrade" {
		t.Fatalf("ByCountry(xk) = %v, want [Europe/Belgrade]", got)
	}
	if got := timezone.CountriesFor("Europe/Belgrade"); !slices.Contains(got, "XK") || got[len(got)-1] != "XK" {
		t.Fatalf("CountriesFor(Europe/Belgrade) = %v, want XK appended last", got)
	}
}
