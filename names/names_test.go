package names_test

import (
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/names"
)

func TestLocalizedNames(t *testing.T) {
	locales := names.SupportedLocales()
	if len(locales) != 20 {
		t.Fatalf("expected 20 supported locales, got %d", len(locales))
	}

	tests := []struct {
		code choros.Alpha2
		lang choros.LanguageCode
		want string
	}{
		{"BR", "en", "Brazil"},
		{"BR", "pt", "Brasil"},
		{"BR", "pt-BR", "Brasil"},
		{"DE", "pt", "Alemanha"},
		{"DE", "de", "Deutschland"},
		{"DE", "fr", "Allemagne"},
		{"DE", "ja", "ドイツ"},
		{"JP", "zh", "日本"},
		{"US", "es", "Estados Unidos"},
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

	// Short form lookup in locale.
	us, ok := names.ByName("EUA", "pt")
	if !ok || us.Alpha2 != "US" {
		t.Fatalf("ByName(EUA, pt) = (%+v, %v), want US", us, ok)
	}

	// Cross-locale lookup.
	for _, query := range []string{"Deutschland", "Allemagne", "Alemanha", "ドイツ", "Германия"} {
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
}

func BenchmarkNamesGet(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := names.Get("BR", "pt"); !ok {
			b.Fatal("expected BR/pt")
		}
	}
}
