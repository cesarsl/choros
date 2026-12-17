package names_test

import (
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/names"
)

func TestLocalizedNames(t *testing.T) {
	locales := names.SupportedLocales()
	if len(locales) != 24 {
		t.Fatalf("expected 24 supported locales, got %d", len(locales))
	}

	tests := []struct {
		code choros.Alpha2
		lang choros.LanguageCode
		want string
	}{
		{"BR", "en", "Brazil"},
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

	shortUS, ok := names.Short("US", "pt")
	if !ok || shortUS != "EUA" {
		t.Errorf("Short(US, pt) = (%q, %v), want (EUA, true)", shortUS, ok)
	}
}

func TestLocalizedByName(t *testing.T) {
	c, ok := names.ByName("alemanha", "pt")
	if !ok || c.Alpha2 != "DE" {
		t.Fatalf("ByName(alemanha, pt) = (%+v, %v), want DE", c, ok)
	}

	// Script and regional overrides (including diacritic-insensitive lookup).
	pl, ok := names.ByName("Polónia", "pt-PT")
	if !ok || pl.Alpha2 != "PL" {
		t.Fatalf("ByName(Polónia, pt-PT) = (%+v, %v), want PL", pl, ok)
	}
	plFolded, ok := names.ByName("Polonia", "pt-PT")
	if !ok || plFolded.Alpha2 != "PL" {
		t.Fatalf("ByName(Polonia, pt-PT) = (%+v, %v), want PL", plFolded, ok)
	}
	if c, ok := names.ByAnyName("Aland"); !ok || c.Alpha2 != "AX" {
		t.Fatalf("ByAnyName(Aland) = (%+v, %v), want AX", c, ok)
	}
	deHant, ok := names.ByName("德國", "zh-Hant-TW")
	if !ok || deHant.Alpha2 != "DE" {
		t.Fatalf("ByName(德國, zh-Hant-TW) = (%+v, %v), want DE", deHant, ok)
	}
	saLatAm, ok := names.ByName("Arabia Saudita", "es-CO")
	if !ok || saLatAm.Alpha2 != "SA" {
		t.Fatalf("ByName(Arabia Saudita, es-CO) = (%+v, %v), want SA", saLatAm, ok)
	}

	// Short form lookup in locale.
	us, ok := names.ByName("EUA", "pt")
	if !ok || us.Alpha2 != "US" {
		t.Fatalf("ByName(EUA, pt) = (%+v, %v), want US", us, ok)
	}

	// Cross-locale lookup.
	for _, query := range []string{"Deutschland", "Allemagne", "Alemanha", "ドイツ", "Германия", "德國"} {
		got, ok := names.ByAnyName(query)
		if !ok || got.Alpha2 != "DE" {
			t.Errorf("ByAnyName(%q) = (%s, %v), want DE", query, got.Alpha2, ok)
		}
	}

	if _, ok := names.ByName("Atlantis", "pt"); ok {
		t.Fatal("expected Atlantis to fail")
	}
	if _, ok := names.ByName("Brazil", "zz"); ok {
		t.Fatal("expected unknown locale zz to fail")
	}

	// Localized UN M.49 regions & CLDR groups.
	if r, ok := names.Region("005", "pt"); !ok || r != "América do Sul" {
		t.Fatalf("Region(005, pt) = (%q, %v), want América do Sul", r, ok)
	}
	if r, ok := names.Region("150", "de"); !ok || r != "Europa" {
		t.Fatalf("Region(150, de) = (%q, %v), want Europa", r, ok)
	}
	if g, ok := names.Group(group.EU, "pt"); !ok || g != "União Europeia" {
		t.Fatalf("Group(EU, pt) = (%q, %v), want União Europeia", g, ok)
	}
	if g, ok := names.Group(group.EZ, "en"); !ok || g != "Eurozone" {
		t.Fatalf("Group(EZ, en) = (%q, %v), want Eurozone", g, ok)
	}
	if _, ok := names.Group(group.G7, "en"); ok {
		t.Fatal("expected non-CLDR group G7 to return ok=false")
	}
}

func BenchmarkNamesGet(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := names.Get("BR", "pt"); !ok {
			b.Fatal("expected BR/pt")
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
		_, _ = names.Get(choros.Alpha2(code), choros.LanguageCode(lang))
		_, _ = names.Country(choros.Alpha2(code), choros.LanguageCode(lang))
		_, _ = names.Short(choros.Alpha2(code), choros.LanguageCode(lang))
		if c, ok := names.ByName(name, choros.LanguageCode(lang)); ok && !c.Alpha2.IsValid() {
			t.Fatalf("ByName(%q, %q) returned invalid Alpha2 %q", name, lang, c.Alpha2)
		}
		if c, ok := names.ByAnyName(name); ok && !c.Alpha2.IsValid() {
			t.Fatalf("ByAnyName(%q) returned invalid Alpha2 %q", name, c.Alpha2)
		}
	})
}
