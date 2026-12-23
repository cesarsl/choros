package search_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/search"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
)

func TestCountries(t *testing.T) {
	for q, want := range map[string]choros.Alpha2{
		"Amerika Syarikat": choros.US, "சிங்கப்பூர்": choros.SG,
		" brasil ": choros.BR, "Deutschland": choros.DE, "sao tome": choros.ST, "🇯🇵": choros.JP, "+55": choros.BR,
		"Brazli": choros.BR, "Brazl": choros.BR, "Brrazil": choros.BR, "Brazyl": choros.BR,
		"br": choros.BR, "bRa": choros.BR, "076": choros.BR, "Brazilian": choros.BR, "日本": choros.JP,
		"cote d ivoire": choros.CI, "São Tomé": choros.ST, "Tu\u0308rkiye": choros.TR,
		".uk": choros.GB, ".br": choros.BR, "KSA": choros.SA, "RSA": choros.ZA, "SUI": choros.CH,
		"Ελλάδα": choros.GR, "Magyarország": choros.HU, "Ísland": choros.IS, "Hrvatska": choros.HR, "Česko": choros.CZ,
		"टोंगा": choros.TO, "टोगो": choros.TG, "இந்தியா": choros.IN,
	} {
		got := search.Countries(q)
		if len(got) == 0 || got[0].Alpha2 != want {
			t.Errorf("%q: want %s first, got %v", q, want, codes(got))
		}
	}
	// BRN collides between Brunei (ISO alpha-3) and Bahrain (IOC); both must be returned with ISO alpha-3 first.
	if brn := codes(search.Countries("BRN")); !slices.Equal(brn, []choros.Alpha2{choros.BN, choros.BH}) {
		t.Errorf("Countries(BRN) = %v, want [BN BH]", brn)
	}
	for _, q := range []string{"", "  ", "!?", "🇿🇿", "+999", "zzzzzzzzzz"} {
		if got := search.Countries(q); got != nil {
			t.Errorf("%q matched %v", q, codes(got))
		}
	}
}

func codes(list []choros.Country) []choros.Alpha2 {
	var out []choros.Alpha2
	for _, c := range list {
		out = append(out, c.Alpha2)
	}
	return out
}

func TestRanking(t *testing.T) {
	shared := codes(search.Countries("+1"))
	if len(shared) != 25 || !slices.Contains(shared, choros.US) || !slices.Contains(shared, choros.CA) || !slices.Contains(shared, choros.DO) || !slices.IsSorted(shared) {
		t.Fatal(shared)
	}
	got := codes(search.Countries("guinea"))
	if len(got) < 3 || got[0] != choros.GN {
		t.Fatal(got)
	}
	if !slices.Equal(got, codes(search.Countries("GUINEA"))) {
		t.Fatal("unstable ordering")
	}
	slices.Sort(got)
	if len(slices.Compact(got)) != len(got) {
		t.Fatal("duplicate match")
	}
	br := search.Countries("brasil")[0]
	br.CallingCodes[0] = "999"
	if search.Countries("brasil")[0].CallingCodes[0] != "55" {
		t.Fatal("mutated result")
	}
}

func BenchmarkCountries(b *testing.B) {
	search.Countries("Brasil")
	for b.Loop() {
		search.Countries("Brazli")
	}
}

func TestCurrencies(t *testing.T) {
	for q, want := range map[string]currency.Code{
		"brl":             currency.BRL,
		"986":             currency.BRL,
		"R$":              currency.BRL,
		"r$":              currency.BRL,
		"us$":             currency.USD,
		"€":               currency.EUR,
		"Real brasileiro": currency.BRL,
		"சிங்கப்பூர் டாலர்": currency.SGD,
		"dolar americano":  currency.USD,
		"日本円":              currency.JPY,
		"euor":             currency.EUR,
		"Bolivar Soberano": currency.VES,
		"libra esterlina":  currency.GBP,
	} {
		got := search.Currencies(q)
		if len(got) == 0 || got[0].Code != want {
			var gotCodes []currency.Code
			for _, c := range got {
				gotCodes = append(gotCodes, c.Code)
			}
			t.Errorf("Currencies(%q): want %s first, got %v", q, want, gotCodes)
		}
	}
	if shared := search.Currencies("$"); len(shared) < 5 || shared[0].Code != currency.USD {
		t.Fatalf("expected USD first among multiple currencies for $, got %+v", shared)
	}
	if pounds := search.Currencies("£"); len(pounds) == 0 || pounds[0].Code != currency.GBP {
		t.Fatalf("expected GBP first for £, got %+v", pounds)
	}
	// Defensive copy check.
	brl := search.Currencies("BRL")[0]
	brl.Countries[0] = choros.US
	if search.Currencies("BRL")[0].Countries[0] != choros.BR {
		t.Fatal("mutated currency result")
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Currencies(q); got != nil {
			t.Errorf("Currencies(%q) matched %v", q, got)
		}
	}
}

func TestSubdivisions(t *testing.T) {
	if got := search.Subdivisions("br-sp"); len(got) != 1 || got[0].Code != "BR-SP" {
		t.Fatalf("Subdivisions(br-sp) = %+v", got)
	}
	if got := search.Subdivisions("SP", choros.BR); len(got) != 1 || got[0].Code != "BR-SP" {
		t.Fatalf("Subdivisions(SP, BR) = %+v", got)
	}
	if got := search.Subdivisions("CA", choros.US); len(got) != 1 || got[0].Code != "US-CA" {
		t.Fatalf("Subdivisions(CA, US) = %+v", got)
	}
	if got := search.Subdivisions("US-CA", choros.BR); got != nil {
		t.Fatalf("Subdivisions(US-CA, BR) = %+v, want nil", got)
	}
	if got := search.Subdivisions("São Paulo"); len(got) == 0 || got[0].Code != "BR-SP" {
		t.Fatalf("Subdivisions(São Paulo) = %+v", got)
	}
	if got := search.Subdivisions("sao paulo", choros.BR); len(got) == 0 || got[0].Code != "BR-SP" {
		t.Fatalf("Subdivisions(sao paulo, BR) = %+v", got)
	}
	if got := search.Subdivisions("Cataluña", choros.ES); len(got) == 0 || got[0].Code != "ES-CT" {
		t.Fatalf("Subdivisions(Cataluña, ES) = %+v", got)
	}
	if got := search.Subdivisions("Californai", choros.US); len(got) == 0 || got[0].Code != "US-CA" {
		t.Fatalf("Subdivisions(Californai, US) = %+v", got)
	}
	if got := search.Subdivisions("Georgia", choros.US); len(got) != 1 || got[0].Code != "US-GA" {
		t.Fatalf("Subdivisions(Georgia, US) = %+v", got)
	}
	// Matches libaddressinput Latin subdivision names.
	if got := search.Subdivisions("Tokyo", choros.JP); len(got) == 0 || got[0].Code != "JP-13" {
		t.Fatalf("Subdivisions(Tokyo, JP) = %+v", got)
	}
	if got := search.Subdivisions("Osaka"); len(got) == 0 || got[0].Code != "JP-27" {
		t.Fatalf("Subdivisions(Osaka) = %+v", got)
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Subdivisions(q); got != nil {
			t.Errorf("Subdivisions(%q) matched %v", q, got)
		}
	}
	if got := search.Subdivisions("SP", "ZZ"); got != nil {
		t.Errorf("Subdivisions with invalid country filter returned %+v", got)
	}
	// Multi-country filter.
	multi := search.Subdivisions("BA", choros.BR, choros.ES)
	if len(multi) != 2 || multi[0].Code != "BR-BA" || multi[1].Code != "ES-BA" {
		t.Fatalf("Subdivisions(BA, BR, ES) = %+v", multi)
	}
	var _ subdivision.Code = multi[0].Code
}

func TestTimezones(t *testing.T) {
	for q, want := range map[string]timezone.ID{
		"America/Sao_Paulo": "America/Sao_Paulo",
		"america/sao_paulo": "America/Sao_Paulo",
		"Asia/Calcutta":     "Asia/Kolkata",
		"us/eastern":        "America/New_York",
		"São Paulo":         "America/Sao_Paulo",
		"calcutta":          "Asia/Kolkata",
		"kiev":              "Europe/Kyiv",
		"tokoy":             "Asia/Tokyo",
		"日本":                "Asia/Tokyo",
		"new york":          "America/New_York",
		"サンパウロ":             "America/Sao_Paulo",
		"ニューヨーク":            "America/New_York",
		"Nova York":         "America/New_York",
	} {
		got := search.Timezones(q)
		if len(got) == 0 || got[0].ID != want {
			var ids []timezone.ID
			for _, z := range got {
				ids = append(ids, z.ID)
			}
			t.Errorf("Timezones(%q): want %s first, got %v", q, want, ids)
		}
	}
	// Country name matches all zones in that country.
	brZones := search.Timezones("Brasil")
	if !slices.ContainsFunc(brZones, func(z timezone.Zone) bool { return z.ID == "America/Sao_Paulo" }) {
		t.Fatalf("Timezones(Brasil) missing America/Sao_Paulo: %v", brZones)
	}
	// Defensive copy check.
	sp := search.Timezones("America/Sao_Paulo")[0]
	sp.Countries[0] = choros.US
	if search.Timezones("America/Sao_Paulo")[0].Countries[0] != choros.BR {
		t.Fatal("mutated timezone result")
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Timezones(q); got != nil {
			t.Errorf("Timezones(%q) matched %v", q, got)
		}
	}
}

func BenchmarkCurrencies(b *testing.B) {
	search.Currencies("Real brasileiro")
	b.ReportAllocs()
	for b.Loop() {
		search.Currencies("Real brasileiro")
	}
}

func BenchmarkSubdivisions(b *testing.B) {
	search.Subdivisions("São Paulo", choros.BR)
	b.ReportAllocs()
	for b.Loop() {
		search.Subdivisions("São Paulo", choros.BR)
	}
}

func BenchmarkTimezones(b *testing.B) {
	search.Timezones("São Paulo")
	b.ReportAllocs()
	for b.Loop() {
		search.Timezones("São Paulo")
	}
}

func TestLanguagesScriptsGroups(t *testing.T) {
	for q, want := range map[string]string{
		"pt":         "pt",
		"por":        "pt",
		"Portugues":  "pt",
		"portuguese": "pt",
		"Deutsch":    "de",
		"日本語":        "ja",
		"alemao":     "de",
		"Inggeris":   "en",
		"ஆங்கிலம்":   "en",
	} {
		got := search.Languages(q)
		if len(got) == 0 || string(got[0].Code) != want {
			t.Errorf("Languages(%q) = %v, want %s first", q, got, want)
		}
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Languages(q); got != nil {
			t.Errorf("Languages(%q) matched %v", q, got)
		}
	}

	for q, want := range map[string]string{
		"Latn":     "Latn",
		"latn":     "Latn",
		"Cyrillic": "Cyrl",
		"cirilico": "Cyrl",
		"Arabic":   "Arab",
		"Hant":     "Hant",
	} {
		got := search.Scripts(q)
		if len(got) == 0 || string(got[0].Code) != want {
			t.Errorf("Scripts(%q) = %v, want %s first", q, got, want)
		}
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Scripts(q); got != nil {
			t.Errorf("Scripts(%q) matched %v", q, got)
		}
	}

	for q, want := range map[string]string{
		"EU":             "EU",
		"mercosur":       "MERCOSUR",
		"Uniao Europeia": "EU",
		"Eurozone":       "EZ",
		"Schengn":        "SCHENGEN",
		"Uniao Africana": "AU",
		"Nordischer Rat": "NORDIC",
		"北大西洋条約機構":       "NATO",
	} {
		got := search.Groups(q)
		if len(got) == 0 || string(got[0].Code) != want {
			t.Errorf("Groups(%q) = %v, want %s first", q, got, want)
		}
	}
	for _, q := range []string{"", "  ", "!?", "zzzzzzzzzz"} {
		if got := search.Groups(q); got != nil {
			t.Errorf("Groups(%q) matched %v", q, got)
		}
	}
}

func FuzzSearch(f *testing.F) {
	for _, seed := range []string{"Brasil", "Brazli", "R$", "São Paulo", "calcutta", "日本", "US-CA", "+55", "", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, q string) {
		for _, c := range search.Countries(q) {
			if !c.Alpha2.IsValid() {
				t.Fatalf("Countries(%q) returned invalid Alpha2 %q", q, c.Alpha2)
			}
		}
		for _, cur := range search.Currencies(q) {
			if !currency.IsValid(cur.Code) {
				t.Fatalf("Currencies(%q) returned invalid currency %q", q, cur.Code)
			}
		}
		for _, sub := range search.Subdivisions(q, choros.BR) {
			if sub.Country != choros.BR {
				t.Fatalf("Subdivisions(%q, BR) leaked country %s", q, sub.Country)
			}
		}
		for _, tz := range search.Timezones(q) {
			if !tz.ID.IsValid() {
				t.Fatalf("Timezones(%q) returned invalid ID %q", q, tz.ID)
			}
		}
		_ = search.Languages(q)
		_ = search.Scripts(q)
		_ = search.Groups(q)
	})
}

func BenchmarkLanguages(b *testing.B) {
	for _, query := range []string{"alemao", "portu", "日本語", "Portuguse"} {
		b.Run(query, func(b *testing.B) {
			search.Languages(query)
			for b.Loop() {
				search.Languages(query)
			}
		})
	}
}

func BenchmarkCountryCode(b *testing.B) {
	for b.Loop() {
		search.Countries("BR")
	}
}
