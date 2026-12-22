package travel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/travel"
)

func TestTravel(t *testing.T) {
	br, ok := travel.ByCountry("BR")
	if !ok || br.DrivingSide != travel.DrivingRight || br.Voltage != 127 || br.Frequency != 60 || !slices.Contains(br.PlugTypes, "N") {
		t.Fatalf("unexpected BR travel info: %+v, ok=%v", br, ok)
	}
	for _, num := range []string{"190", "192", "193"} {
		if !slices.Contains(br.EmergencyNumbers, num) || !travel.IsEmergencyNumber("BR", num) {
			t.Errorf("expected %s to be emergency number in BR (got %v)", num, br.EmergencyNumbers)
		}
	}

	us, ok := travel.ByCountry("US")
	if !ok || !slices.Contains(us.EmergencyNumbers, "911") || !travel.IsEmergencyNumber("US", "911") {
		t.Fatalf("unexpected US emergency numbers: %+v", us)
	}
	if travel.IsEmergencyNumber("US", "190") || travel.IsEmergencyNumber("XX", "911") {
		t.Fatal("unexpected emergency match for non-emergency number or invalid country")
	}

	gb, ok := travel.ByCountry("GB")
	if !ok || gb.DrivingSide != travel.DrivingLeft || gb.Voltage != 230 || gb.Frequency != 50 || !slices.Contains(gb.PlugTypes, "G") {
		t.Fatalf("unexpected GB travel info: %+v, ok=%v", gb, ok)
	}
	if !slices.Contains(gb.EmergencyNumbers, "999") || !slices.Contains(gb.EmergencyNumbers, "112") {
		t.Fatalf("expected 112 and 999 in GB emergency numbers: %v", gb.EmergencyNumbers)
	}

	jp, ok := travel.ByCountry("JP")
	if !ok || jp.DrivingSide != travel.DrivingLeft || jp.Voltage != 100 || !slices.Contains(jp.EmergencyNumbers, "110") || !slices.Contains(jp.EmergencyNumbers, "119") {
		t.Fatalf("unexpected JP travel info: %+v, ok=%v", jp, ok)
	}

	// Defensive copy check on both PlugTypes and EmergencyNumbers.
	origPlug := br.PlugTypes[0]
	origEm := br.EmergencyNumbers[0]
	br.PlugTypes[0] = "Z"
	br.EmergencyNumbers[0] = "000"
	br2, _ := travel.ByCountry("BR")
	if br2.PlugTypes[0] != origPlug || br2.EmergencyNumbers[0] != origEm {
		t.Fatal("ByCountry mutated static catalog")
	}

	left := travel.ByDrivingSide(travel.DrivingLeft)
	if len(left) < 50 {
		t.Fatalf("expected >=50 left-driving entries, got %d", len(left))
	}
	if len(travel.ByDrivingSide(" LEFT ")) != len(left) {
		t.Fatal("expected ByDrivingSide to normalize case and whitespace")
	}

	typeN := travel.ByPlugType("n")
	if !slices.ContainsFunc(typeN, func(i travel.Info) bool { return i.Country == "BR" }) {
		t.Fatal("expected BR in ByPlugType(n)")
	}
	if len(travel.ByPlugType(travel.PlugN)) != len(typeN) {
		t.Fatal("ByPlugType(PlugN) mismatch with ByPlugType(n)")
	}

	all := travel.All()
	if len(all) < 235 {
		t.Fatalf("expected >=235 travel entries, got %d", len(all))
	}
	seqCount := 0
	for range travel.AllSeq() {
		seqCount++
	}
	if seqCount != len(all) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(all))
	}
	if _, ok := travel.ByCountry(" br "); !ok {
		t.Fatal("expected trimmed lowercase ByCountry")
	}
	if _, ok := travel.ByCountry("XX"); ok {
		t.Fatal("expected unknown ByCountry to fail")
	}
}

func FuzzIsEmergencyNumber(f *testing.F) {
	f.Add("BR", "190")
	f.Add("US", "911")
	f.Add("US", "9-1 1")
	f.Add("BR", "+190")
	f.Add("GB", "999")
	f.Add("XX", "112")
	f.Fuzz(func(t *testing.T, country, number string) {
		cc := choros.Alpha2(country)
		matched := travel.IsEmergencyNumber(cc, number)
		digits := strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(number)
		if matched != travel.IsEmergencyNumber(cc, digits) {
			t.Fatalf("separators changed the result for %q %q", country, number)
		}
		if matched && (digits == "" || strings.Trim(digits, "0123456789") != "") {
			t.Fatalf("accepted non-digit input %q", number)
		}
	})
}

func BenchmarkTravelByCountry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := travel.ByCountry("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}

func TestTravelInputBoundaries(t *testing.T) {
	if travel.ByDrivingSide("middle") != nil || travel.ByPlugType("Z") != nil {
		t.Error("unknown driving side or plug type returned entries")
	}
	if !travel.IsEmergencyNumber(" us ", "9-1\t1 ") {
		t.Error("expected normalized country and separators to match")
	}
	for _, raw := range []string{"", " -\t", "+911", "9110", "9.11", "911\n", "９１１"} {
		if travel.IsEmergencyNumber(choros.US, raw) {
			t.Errorf("unexpected match for %q", raw)
		}
	}
}

func TestReviewedPlugMappings(t *testing.T) {
	for country, want := range map[choros.Alpha2][]travel.PlugType{
		"KN": {"A", "B", "D", "G"},
		"OM": {"G"},
		"QA": {"G"},
		"RW": {"C", "E", "F", "G"},
		"VN": {"A", "C", "F"},
		"ZA": {"C", "M", "N"},
	} {
		info, ok := travel.ByCountry(country)
		if !ok || !slices.Equal(info.PlugTypes, want) {
			t.Errorf("%s plugs = %v, want %v", country, info.PlugTypes, want)
		}
		for letter := 'A'; letter <= 'O'; letter++ {
			plug := travel.PlugType(string(letter))
			found := slices.ContainsFunc(travel.ByPlugType(plug), func(i travel.Info) bool {
				return i.Country == country
			})
			if found != slices.Contains(want, plug) {
				t.Errorf("unexpected reverse lookup for %s and %s", country, plug)
			}
		}
	}
}
