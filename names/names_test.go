package names_test

import (
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
)

func TestLocalizedNames(t *testing.T) {
	locales := names.SupportedLocales()
	if len(locales) != 26 {
		t.Fatalf("expected 26 supported locales, got %d", len(locales))
	}

	tests := []struct {
		code choros.Alpha2
		lang string
		want string
	}{
		{"BR", "en", "Brazil"},
		{"SG", "ms-Latn-SG", "Singapura"},
		{"SG", "msa_MY", "Singapura"},
		{"SG", "ta-SG", "சிங்கப்பூர்"},
		{"SG", "tam-Taml-IN-u-nu-latn", "சிங்கப்பூர்"},
		{"BR", "pt", "Brasil"},
		{"BR", "pt-BR", "Brasil"},
		{"PL", "pt", "Polônia"},
		{"PL", "pt-PT", "Polónia"},
		{"PL", "pt-AO", "Polónia"},
		{"DE", "pt", "Alemanha"},
		{"DE", "de", "Deutschland"},
		{"DE", "fr", "Allemagne"},
		{"DE", "ja", "ドイツ"},
		{"DE", "zh", "德国"},
		{"DE", "zh-Hans", "德国"},
		{"DE", "zh-Hans-TW", "德国"},
		{"DE", "zh-Hans-HK", "德国"},
		{"DE", "zh-Hant", "德國"},
		{"DE", "zh-Hant-TW", "德國"},
		{"DE", "zh-TW", "德國"},
		{"JP", "zh", "日本"},
		{"US", "es", "Estados Unidos"},
		{"US", "es-CO", "Estados Unidos"},
		{"SA", "es-ES", "Arabia Saudí"},
		{"SA", "es-CO", "Arabia Saudita"},
		{"RO", "es-ES", "Rumanía"},
		{"RO", "es-MX", "Rumania"},
		{"PS", "es-419", "Territorios Palestinos"},
		{"GB", "en-GB", "United Kingdom"},
		{"XK", "pt", "Kosovo"},
	}
	for _, tc := range tests {
		got, ok := names.Country(tc.code, tc.lang)
		if !ok || got != tc.want {
			t.Errorf("Country(%q, %q) = (%q, %v), want (%q, true)", tc.code, tc.lang, got, ok, tc.want)
		}
	}

	shortUS, ok := names.CountryShort("US", "pt")
	if !ok || shortUS != "EUA" {
		t.Errorf("CountryShort(US, pt) = (%q, %v), want (EUA, true)", shortUS, ok)
	}
}

func TestLocalizedByName(t *testing.T) {
	for tag, name := range map[string]string{"may-Latn-MY": "amerika syarikat", "tam-SG": "அமெரிக்கா"} {
		if c, ok := names.CountryByName(name, tag); !ok || c.Alpha2 != choros.US {
			t.Errorf("CountryByName(%q, %q) = %s, %v, want US", name, tag, c.Alpha2, ok)
		}
	}

	c, ok := names.CountryByName("alemanha", "pt")
	if !ok || c.Alpha2 != "DE" {
		t.Fatalf("ByName(alemanha, pt) = (%+v, %v), want DE", c, ok)
	}

	// Script and regional overrides (including diacritic-insensitive lookup).
	pl, ok := names.CountryByName("Polónia", "pt-PT")
	if !ok || pl.Alpha2 != "PL" {
		t.Fatalf("ByName(Polónia, pt-PT) = (%+v, %v), want PL", pl, ok)
	}
	plFolded, ok := names.CountryByName("Polonia", "pt-PT")
	if !ok || plFolded.Alpha2 != "PL" {
		t.Fatalf("ByName(Polonia, pt-PT) = (%+v, %v), want PL", plFolded, ok)
	}
	if c, ok := names.CountryByAnyName("Aland"); !ok || c.Alpha2 != "AX" {
		t.Fatalf("ByAnyName(Aland) = (%+v, %v), want AX", c, ok)
	}
	deHant, ok := names.CountryByName("德國", "zh-Hant-TW")
	if !ok || deHant.Alpha2 != "DE" {
		t.Fatalf("ByName(德國, zh-Hant-TW) = (%+v, %v), want DE", deHant, ok)
	}
	saLatAm, ok := names.CountryByName("Arabia Saudita", "es-CO")
	if !ok || saLatAm.Alpha2 != "SA" {
		t.Fatalf("ByName(Arabia Saudita, es-CO) = (%+v, %v), want SA", saLatAm, ok)
	}

	// Short form lookup in locale.
	us, ok := names.CountryByName("EUA", "pt")
	if !ok || us.Alpha2 != "US" {
		t.Fatalf("ByName(EUA, pt) = (%+v, %v), want US", us, ok)
	}

	// Cross-locale lookup (including native endonyms beyond the 26 display locales).
	for _, query := range []string{"Deutschland", "Allemagne", "Alemanha", "ドイツ", "Германия", "德國"} {
		got, ok := names.CountryByAnyName(query)
		if !ok || got.Alpha2 != "DE" {
			t.Errorf("ByAnyName(%q) = (%s, %v), want DE", query, got.Alpha2, ok)
		}
	}
	for query, want := range map[string]choros.Alpha2{
		"Ελλάδα":       choros.GR,
		"Magyarország": choros.HU,
		"Magyarorszag": choros.HU,
		"Ísland":       choros.IS,
		"Hrvatska":     choros.HR,
		"Česko":        choros.CZ,
		"България":     choros.BG,
		"საქართველო":   choros.GE,
	} {
		if got, ok := names.CountryByAnyName(query); !ok || got.Alpha2 != want {
			t.Errorf("CountryByAnyName(%q) = (%s, %v), want %s", query, got.Alpha2, ok, want)
		}
	}

	if _, ok := names.CountryByName("Atlantis", "pt"); ok {
		t.Fatal("expected Atlantis to fail")
	}
	if _, ok := names.CountryByName("Brazil", "zz"); ok {
		t.Fatal("expected unknown locale zz to fail")
	}

	// Localized UN M.49 regions & CLDR groups.
	if r, ok := names.Region("005", "pt"); !ok || r != "América do Sul" {
		t.Fatalf("Region(005, pt) = (%q, %v), want América do Sul", r, ok)
	}
	if r, ok := names.Region("150", "de"); !ok || r != "Europa" {
		t.Fatalf("Region(150, de) = (%q, %v), want Europa", r, ok)
	}
	if reg, ok := names.RegionByName("America do Sul", "pt"); !ok || reg.Code != "005" {
		t.Fatalf("RegionByName(America do Sul, pt) = (%+v, %v), want 005", reg, ok)
	}
	if reg, ok := names.RegionByAnyName("Europa"); !ok || reg.Code != "150" {
		t.Fatalf("RegionByAnyName(Europa) = (%+v, %v), want 150", reg, ok)
	}
	if _, ok := names.RegionByName("Atlantis", "en"); ok {
		t.Fatal("expected Atlantis region lookup to fail")
	}
	if g, ok := names.Group(group.EU, "pt"); !ok || g != "União Europeia" {
		t.Fatalf("Group(EU, pt) = (%q, %v), want União Europeia", g, ok)
	}
	if g, ok := names.Group(group.EZ, "en"); !ok || g != "Eurozone" {
		t.Fatalf("Group(EZ, en) = (%q, %v), want Eurozone", g, ok)
	}
	if grp, ok := names.GroupByName("Uniao Europeia", "pt"); !ok || grp.Code != group.EU {
		t.Fatalf("GroupByName(Uniao Europeia, pt) = (%+v, %v), want EU", grp, ok)
	}
	if grp, ok := names.GroupByAnyName("Eurozone"); !ok || grp.Code != group.EZ {
		t.Fatalf("GroupByAnyName(Eurozone) = (%+v, %v), want EZ", grp, ok)
	}
	if g, ok := names.Group(group.G7, "en"); !ok || g != "Group of Seven" {
		t.Fatalf("Group(G7, en) = (%q, %v), want Group of Seven", g, ok)
	}
	if grp, ok := names.GroupByName("Group of Seven", "en-GB"); !ok || grp.Code != group.G7 {
		t.Fatalf("GroupByName(Group of Seven, en-GB) = (%+v, %v), want G7", grp, ok)
	}
	if grp, ok := names.GroupByAnyName("North Atlantic Treaty Organization"); !ok || grp.Code != group.NATO {
		t.Fatalf("GroupByAnyName(NATO name) = (%+v, %v), want NATO", grp, ok)
	}
	for _, loc := range []string{"xx", ""} {
		if _, ok := names.Group(group.G7, loc); ok {
			t.Errorf("Group(G7, %q) ok = true, want false", loc)
		}
	}
	if g, ok := names.Group(group.G7, "pt"); !ok || g != "G7" {
		t.Fatalf("Group(G7, pt) = (%q, %v), want G7", g, ok)
	}
	if _, ok := names.GroupByName("Group of Seven", "pt"); ok {
		t.Fatal("GroupByName(Group of Seven, pt) ok = true, want false (catalog names are English only)")
	}
	if _, ok := names.GroupByName("Group of Seven", "xx"); ok {
		t.Fatal("GroupByName(Group of Seven, xx) ok = true, want false")
	}
	if _, ok := names.Group("ZZZ", "en"); ok {
		t.Fatal("Group(ZZZ, en) ok = true, want false")
	}

	// Timezone exemplar city reverse lookups.
	if tz, ok := names.TimezoneCityByName("Nova York", "pt"); !ok || tz.ID != "America/New_York" {
		t.Fatalf("TimezoneCityByName(Nova York, pt) = (%+v, %v), want America/New_York", tz, ok)
	}
	if tz, ok := names.TimezoneCityByName("Sao Paulo", "pt-BR"); !ok || tz.ID != "America/Sao_Paulo" {
		t.Fatalf("TimezoneCityByName(Sao Paulo, pt-BR) = (%+v, %v), want America/Sao_Paulo", tz, ok)
	}
	if tz, ok := names.TimezoneCityByAnyName("サンパウロ"); !ok || tz.ID != "America/Sao_Paulo" {
		t.Fatalf("TimezoneCityByAnyName(サンパウロ) = (%+v, %v), want America/Sao_Paulo", tz, ok)
	}
	if _, ok := names.TimezoneCityByName("Atlantis City", "en"); ok {
		t.Fatal("expected unknown timezone city to fail")
	}

	// Locale-aware currency formatting via CLDR localized symbols.
	if got, ok := names.FormatMinor(123456, currency.USD, choros.BR, "pt"); !ok || got != "US$ 1.234,56" {
		t.Fatalf("names.FormatMinor(USD, BR, pt) = (%q, %v), want US$ 1.234,56", got, ok)
	}
	if got, ok := names.FormatMinor(123456, currency.JPY, choros.BR, "pt"); !ok || got != "JP¥ 123.456" {
		t.Fatalf("names.FormatMinor(JPY, BR, pt) = (%q, %v), want JP¥ 123.456", got, ok)
	}
	if _, ok := names.FormatMinor(100, "ZZZ", choros.US, "en"); ok {
		t.Fatal("expected unknown currency to fail names.FormatMinor")
	}
}

func TestCurrencyAndLanguageNames(t *testing.T) {
	// Forward currency display names with BCP 47 fallback and case normalization.
	curTests := []struct {
		code currency.Code
		lang string
		want string
	}{
		{currency.BRL, "pt", "Real brasileiro"},
		{currency.BRL, "pt-BR", "Real brasileiro"},
		{currency.BRL, "pt-PT", "real brasileiro"},
		{currency.USD, "pt", "Dólar americano"},
		{currency.USD, "pt-PT", "dólar dos Estados Unidos"},
		{currency.USD, "en", "US Dollar"},
		{currency.JPY, "ja", "日本円"},
		{currency.SGD, "ms-SG", "Dolar Singapura"},
		{currency.SGD, "ta-SG", "சிங்கப்பூர் டாலர்"},
		{currency.EUR, "de", "Euro"},
		{"brl", "en", "Brazilian Real"},
	}
	for _, tc := range curTests {
		got, ok := names.Currency(tc.code, tc.lang)
		if !ok || got != tc.want {
			t.Errorf("Currency(%q, %q) = (%q, %v), want (%q, true)", tc.code, tc.lang, got, ok, tc.want)
		}
	}
	if _, ok := names.Currency("ZZZ", "en"); ok {
		t.Fatal("expected unknown currency ZZZ to return false")
	}

	// Reverse currency lookups (locale-scoped, fallback, diacritic-folded, cross-locale, active preference).
	if c, ok := names.CurrencyByName("real brasileiro", "pt-BR"); !ok || c.Code != currency.BRL {
		t.Fatalf("CurrencyByName(real brasileiro, pt-BR) = (%+v, %v), want BRL", c, ok)
	}
	if c, ok := names.CurrencyByName("dolar americano", "pt"); !ok || c.Code != currency.USD {
		t.Fatalf("CurrencyByName(dolar americano, pt) = (%+v, %v), want USD", c, ok)
	}
	if c, ok := names.CurrencyByAnyName("日本円"); !ok || c.Code != currency.JPY {
		t.Fatalf("CurrencyByAnyName(日本円) = (%+v, %v), want JPY", c, ok)
	}
	if c, ok := names.CurrencyByAnyName("Venezuelan Bolivar"); !ok || c.Code != currency.VES {
		t.Fatalf("CurrencyByAnyName(Venezuelan Bolivar) = (%+v, %v), want VES", c, ok)
	}
	if _, ok := names.CurrencyByName("Fake Coin", "en"); ok {
		t.Fatal("expected Fake Coin to fail")
	}

	// Forward language display names with BCP 47 fallback and ISO 639-2/3 alias normalization.
	langTests := []struct {
		code locale.LanguageCode
		lang string
		want string
	}{
		{"pt", "en", "Portuguese"},
		{"eng", "msa", "Inggeris"},
		{"en", "ta-IN", "ஆங்கிலம்"},
		{"por", "en", "Portuguese"},
		{"de", "pt", "alemão"},
		{"ja", "pt-BR", "japonês"},
		{"en", "zh-Hant-TW", "英文"},
		{"pt", "ja", "ポルトガル語"},
		{"es", "fr", "espagnol"},
	}
	for _, tc := range langTests {
		got, ok := names.Language(tc.code, tc.lang)
		if !ok || got != tc.want {
			t.Errorf("Language(%q, %q) = (%q, %v), want (%q, true)", tc.code, tc.lang, got, ok, tc.want)
		}
	}
	if _, ok := names.Language("zzz", "en"); ok {
		t.Fatal("expected unknown language zzz to return false")
	}

	// Reverse language lookups.
	if l, ok := names.LanguageByName("alemao", "pt"); !ok || l.Code != "de" {
		t.Fatalf("LanguageByName(alemao, pt) = (%+v, %v), want de", l, ok)
	}
	if l, ok := names.LanguageByName("英文", "zh-TW"); !ok || l.Code != "en" {
		t.Fatalf("LanguageByName(英文, zh-TW) = (%+v, %v), want en", l, ok)
	}
	if l, ok := names.LanguageByAnyName("ポルトガル語"); !ok || l.Code != "pt" {
		t.Fatalf("LanguageByAnyName(ポルトガル語) = (%+v, %v), want pt", l, ok)
	}
	if _, ok := names.LanguageByAnyName("KlingoneseXYZ"); ok {
		t.Fatal("expected KlingoneseXYZ to fail")
	}

	// Localized currency symbols and timezone exemplar cities.
	if sym, ok := names.CurrencySymbol("MYR", "ms-MY"); !ok || sym != "RM" {
		t.Fatalf("CurrencySymbol(MYR, ms-MY) = (%q, %v), want RM", sym, ok)
	}
	if city, ok := names.TimezoneCityByName("சிங்கப்பூர்", "ta-SG"); !ok || city.ID != "Asia/Singapore" {
		t.Fatalf("TimezoneCityByName(சிங்கப்பூர், ta-SG) = (%s, %v)", city.ID, ok)
	}
	if sym, ok := names.CurrencySymbol(currency.USD, "en"); !ok || sym != "$" {
		t.Fatalf("CurrencySymbol(USD, en) = (%q, %v), want $", sym, ok)
	}
	if sym, ok := names.CurrencySymbol(currency.USD, "pt"); !ok || sym != "US$" {
		t.Fatalf("CurrencySymbol(USD, pt) = (%q, %v), want US$", sym, ok)
	}
	if sym, ok := names.CurrencySymbol("jpy", "pt-BR"); !ok || sym != "JP¥" {
		t.Fatalf("CurrencySymbol(jpy, pt-BR) = (%q, %v), want JP¥", sym, ok)
	}
	if city, ok := names.TimezoneCity("America/Sao_Paulo", "ja"); !ok || city != "サンパウロ" {
		t.Fatalf("TimezoneCity(America/Sao_Paulo, ja) = (%q, %v)", city, ok)
	}
	if city, ok := names.TimezoneCity("America/New_York", "pt"); !ok || city != "Nova York" {
		t.Fatalf("TimezoneCity(America/New_York, pt) = (%q, %v)", city, ok)
	}
	if city, ok := names.TimezoneCity("Asia/Calcutta", "ja"); !ok || city != "コルカタ" {
		t.Fatalf("TimezoneCity(Asia/Calcutta, ja) = (%q, %v)", city, ok)
	}
}

func TestScriptsEndonymsAndTags(t *testing.T) {
	// Localized ISO 15924 script names + reverse lookups.
	for _, tc := range []struct {
		code locale.ScriptCode
		lang string
		want string
	}{
		{locale.ScriptCyrl, "pt", "cirílico"},
		{"cyrl", "pt-BR", "cirílico"},
		{locale.ScriptArab, "en", "Arabic"},
		{locale.ScriptLatn, "tam", "லத்தின்"},
		{locale.ScriptHant, "en", "Traditional"},
		{locale.ScriptJpan, "pt", "japonês"},
	} {
		got, ok := names.Script(tc.code, tc.lang)
		if !ok || got != tc.want {
			t.Errorf("Script(%q, %q) = (%q, %v), want (%q, true)", tc.code, tc.lang, got, ok, tc.want)
		}
	}
	if _, ok := names.Script("Zzzz_bad", "en"); ok {
		t.Fatal("expected invalid script to fail")
	}
	if sc, ok := names.ScriptByName("cirilico", "pt"); !ok || sc.Code != locale.ScriptCyrl {
		t.Fatalf("ScriptByName(cirilico, pt) = (%+v, %v), want Cyrl", sc, ok)
	}
	if sc, ok := names.ScriptByAnyName("アラビア文字"); !ok || sc.Code != locale.ScriptArab {
		t.Fatalf("ScriptByAnyName(アラビア文字) = (%+v, %v), want Arab", sc, ok)
	}

	// Native country and language endonyms (including languages beyond the 26 display locales).
	for code, want := range map[choros.Alpha2]string{
		choros.BR: "Brasil",
		choros.DE: "Deutschland",
		choros.GR: "Ελλάδα",
		choros.FI: "Suomi",
		choros.JP: "日本",
		choros.KR: "대한민국",
		choros.EG: "مصر",
		choros.TW: "台灣",
		"de":      "Deutschland",
	} {
		if got, ok := names.NativeCountry(code); !ok || got != want {
			t.Errorf("NativeCountry(%q) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}
	for code, want := range map[choros.LanguageCode]string{
		"pt":  "português",
		"por": "português",
		"de":  "Deutsch",
		"el":  "Ελληνικά",
		"fi":  "suomi",
		"ja":  "日本語",
		"ar":  "العربية",
	} {
		if got, ok := names.NativeLanguage(code); !ok || got != want {
			t.Errorf("NativeLanguage(%q) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}

	// BCP 47 Tag localized display formatting.
	for _, tc := range []struct {
		raw  string
		lang string
		want string
	}{
		{"pt-BR", "en", "Portuguese (Brazil)"},
		{"pt-BR", "pt", "português (Brasil)"},
		{"zh-Hant-TW", "en", "Chinese (Traditional, Taiwan)"},
		{"es-419", "es", "español (Latinoamérica)"},
		{"de", "pt", "alemão"},
	} {
		tag, err := locale.ParseBCP47(tc.raw)
		if err != nil {
			t.Fatalf("ParseBCP47(%q): %v", tc.raw, err)
		}
		if got, ok := names.Tag(tag, tc.lang); !ok || got != tc.want {
			t.Errorf("Tag(%q, %q) = (%q, %v), want (%q, true)", tc.raw, tc.lang, got, ok, tc.want)
		}
	}
}

func BenchmarkNamesCountryEntry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := names.CountryEntry("BR", "pt"); !ok {
			b.Fatal("expected BR/pt")
		}
	}
}

func BenchmarkNamesCurrency(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := names.Currency(currency.BRL, "pt"); !ok {
			b.Fatal("expected BRL/pt")
		}
	}
}

func BenchmarkNativeCountry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := names.NativeCountry(choros.GR); !ok {
			b.Fatal("expected GR")
		}
	}
}

func FuzzNamesGetAndByName(f *testing.F) {
	for _, seed := range []struct {
		code string
		lang string
		name string
	}{
		{"BR", "pt", "Brasil"},
		{"DE", "zh-Hant-TW", "德國"},
		{"SA", "es-CO", "Arabia Saudita"},
		{"PL", "pt-AO", "Polónia"},
		{"XX", "zz", ""},
		{"", "en_US_POSIX", "\xff"},
	} {
		f.Add(seed.code, seed.lang, seed.name)
	}
	f.Fuzz(func(t *testing.T, code, lang, name string) {
		_, _ = names.CountryEntry(choros.Alpha2(code), lang)
		_, _ = names.Country(choros.Alpha2(code), lang)
		_, _ = names.CountryShort(choros.Alpha2(code), lang)
		_, _ = names.Currency(currency.Code(code), lang)
		_, _ = names.Language(locale.LanguageCode(code), lang)
		_, _ = names.Script(locale.ScriptCode(code), lang)
		_, _ = names.NativeCountry(choros.Alpha2(code))
		_, _ = names.NativeLanguage(locale.LanguageCode(code))
		if c, ok := names.CountryByName(name, lang); ok && !c.Alpha2.IsValid() {
			t.Fatalf("ByName(%q, %q) returned invalid Alpha2 %q", name, lang, c.Alpha2)
		}
		if c, ok := names.CountryByAnyName(name); ok && !c.Alpha2.IsValid() {
			t.Fatalf("ByAnyName(%q) returned invalid Alpha2 %q", name, c.Alpha2)
		}
		if cur, ok := names.CurrencyByAnyName(name); ok && !currency.IsValid(cur.Code) {
			t.Fatalf("CurrencyByAnyName(%q) returned invalid code %q", name, cur.Code)
		}
		if _, ok := names.LanguageByAnyName(name); ok {
			_ = ok
		}
		if _, ok := names.ScriptByAnyName(name); ok {
			_ = ok
		}
		if r, ok := names.RegionByAnyName(name); ok && !r.Code.IsValid() {
			t.Fatalf("RegionByAnyName(%q) returned invalid RegionCode %q", name, r.Code)
		}
		if g, ok := names.GroupByAnyName(name); ok && !g.Code.IsValid() {
			t.Fatalf("GroupByAnyName(%q) returned invalid GroupCode %q", name, g.Code)
		}
	})
}

func TestNegotiatedLocaleFallback(t *testing.T) {
	tag, ok := locale.MatchAcceptLanguage("pt", []locale.Tag{{Language: "por"}})
	if !ok || tag.String() != "por" {
		t.Fatalf("unexpected negotiated tag %v, %v", tag, ok)
	}
	if got, ok := names.Country("DE", tag.String()); !ok || got != "Alemanha" {
		t.Errorf("Country(DE, %s) = %q, %v", tag, got, ok)
	}
	if got, ok := names.CountryByName("Alemanha", "POR-BR"); !ok || got.Alpha2 != "DE" {
		t.Errorf("CountryByName(Alemanha, POR-BR) = %s, %v", got.Alpha2, ok)
	}
}

func TestFallbackIgnoresExtensions(t *testing.T) {
	for tag, want := range map[string]string{
		"zh-x-tw": "德国", "zh-x-hant": "德国", "zh-u-tw": "德国",
		"zh-TW-x-hans": "德國", "zh-Hant-u-ca-chinese": "德國",
	} {
		if got, ok := names.Country("DE", tag); !ok || got != want {
			t.Errorf("Country(DE, %s) = %q, %v, want %q", tag, got, ok, want)
		}
	}
}

func TestSupportedLocaleAliases(t *testing.T) {
	for _, loc := range names.SupportedLocales() {
		tag, err := locale.ParseBCP47(loc)
		if err != nil {
			t.Fatal(err)
		}
		language, ok := locale.ByLanguage(tag.Language)
		if !ok || language.Alpha3 == "" {
			t.Fatalf("missing three-letter code for %s", loc)
		}
		tag.Language = locale.LanguageCode(language.Alpha3)
		for c := range choros.AllSeq() {
			want, found := names.Country(c.Alpha2, loc)
			if got, ok := names.Country(c.Alpha2, tag.String()); got != want || ok != found {
				t.Fatalf("Country(%s, %s) = %q, %v, want %q, %v for %s", c.Alpha2, tag, got, ok, want, found, loc)
			}
		}
	}
	for alias, loc := range map[string]string{"may": "ms", "ger": "de", "fre": "fr", "dut": "nl", "chi-TW": "zh-Hant"} {
		want, _ := names.Country("DE", loc)
		if got, ok := names.Country("DE", alias); !ok || got != want {
			t.Errorf("Country(DE, %s) = %q, %v, want %q", alias, got, ok, want)
		}
	}
}

func TestLocalizedGroupNames(t *testing.T) {
	for _, c := range []struct {
		code group.Code
		loc  string
		want string
	}{
		// CLDR names take precedence.
		{group.EU, "pt", "União Europeia"},
		{group.EU, "de", "Europäische Union"},
		{group.EZ, "pt", "zona do euro"},
		{group.EZ, "de", "Eurozone"},
		{group.UN, "pt", "Nações Unidas"},
		{group.UN, "de", "Vereinte Nationen"},
		// Reviewed Wikidata labels.
		{group.NATO, "de", "Nordatlantikvertragsorganisation"},
		{group.NATO, "fr", "Organisation du Traité de l'Atlantique Nord"},
		{group.NATO, "ja", "北大西洋条約機構"},
		{group.NATO, "ar", "حلف شمال الأطلسي"},
		{group.NATO, "he", "נאט\"ו"},
		{group.G7, "de", "G7"},
		{group.G7, "nl", "Groep van Zeven"},
		{group.G7, "ru", "Большая семёрка"},
		{group.AU, "pt", "União Africana"},
		{group.AU, "es-419", "Unión Africana"},
		{group.OECD, "pt", "Organização para a Cooperação e Desenvolvimento Econômico"},
		{group.OECD, "pt-PT", "Organização para a Cooperação e Desenvolvimento Económico"},
		{group.EFTA, "pt", "Associação Europeia de Livre Comércio"},
		{group.EFTA, "pt-PT", "Associação Europeia de Comércio Livre"},
		{group.BRICS, "ru", "БРИКС"},
		{group.COMMONWEALTH, "es", "Mancomunidad de Naciones"},
		{group.ASEAN, "zh", "东南亚国家联盟"},
		{group.ASEAN, "zh-Hant", "東南亞國家聯盟"},
		// Missing label falls back along the BCP 47 chain.
		{group.OPEC, "zh-Hant", "石油输出国组织"},
	} {
		if got, ok := names.Group(c.code, c.loc); !ok || got != c.want {
			t.Errorf("Group(%s, %s) = (%q, %v), want %q", c.code, c.loc, got, ok, c.want)
		}
	}

	// Labels rejected in review, and locales with no label and no parent.
	for _, c := range []struct {
		code group.Code
		loc  string
	}{
		{group.NATO, "it"},
		{group.SCHENGEN, "hi"},
		{group.SEPA, "nl"},
		{group.COMMONWEALTH, "ja"},
	} {
		if got, ok := names.Group(c.code, c.loc); ok {
			t.Errorf("Group(%s, %s) = (%q, true), want false", c.code, c.loc, got)
		}
	}
}

func TestGroupNameReverseLookup(t *testing.T) {
	for _, g := range group.All() {
		for _, loc := range names.SupportedLocales() {
			name, ok := names.Group(g.Code, loc)
			if !ok {
				continue
			}
			if got, ok := names.GroupByName(name, loc); !ok || got.Code != g.Code {
				t.Errorf("GroupByName(%q, %s) = (%s, %v), want %s", name, loc, got.Code, ok, g.Code)
			}
			if got, ok := names.GroupByAnyName(name); !ok || got.Code != g.Code {
				t.Errorf("GroupByAnyName(%q) from %s = (%s, %v), want %s", name, loc, got.Code, ok, g.Code)
			}
		}
	}
}
