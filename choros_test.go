package choros_test

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
)

func TestCountryLookups(t *testing.T) {
	t.Run("ByAlpha2", func(t *testing.T) {
		tests := []struct {
			code   choros.Alpha2
			wantOK bool
			alpha3 choros.Alpha3
			num    choros.Numeric
		}{
			{"BR", true, "BRA", "076"},
			{"US", true, "USA", "840"},
			{"AF", true, "AFG", "004"},
			{"JP", true, "JPN", "392"},
			{"XK", true, "XKX", ""},
			{"XX", false, "", ""},
		}
		for _, tc := range tests {
			got, ok := choros.ByAlpha2(tc.code)
			if ok != tc.wantOK {
				t.Fatalf("ByAlpha2(%q) ok = %v, want %v", tc.code, ok, tc.wantOK)
			}
			if ok && (got.Alpha3 != tc.alpha3 || got.Numeric != tc.num) {
				t.Errorf("ByAlpha2(%q) = (%s, %s), want (%s, %s)", tc.code, got.Alpha3, got.Numeric, tc.alpha3, tc.num)
			}
		}
	})

	t.Run("ByAlpha3", func(t *testing.T) {
		c, ok := choros.ByAlpha3("BRA")
		if !ok || c.Alpha2 != "BR" || c.Numeric != "076" {
			t.Fatalf("ByAlpha3(BRA) = %+v, ok=%v", c, ok)
		}
		if _, ok := choros.ByAlpha3("XXX"); ok {
			t.Fatal("expected ByAlpha3(XXX) to fail")
		}
	})

	t.Run("ByIOC", func(t *testing.T) {
		tests := []struct {
			ioc    string
			wantOK bool
			alpha2 choros.Alpha2
		}{
			{"GER", true, choros.DE},
			{"sui", true, choros.CH},
			{"NED", true, choros.NL},
			{"TPE", true, choros.TW},
			{"KOS", true, choros.XK},
			{"", false, ""},
			{"ZZZ", false, ""},
		}
		for _, tc := range tests {
			got, ok := choros.ByIOC(tc.ioc)
			if ok != tc.wantOK {
				t.Fatalf("ByIOC(%q) ok = %v, want %v", tc.ioc, ok, tc.wantOK)
			}
			if ok && (got.Alpha2 != tc.alpha2 || got.IOCCode == "") {
				t.Errorf("ByIOC(%q) = (%s, ioc=%q), want %s", tc.ioc, got.Alpha2, got.IOCCode, tc.alpha2)
			}
		}
	})

	t.Run("ByFIFA_TLD_Vehicle", func(t *testing.T) {
		if c, ok := choros.ByFIFA("ger"); !ok || c.Alpha2 != choros.DE || c.FIFACode != "GER" {
			t.Fatalf("ByFIFA(ger) = (%+v, %v)", c, ok)
		}
		if c, ok := choros.ByFIFA("KVX"); !ok || c.Alpha2 != choros.XK {
			t.Fatalf("ByFIFA(KVX) = (%+v, %v)", c, ok)
		}
		if _, ok := choros.ByFIFA("ZZZ"); ok {
			t.Fatal("expected ByFIFA(ZZZ) to fail")
		}

		if c, ok := choros.ByTLD(".br"); !ok || c.Alpha2 != choros.BR || c.TLD != ".br" {
			t.Fatalf("ByTLD(.br) = (%+v, %v)", c, ok)
		}
		if c, ok := choros.ByTLD("UK"); !ok || c.Alpha2 != choros.GB || c.TLD != ".uk" {
			t.Fatalf("ByTLD(UK) = (%+v, %v)", c, ok)
		}
		if _, ok := choros.ByTLD(".zz"); ok {
			t.Fatal("expected ByTLD(.zz) to fail")
		}

		if c, ok := choros.ByVehicleCode("d"); !ok || c.Alpha2 != choros.DE || c.VehicleCode != "D" {
			t.Fatalf("ByVehicleCode(d) = (%+v, %v)", c, ok)
		}
		if c, ok := choros.ByVehicleCode("UK"); !ok || c.Alpha2 != choros.GB {
			t.Fatalf("ByVehicleCode(UK) = (%+v, %v)", c, ok)
		}
		if c, ok := choros.ByVehicleCode("RA"); !ok || c.Alpha2 != choros.AR {
			t.Fatalf("ByVehicleCode(RA) = (%+v, %v)", c, ok)
		}
		if _, ok := choros.ByVehicleCode("ZZZZ"); ok {
			t.Fatal("expected ByVehicleCode(ZZZZ) to fail")
		}
	})

	t.Run("ByDemonym", func(t *testing.T) {
		tests := []struct {
			in     string
			wantOK bool
			wantA2 choros.Alpha2
		}{
			{"Brazilian", true, choros.BR},
			{"dutch", true, choros.NL},
			{"Swiss", true, choros.CH},
			{"Japanese", true, choros.JP},
			{"Burkinabe", true, choros.BF},
			{"Sao Tomean", true, choros.ST},
			{"Kosovar", true, choros.XK},
			{"", false, ""},
			{"Martian", false, ""},
		}
		for _, tc := range tests {
			got, ok := choros.ByDemonym(tc.in)
			if ok != tc.wantOK {
				t.Fatalf("ByDemonym(%q) ok = %v, want %v", tc.in, ok, tc.wantOK)
			}
			if ok && (got.Alpha2 != tc.wantA2 || got.Demonym == "") {
				t.Errorf("ByDemonym(%q) = (%s, demonym=%q), want %s", tc.in, got.Alpha2, got.Demonym, tc.wantA2)
			}
		}
	})

	t.Run("ByNumericLeadingZeros", func(t *testing.T) {
		tests := []struct {
			num    choros.Numeric
			wantOK bool
			alpha2 choros.Alpha2
		}{
			{"076", true, "BR"},
			{"004", true, "AF"},
			{"032", true, "AR"},
			{"76", false, ""},
			{"4", false, ""},
			{"", false, ""},
			{"999", false, ""},
		}
		for _, tc := range tests {
			got, ok := choros.ByNumeric(tc.num)
			if ok != tc.wantOK {
				t.Fatalf("ByNumeric(%q) ok = %v, want %v", tc.num, ok, tc.wantOK)
			}
			if ok && got.Alpha2 != tc.alpha2 {
				t.Errorf("ByNumeric(%q) Alpha2 = %s, want %s", tc.num, got.Alpha2, tc.alpha2)
			}
		}
	})

	t.Run("ByNameAndAliases", func(t *testing.T) {
		tests := []struct {
			name   string
			wantOK bool
			alpha2 choros.Alpha2
		}{
			{"Brazil", true, "BR"},
			{"  brazil  ", true, "BR"},
			{"Brasil", true, "BR"},
			{"USA", true, "US"},
			{"United States", true, "US"},
			{"UK", true, "GB"},
			{"South Korea", true, "KR"},
			{"Türkiye", true, "TR"},
			{"TÜRKIYE", true, "TR"},
			{"Turkiye", true, "TR"},
			{"Åland Islands", true, "AX"},
			{"åland islands", true, "AX"},
			{"Aland Islands", true, "AX"},
			{"CÔTE D'IVOIRE", true, "CI"},
			{"Cote d'Ivoire", true, "CI"},
			{"Kosovo", true, "XK"},
			{"", false, ""},
			{"Atlantis", false, ""},
		}
		for _, tc := range tests {
			got, ok := choros.ByName(tc.name)
			if ok != tc.wantOK {
				t.Fatalf("ByName(%q) ok = %v, want %v", tc.name, ok, tc.wantOK)
			}
			if ok && got.Alpha2 != tc.alpha2 {
				t.Errorf("ByName(%q) Alpha2 = %s, want %s", tc.name, got.Alpha2, tc.alpha2)
			}
		}
	})
}

func TestRelationalQueries(t *testing.T) {
	t.Run("UserAssignedKosovo", func(t *testing.T) {
		xk, ok := choros.ByAlpha2("XK")
		if !ok {
			t.Fatal("expected XK (Kosovo)")
		}
		if !xk.UserAssigned || !choros.Alpha2("XK").IsUserAssigned() || choros.Alpha2("BR").IsUserAssigned() {
			t.Fatalf("unexpected UserAssigned state for XK/BR: %+v", xk)
		}
		if xk.Alpha3 != "XKX" || xk.Region != "150" || xk.Subregion != "039" || xk.Capital != "Pristina" {
			t.Fatalf("unexpected XK entry: %+v", xk)
		}
		if !slices.Contains(xk.CallingCodes, "383") || !slices.Contains(xk.Currencies, "EUR") {
			t.Fatalf("unexpected XK calling/currencies: %+v", xk)
		}
		if choros.Numeric("").IsValid() {
			t.Fatal("empty Numeric must not be valid")
		}
		official := choros.Official()
		if slices.ContainsFunc(official, func(c choros.Country) bool { return c.UserAssigned }) {
			t.Fatal("Official() must not include user-assigned entries")
		}
		if len(official) != len(choros.All())-1 {
			t.Fatalf("Official() len = %d, All() len = %d", len(official), len(choros.All()))
		}
	})

	t.Run("ImmutableStaticCatalog", func(t *testing.T) {
		br1, ok := choros.ByAlpha2("BR")
		if !ok {
			t.Fatal("expected BR")
		}
		origCur := br1.Currencies[0]
		origCC := br1.CallingCodes[0]
		origLang := br1.Languages[0]
		origAlias := br1.Aliases[0]

		br1.Currencies[0] = "XXX"
		br1.CallingCodes[0] = "000"
		br1.Languages[0] = "xx"
		br1.Aliases[0] = "mutated"

		br2, _ := choros.ByAlpha2("BR")
		if br2.Currencies[0] != origCur || br2.CallingCodes[0] != origCC || br2.Languages[0] != origLang || br2.Aliases[0] != origAlias {
			t.Fatalf("mutating returned Country corrupted static catalog: %+v", br2)
		}
	})

	t.Run("ByRegion", func(t *testing.T) {
		sa := choros.ByRegion("005")
		if len(sa) == 0 {
			t.Fatal("expected South America (005) countries")
		}
		if !slices.ContainsFunc(sa, func(c choros.Country) bool { return c.Alpha2 == "BR" }) {
			t.Fatal("expected BR in South America (005)")
		}
	})

	t.Run("FlagEmoji", func(t *testing.T) {
		if got := choros.Alpha2("BR").Flag(); got != "🇧🇷" {
			t.Errorf("Alpha2(BR).Flag() = %q, want 🇧🇷", got)
		}
		if got := choros.Alpha2("XK").Flag(); got != "🇽🇰" {
			t.Errorf("Alpha2(XK).Flag() = %q, want 🇽🇰", got)
		}
		if got := choros.Alpha2("XX").Flag(); got != "" {
			t.Errorf("Alpha2(XX).Flag() = %q, want empty", got)
		}
	})

	t.Run("ByPhoneNumber", func(t *testing.T) {
		tests := []struct {
			phone      string
			wantOK     bool
			wantCode   choros.CallingCode
			wantAlpha2 choros.Alpha2
		}{
			{"+55 11 99999-9999", true, "55", "BR"},
			{"+1 (809) 555-0100", true, "1", "DO"},
			{"+1 650 555 0100", true, "1", "US"},
			{"442079460958", true, "44", "GB"},
			{"+383 44 123 456", true, "383", "XK"},
			{"+55\t11\t99999-9999", true, "55", "BR"},
			{"+1234567890123456", false, "", ""},
			{"", false, "", ""},
			{"+abc", false, "", ""},
			{"+999999", false, "", ""},
		}
		for _, tc := range tests {
			countries, cc, ok := choros.ByPhoneNumber(tc.phone)
			if ok != tc.wantOK {
				t.Fatalf("ByPhoneNumber(%q) ok = %v, want %v", tc.phone, ok, tc.wantOK)
			}
			if !ok {
				continue
			}
			if cc != tc.wantCode {
				t.Errorf("ByPhoneNumber(%q) code = %q, want %q", tc.phone, cc, tc.wantCode)
			}
			if !slices.ContainsFunc(countries, func(c choros.Country) bool { return c.Alpha2 == tc.wantAlpha2 }) {
				t.Errorf("ByPhoneNumber(%q) missing %s in %+v", tc.phone, tc.wantAlpha2, countries)
			}
		}
	})

	t.Run("ByCallingCode", func(t *testing.T) {
		nanp := choros.ByCallingCode("+1")
		if len(nanp) != 25 {
			t.Fatalf("expected 25 NANP countries for +1, got %d", len(nanp))
		}
		for _, want := range []choros.Alpha2{choros.US, choros.CA, choros.DO, choros.JM, choros.PR} {
			if !slices.ContainsFunc(nanp, func(c choros.Country) bool { return c.Alpha2 == want }) {
				t.Errorf("expected %s in ByCallingCode(+1)", want)
			}
		}
	})

	t.Run("ByCurrency", func(t *testing.T) {
		eur := choros.ByCurrency("EUR")
		if len(eur) < 20 {
			t.Fatalf("expected >=20 EUR countries, got %d", len(eur))
		}
		for _, alias := range []choros.CurrencyCode{"eur", " EUR "} {
			if got := choros.ByCurrency(alias); len(got) != len(eur) {
				t.Fatalf("ByCurrency(%q) returned %d countries, want %d", alias, len(got), len(eur))
			}
		}
	})

	t.Run("ByLanguage", func(t *testing.T) {
		pt := choros.ByLanguage("pt")
		if !slices.ContainsFunc(pt, func(c choros.Country) bool { return c.Alpha2 == "BR" }) {
			t.Fatal("expected BR for language pt")
		}
	})

	t.Run("RegionByCode", func(t *testing.T) {
		r, ok := choros.RegionByCode("005")
		if !ok || r.Name != "South America" {
			t.Fatalf("RegionByCode(005) = %+v, ok=%v", r, ok)
		}
	})

	t.Run("AllDefensiveCopy", func(t *testing.T) {
		all1 := choros.All()
		if len(all1) < 240 {
			t.Fatalf("expected >=240 countries, got %d", len(all1))
		}
		orig := all1[0].Alpha2
		all1[0].Alpha2 = "ZZ"
		all2 := choros.All()
		if all2[0].Alpha2 != orig {
			t.Fatal("All() mutated global state")
		}
	})
}

func TestCoordinatesISO6709(t *testing.T) {
	br, ok := choros.ByAlpha2("BR")
	if !ok {
		t.Fatal("expected BR")
	}
	if br.Coordinates.Latitude == 0 && br.Coordinates.Longitude == 0 {
		t.Fatal("expected non-zero coordinates for BR")
	}
	iso := br.Coordinates.FormatISO6709()
	if iso == "" || iso[len(iso)-1] != '/' {
		t.Fatalf("unexpected ISO 6709 format: %q", iso)
	}

	// Haversine distance (São Paulo <-> Lisbon ~ 7940 km).
	spCoord := choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333}
	lisCoord := choros.Coordinates{Latitude: 38.7223, Longitude: -9.1393}
	km := spCoord.DistanceKm(lisCoord)
	if km < 7900 || km > 7980 {
		t.Fatalf("São Paulo <-> Lisbon distance = %.1f km, expected ~7940", km)
	}

	// AllSeq / OfficialSeq parity & early break.
	allCount := 0
	for range choros.AllSeq() {
		allCount++
	}
	if allCount != len(choros.All()) {
		t.Fatalf("AllSeq count = %d, want %d", allCount, len(choros.All()))
	}
	offCount := 0
	for c := range choros.OfficialSeq() {
		if c.UserAssigned {
			t.Fatalf("OfficialSeq yielded user-assigned %s", c.Alpha2)
		}
		offCount++
	}
	if offCount != len(choros.Official()) {
		t.Fatalf("OfficialSeq count = %d, want %d", offCount, len(choros.Official()))
	}
}

func TestJSONMarshalingAndValidation(t *testing.T) {
	type payload struct {
		A2  choros.Alpha2       `json:"a2"`
		A3  choros.Alpha3       `json:"a3"`
		Num choros.Numeric      `json:"num"`
		Reg choros.RegionCode   `json:"reg"`
		CC  choros.CallingCode  `json:"cc"`
		Cur choros.CurrencyCode `json:"cur"`
		Lng choros.LanguageCode `json:"lng"`
		Scr choros.ScriptCode   `json:"scr"`
	}

	in := `{"a2":"br","a3":"bra","num":"076","reg":"005","cc":"+55","cur":"brl","lng":"PT","scr":"latn"}`
	var p payload
	if err := json.Unmarshal([]byte(in), &p); err != nil {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}
	if p.A2 != "BR" || p.A3 != "BRA" || p.Num != "076" || p.Reg != "005" || p.CC != "55" || p.Cur != "BRL" || p.Lng != "pt" || p.Scr != "Latn" {
		t.Fatalf("unexpected normalized values: %+v", p)
	}

	out, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("expected non-empty JSON")
	}

	invalidPayloads := []string{
		`{"a2":"XX"}`,
		`{"a3":"ZZZ"}`,
		`{"num":"76"}`,
		`{"reg":"999"}`,
		`{"cc":"999999"}`,
		`{"cur":"US"}`,
		`{"lng":"english"}`,
		`{"scr":"Latin"}`,
		`{"a2":123}`,
	}
	for _, raw := range invalidPayloads {
		var bad payload
		if err := json.Unmarshal([]byte(raw), &bad); err == nil {
			t.Errorf("expected error for invalid JSON %s, got nil", raw)
		}
	}
}

func TestAppendTextAndSQL(t *testing.T) {
	// Compile-time interface assertions compatible with Go 1.24+.
	var (
		_ sql.Scanner   = (*choros.Alpha2)(nil)
		_ driver.Valuer = choros.Alpha2("")
		_ sql.Scanner   = (*choros.Alpha3)(nil)
		_ driver.Valuer = choros.Alpha3("")
		_ sql.Scanner   = (*choros.Numeric)(nil)
		_ driver.Valuer = choros.Numeric("")
		_ sql.Scanner   = (*choros.RegionCode)(nil)
		_ driver.Valuer = choros.RegionCode("")
		_ sql.Scanner   = (*choros.CallingCode)(nil)
		_ driver.Valuer = choros.CallingCode("")
		_ sql.Scanner   = (*choros.CurrencyCode)(nil)
		_ driver.Valuer = choros.CurrencyCode("")
		_ sql.Scanner   = (*choros.LanguageCode)(nil)
		_ driver.Valuer = choros.LanguageCode("")
		_ sql.Scanner   = (*choros.ScriptCode)(nil)
		_ driver.Valuer = choros.ScriptCode("")
	)

	type textAppender interface {
		encoding.TextMarshaler
		AppendText([]byte) ([]byte, error)
	}
	appendCases := []struct {
		val  textAppender
		want string
	}{
		{choros.Alpha2("BR"), "BR"},
		{choros.Alpha3("BRA"), "BRA"},
		{choros.Numeric("076"), "076"},
		{choros.RegionCode("005"), "005"},
		{choros.CallingCode("55"), "55"},
		{choros.CurrencyCode("BRL"), "BRL"},
		{choros.LanguageCode("pt"), "pt"},
		{choros.ScriptCode("Latn"), "Latn"},
	}
	for _, tc := range appendCases {
		mt, err := tc.val.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText(%T) error: %v", tc.val, err)
		}
		at, err := tc.val.AppendText([]byte("prefix:"))
		if err != nil {
			t.Fatalf("AppendText(%T) error: %v", tc.val, err)
		}
		if string(at) != "prefix:"+tc.want {
			t.Errorf("AppendText(%T) = %q, want %q", tc.val, at, "prefix:"+tc.want)
		}
		atNil, err := tc.val.AppendText(nil)
		if err != nil || !bytes.Equal(atNil, mt) {
			t.Errorf("AppendText(nil) = %q (err=%v), MarshalText = %q", atNil, err, mt)
		}
	}

	t.Run("ScanAndValue", func(t *testing.T) {
		var a2 choros.Alpha2
		if err := a2.Scan("br"); err != nil || a2 != "BR" {
			t.Fatalf("Alpha2.Scan(string) = %q, err=%v", a2, err)
		}
		if err := a2.Scan([]byte("us")); err != nil || a2 != "US" {
			t.Fatalf("Alpha2.Scan([]byte) = %q, err=%v", a2, err)
		}
		if v, err := a2.Value(); err != nil || v != "US" {
			t.Fatalf("Alpha2.Value() = %v, err=%v", v, err)
		}
		if err := a2.Scan(nil); err == nil {
			t.Fatal("expected error scanning nil into Alpha2")
		}
		if err := a2.Scan(123); err == nil {
			t.Fatal("expected error scanning int into Alpha2")
		}
		if err := a2.Scan("XX"); err == nil {
			t.Fatal("expected error scanning invalid Alpha2")
		}

		// sql.Null[T] handles SQL NULL without invoking Alpha2.Scan(nil).
		var nullable sql.Null[choros.Alpha2]
		if err := nullable.Scan(nil); err != nil || nullable.Valid {
			t.Fatalf("Null[Alpha2].Scan(nil) = %+v, err=%v", nullable, err)
		}
		if err := nullable.Scan("br"); err != nil || !nullable.Valid || nullable.V != "BR" {
			t.Fatalf("Null[Alpha2].Scan(br) = %+v, err=%v", nullable, err)
		}

		var a3 choros.Alpha3
		if err := a3.Scan("bra"); err != nil || a3 != "BRA" {
			t.Fatalf("Alpha3.Scan = %q, err=%v", a3, err)
		}
		if v, err := a3.Value(); err != nil || v != "BRA" {
			t.Fatalf("Alpha3.Value = %v, err=%v", v, err)
		}

		var num choros.Numeric
		if err := num.Scan([]byte("076")); err != nil || num != "076" {
			t.Fatalf("Numeric.Scan = %q, err=%v", num, err)
		}
		if v, err := num.Value(); err != nil || v != "076" {
			t.Fatalf("Numeric.Value = %v, err=%v", v, err)
		}

		var reg choros.RegionCode
		if err := reg.Scan("005"); err != nil || reg != "005" {
			t.Fatalf("RegionCode.Scan = %q, err=%v", reg, err)
		}
		if v, err := reg.Value(); err != nil || v != "005" {
			t.Fatalf("RegionCode.Value = %v, err=%v", v, err)
		}

		var cc choros.CallingCode
		if err := cc.Scan("+55"); err != nil || cc != "55" {
			t.Fatalf("CallingCode.Scan = %q, err=%v", cc, err)
		}
		if v, err := cc.Value(); err != nil || v != "55" {
			t.Fatalf("CallingCode.Value = %v, err=%v", v, err)
		}

		var cur choros.CurrencyCode
		if err := cur.Scan("brl"); err != nil || cur != "BRL" {
			t.Fatalf("CurrencyCode.Scan = %q, err=%v", cur, err)
		}
		if v, err := cur.Value(); err != nil || v != "BRL" {
			t.Fatalf("CurrencyCode.Value = %v, err=%v", v, err)
		}

		var lng choros.LanguageCode
		if err := lng.Scan("PT"); err != nil || lng != "pt" {
			t.Fatalf("LanguageCode.Scan = %q, err=%v", lng, err)
		}
		if v, err := lng.Value(); err != nil || v != "pt" {
			t.Fatalf("LanguageCode.Value = %v, err=%v", v, err)
		}

		var scr choros.ScriptCode
		if err := scr.Scan("latn"); err != nil || scr != "Latn" {
			t.Fatalf("ScriptCode.Scan = %q, err=%v", scr, err)
		}
		if v, err := scr.Value(); err != nil || v != "Latn" {
			t.Fatalf("ScriptCode.Value = %v, err=%v", v, err)
		}
	})
}

func BenchmarkByAlpha2(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := choros.ByAlpha2("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}

func BenchmarkByAlpha3(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := choros.ByAlpha3("BRA"); !ok {
			b.Fatal("expected BRA")
		}
	}
}

func BenchmarkByNumeric(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := choros.ByNumeric("076"); !ok {
			b.Fatal("expected 076")
		}
	}
}

func BenchmarkByNameLower(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := choros.ByName("brazil"); !ok {
			b.Fatal("expected brazil")
		}
	}
}

func FuzzUnmarshalJSON(f *testing.F) {
	for _, seed := range []string{
		`"BR"`, `"br"`, `"BRA"`, `"076"`, `"005"`, `"+55"`, `"BRL"`, `"pt"`, `"Latn"`,
		`"XX"`, `"76"`, `""`, `123`, `null`, `"🇧🇷"`, `"\"quoted\""`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		b := []byte(raw)
		var a2 choros.Alpha2
		if err := json.Unmarshal(b, &a2); err == nil && !a2.IsValid() {
			t.Fatalf("unmarshaled invalid Alpha2: %q", a2)
		}
		var a3 choros.Alpha3
		if err := json.Unmarshal(b, &a3); err == nil && !a3.IsValid() {
			t.Fatalf("unmarshaled invalid Alpha3: %q", a3)
		}
		var num choros.Numeric
		if err := json.Unmarshal(b, &num); err == nil && !num.IsValid() {
			t.Fatalf("unmarshaled invalid Numeric: %q", num)
		}
		var reg choros.RegionCode
		if err := json.Unmarshal(b, &reg); err == nil && !reg.IsValid() {
			t.Fatalf("unmarshaled invalid RegionCode: %q", reg)
		}
		var cc choros.CallingCode
		if err := json.Unmarshal(b, &cc); err == nil && !cc.IsValid() {
			t.Fatalf("unmarshaled invalid CallingCode: %q", cc)
		}
		var cur choros.CurrencyCode
		if err := json.Unmarshal(b, &cur); err == nil && !cur.IsValidFormat() {
			t.Fatalf("unmarshaled invalid CurrencyCode: %q", cur)
		}
		var lng choros.LanguageCode
		if err := json.Unmarshal(b, &lng); err == nil && !lng.IsValidFormat() {
			t.Fatalf("unmarshaled invalid LanguageCode: %q", lng)
		}
		var scr choros.ScriptCode
		if err := json.Unmarshal(b, &scr); err == nil && !scr.IsValidFormat() {
			t.Fatalf("unmarshaled invalid ScriptCode: %q", scr)
		}
	})
}

func FuzzByName(f *testing.F) {
	for _, seed := range []string{"Brazil", "brasil", "TÜRKIYE", "Åland Islands", "USA", "", "   ", "\xff\xfe"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		c, ok := choros.ByName(name)
		if ok && !c.Alpha2.IsValid() {
			t.Fatalf("ByName(%q) returned invalid Alpha2 %q", name, c.Alpha2)
		}
	})
}

func FuzzByPhoneNumber(f *testing.F) {
	for _, seed := range []string{"+55 11 99999-9999", "+1-809-555-0100", "1", "", "+abc", "000"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, phone string) {
		countries, cc, ok := choros.ByPhoneNumber(phone)
		if ok && (!cc.IsValid() || len(countries) == 0) {
			t.Fatalf("ByPhoneNumber(%q) returned invalid result: cc=%q len=%d", phone, cc, len(countries))
		}
	})
}

func TestCodeJSONAndStringers(t *testing.T) {
	check := func(name string, v any, want string) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil || string(b) != `"`+want+`"` {
			t.Errorf("%s json.Marshal = %q, err=%v, want %q", name, b, err, want)
		}
	}
	check("Alpha2", choros.BR, "BR")
	check("Alpha3", choros.Alpha3("BRA"), "BRA")
	check("Numeric", choros.Numeric("076"), "076")
	check("RegionCode", choros.RegionCode("005"), "005")
	check("CallingCode", choros.CallingCode("55"), "55")
	check("CurrencyCode", choros.CurrencyCode("BRL"), "BRL")
	check("LanguageCode", choros.LanguageCode("pt"), "pt")
	check("ScriptCode", choros.ScriptCode("Latn"), "Latn")

	if choros.RegionCode("005").String() != "005" ||
		choros.LanguageCode("pt").String() != "pt" ||
		choros.ScriptCode("Latn").String() != "Latn" ||
		(choros.Coordinates{Latitude: -23.55, Longitude: -46.63}).String() == "" {
		t.Fatal("unexpected String() output on root types")
	}
	var a2 choros.Alpha2
	if err := json.Unmarshal([]byte(`"br"`), &a2); err != nil || a2 != choros.BR {
		t.Fatalf("Alpha2.UnmarshalJSON = (%q, %v)", a2, err)
	}
	var a3 choros.Alpha3
	if err := json.Unmarshal([]byte(`"bra"`), &a3); err != nil || a3 != "BRA" {
		t.Fatalf("Alpha3.UnmarshalJSON = (%q, %v)", a3, err)
	}
	var num choros.Numeric
	if err := json.Unmarshal([]byte(`"076"`), &num); err != nil || num != "076" {
		t.Fatalf("Numeric.UnmarshalJSON = (%q, %v)", num, err)
	}
	var reg choros.RegionCode
	if err := json.Unmarshal([]byte(`"005"`), &reg); err != nil || reg != "005" {
		t.Fatalf("RegionCode.UnmarshalJSON = (%q, %v)", reg, err)
	}
	var cc choros.CallingCode
	if err := json.Unmarshal([]byte(`"+55"`), &cc); err != nil || cc != "55" {
		t.Fatalf("CallingCode.UnmarshalJSON = (%q, %v)", cc, err)
	}
	var cur choros.CurrencyCode
	if err := json.Unmarshal([]byte(`"brl"`), &cur); err != nil || cur != "BRL" {
		t.Fatalf("CurrencyCode.UnmarshalJSON = (%q, %v)", cur, err)
	}
	var lng choros.LanguageCode
	if err := json.Unmarshal([]byte(`"PT"`), &lng); err != nil || lng != "pt" {
		t.Fatalf("LanguageCode.UnmarshalJSON = (%q, %v)", lng, err)
	}
	var scr choros.ScriptCode
	if err := json.Unmarshal([]byte(`"LATN"`), &scr); err != nil || scr != "Latn" {
		t.Fatalf("ScriptCode.UnmarshalJSON = (%q, %v)", scr, err)
	}
	if _, ok := choros.RegionByCode("999"); ok {
		t.Fatal("expected unknown RegionByCode to fail")
	}
	if choros.ScriptCode("1234").IsValidFormat() || choros.ScriptCode("La").IsValidFormat() {
		t.Fatal("expected invalid ScriptCode formats to fail")
	}
}

func TestCodeDecodeErrorsPreserveValue(t *testing.T) {
	type code interface {
		json.Marshaler
		json.Unmarshaler
		encoding.TextUnmarshaler
		sql.Scanner
		String() string
	}
	for _, tc := range []struct {
		dst  code
		want string
	}{
		{new(choros.Alpha2), "BR"},
		{new(choros.Alpha3), "BRA"},
		{new(choros.Numeric), "076"},
		{new(choros.RegionCode), "005"},
		{new(choros.CallingCode), "55"},
		{new(choros.CurrencyCode), "BRL"},
		{new(choros.LanguageCode), "pt"},
		{new(choros.ScriptCode), "Latn"},
	} {
		// Exercise the JSON methods directly even when the standard library
		// selects the streaming JSON v2 interfaces.
		input := []byte(`"` + tc.want + `"`)
		if err := tc.dst.UnmarshalJSON(input); err != nil {
			t.Fatal(err)
		}
		if got, err := tc.dst.MarshalJSON(); err != nil || !bytes.Equal(got, input) {
			t.Fatalf("%T: encoded %s, want %s (err=%v)", tc.dst, got, input, err)
		}
		for _, err := range []error{
			tc.dst.UnmarshalJSON([]byte("42")),
			tc.dst.UnmarshalJSON([]byte(`"!"`)),
			tc.dst.UnmarshalText([]byte("!")),
			tc.dst.Scan(nil),
			tc.dst.Scan([]byte("!")),
		} {
			if err == nil || tc.dst.String() != tc.want {
				t.Fatalf("%T: invalid input left %q, err=%v", tc.dst, tc.dst.String(), err)
			}
		}
	}
}

func TestCoordinatesAcrossDateLine(t *testing.T) {
	a := choros.Coordinates{Longitude: 179}
	b := choros.Coordinates{Longitude: -179}
	if miles := a.DistanceMiles(b); !(miles > 138 && miles < 139) {
		t.Errorf("two degrees along equator = %v miles", miles)
	}
	if a.Bearing(b) != 90 || b.Bearing(a) != 270 {
		t.Errorf("unexpected bearings %v and %v", a.Bearing(b), b.Bearing(a))
	}
}
