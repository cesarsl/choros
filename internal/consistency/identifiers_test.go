package consistency_test

import (
	"database/sql"
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

type identifier interface {
	encoding.TextUnmarshaler
	fmt.Stringer
	sql.Scanner
}

func checkIdentifiers(t *testing.T, decode func(identifier, string) error) {
	t.Helper()
	for _, tc := range []struct {
		dst                       identifier
		valid, canonical, invalid string
	}{
		{new(choros.Alpha2), "us", "US", "uſ"},
		{new(choros.Alpha3), "Usa", "USA", "uſa"},
		{new(choros.CurrencyCode), "usd", "USD", "uſd"},
		{new(choros.LanguageCode), "KO", "ko", "Ko"},
		{new(choros.ScriptCode), "lATN", "Latn", "ſatn"},
		{new(locale.Tag), "ko-kr", "ko-KR", "Ko-KR"},
		{new(group.Code), "sepa", "SEPA", "ſepa"},
		{new(historic.Code), "suhh", "SUHH", "ſuhh"},
		{new(subdivision.Code), "us-ca", "US-CA", "uſ-ca"},
		{new(timezone.ID), "asia/kolkata", "Asia/Kolkata", "Asia/Kolkata"},
	} {
		t.Run(tc.canonical, func(t *testing.T) {
			if err := decode(tc.dst, "\u00a0"+tc.valid+" "); err != nil || tc.dst.String() != tc.canonical {
				t.Fatalf("decode %q: got %q, %v", tc.valid, tc.dst, err)
			}
			if err := decode(tc.dst, tc.invalid); err == nil || tc.dst.String() != tc.canonical {
				t.Errorf("decode %q must fail without changing the receiver: got %q, %v", tc.invalid, tc.dst, err)
			}
		})
	}
}

func TestIdentifierCodecs(t *testing.T) {
	for name, decode := range map[string]func(identifier, string) error{
		"text":     func(dst identifier, s string) error { return dst.UnmarshalText([]byte(s)) },
		"json":     func(dst identifier, s string) error { b, _ := json.Marshal(s); return json.Unmarshal(b, dst) },
		"sql":      func(dst identifier, s string) error { return dst.Scan(s) },
		"sqlBytes": func(dst identifier, s string) error { return dst.Scan([]byte(s)) },
	} {
		t.Run(name, func(t *testing.T) { checkIdentifiers(t, decode) })
	}
}

func withPresence(value any, ok bool) any {
	return []any{value, ok}
}

func countryResults(code choros.Alpha2) map[string]any {
	return map[string]any{
		"choros":      withPresence(choros.ByAlpha2(code)),
		"address":     withPresence(address.ByCountry(code)),
		"currency":    currency.ByCountry(code),
		"geo":         geo.Neighbors(code),
		"group":       group.ByCountry(code),
		"holidays":    holidays.Coverage(code),
		"locale":      locale.ByCountry(code),
		"names":       withPresence(names.NativeCountry(code)),
		"phone":       withPresence(phone.ByCountry(code)),
		"preferences": withPresence(preferences.ByCountry(code)),
		"subdivision": subdivision.ByCountry(code),
		"timezone":    timezone.ByCountry(code),
		"travel":      withPresence(travel.ByCountry(code)),
	}
}

func TestCountryNormalization(t *testing.T) {
	check := func(raw, canonical choros.Alpha2) {
		got := countryResults(raw)
		for pkg, want := range countryResults(canonical) {
			if !reflect.DeepEqual(got[pkg], want) {
				t.Errorf("%s: lookup of %q differs from %q", pkg, raw, canonical)
			}
		}
	}
	for c := range choros.AllSeq() {
		check(choros.Alpha2(" "+strings.ToLower(string(c.Alpha2))+" "), c.Alpha2)
	}
	check("uſ", "XX")
}

func TestIdentifierLookups(t *testing.T) {
	_, country := choros.ByAlpha3("uſa")
	_, currencyFound := currency.ByCode("uſd")
	_, language := locale.ByLanguage("Ko")
	_, region := subdivision.ByCode("uſ-ca")
	_, zone := timezone.Canonical("Asia/Kolkata")
	if country || currencyFound || language || region || zone || group.IsMember("ID", "aſean") ||
		len(choros.ByLanguage("Ko")) != 0 || len(choros.ByCurrency("uſd")) != 0 {
		t.Error("non-ASCII identifier resolved")
	}
	if c, ok := choros.ByName("Türkiye"); !ok || c.Alpha2 != "TR" {
		t.Error("Unicode name lookup failed")
	}
}
