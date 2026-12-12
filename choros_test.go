package choros_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/cesarsl/choros"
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
			{"GER", true, "DE"},
			{"sui", true, "CH"},
			{"NED", true, "NL"},
			{"TPE", true, "TW"},
			{"KOS", true, "XK"},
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
			{"Åland Islands", true, "AX"},
			{"åland islands", true, "AX"},
			{"CÔTE D'IVOIRE", true, "CI"},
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

	t.Run("ByRegionM49", func(t *testing.T) {
		sa := choros.ByRegionM49("005")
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
			{"+1 (809) 555-0100", true, "1809", "DO"},
			{"+1 650 555 0100", true, "1", "US"},
			{"442079460958", true, "44", "GB"},
			{"+383 44 123 456", true, "383", "XK"},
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
		if len(nanp) < 2 {
			t.Fatalf("expected multiple countries for +1, got %d", len(nanp))
		}
		do := choros.ByCallingCode("1809")
		if !slices.ContainsFunc(do, func(c choros.Country) bool { return c.Alpha2 == "DO" }) {
			t.Fatal("expected DO for calling code 1809")
		}
	})

	t.Run("ByCurrency", func(t *testing.T) {
		eur := choros.ByCurrency("EUR")
		if len(eur) < 20 {
			t.Fatalf("expected >=20 EUR countries, got %d", len(eur))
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

func BenchmarkByAlpha2(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := choros.ByAlpha2("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}

func BenchmarkByAlpha3(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := choros.ByAlpha3("BRA"); !ok {
			b.Fatal("expected BRA")
		}
	}
}

func BenchmarkByNumeric(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := choros.ByNumeric("076"); !ok {
			b.Fatal("expected 076")
		}
	}
}

func BenchmarkByNameLower(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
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
