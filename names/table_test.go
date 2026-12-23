package names

import (
	"slices"
	"testing"
)

func TestTableGet(t *testing.T) {
	if _, ok := (table[string, int]{}).get("a"); ok {
		t.Fatal("empty table: get reported a key")
	}

	tb := table[string, int]{{"b", 2}, {"d", 4}, {"f", 6}}
	tests := []struct {
		name string
		key  string
		want int
		ok   bool
	}{
		{"first", "b", 2, true},
		{"last", "f", 6, true},
		{"middle", "d", 4, true},
		{"missing below", "a", 0, false},
		{"missing below first with empty key", "", 0, false},
		{"missing between", "c", 0, false},
		{"missing above", "z", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tb.get(tt.key)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("get(%q) = %d, %v; want %d, %v", tt.key, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestLocaleTableGetMissingLocale(t *testing.T) {
	lt := localeTable[string, int]{
		{locale: "en", rows: table[string, int]{{"a", 1}}},
	}
	if v, ok := lt.get("en", "a"); !ok || v != 1 {
		t.Fatalf("get(en, a) = %d, %v; want 1, true", v, ok)
	}
	if rows := lt.rows("fr"); rows != nil {
		t.Fatalf("rows(fr) = %v; want nil", rows)
	}
	if v, ok := lt.get("fr", "a"); ok {
		t.Fatalf("get(fr, a) = %d, true; want missing", v)
	}
	if v, ok := lt.get("en", "missing"); ok {
		t.Fatalf("get(en, missing) = %d, true; want missing", v)
	}
}

func TestKeyMapAndLocaleMapGet(t *testing.T) {
	km := keyMap[int]{"a": 1}
	if v, ok := km.get("a"); !ok || v != 1 {
		t.Fatalf("keyMap.get(a) = %d, %v; want 1, true", v, ok)
	}
	if v, ok := km.get("missing"); ok {
		t.Fatalf("keyMap.get(missing) = %d, true; want missing", v)
	}

	lm := localeMap[int]{"en": keyMap[int]{"a": 1}}
	if v, ok := lm.get("en", "a"); !ok || v != 1 {
		t.Fatalf("localeMap.get(en, a) = %d, %v; want 1, true", v, ok)
	}
	if v, ok := lm.get("en", "missing"); ok {
		t.Fatalf("localeMap.get(en, missing) = %d, true; want missing", v)
	}
	if v, ok := lm.get("fr", "a"); ok {
		t.Fatalf("localeMap.get(fr, a) = %d, true; want missing for missing locale", v)
	}
}

// checkStrictlySorted fails when keys are not strictly ascending, which binary
// search requires and which also rules out duplicate keys.
func checkStrictlySorted[K ~string, V any](t *testing.T, name string, tb table[K, V]) {
	t.Helper()
	for i := 1; i < len(tb); i++ {
		if !(tb[i-1].key < tb[i].key) {
			t.Errorf("%s: row %d key %q does not follow %q", name, i, tb[i].key, tb[i-1].key)
		}
	}
}

// checkLocaleTable checks that each locale appears once, is a supported locale,
// and has sorted rows.
func checkLocaleTable[K ~string, V any](t *testing.T, name string, lt localeTable[K, V]) {
	t.Helper()
	seen := make(map[string]bool, len(lt))
	for _, lr := range lt {
		if seen[lr.locale] {
			t.Errorf("%s: duplicate locale %q", name, lr.locale)
		}
		seen[lr.locale] = true
		if !slices.Contains(supportedLocales, lr.locale) {
			t.Errorf("%s: locale %q is not in supportedLocales", name, lr.locale)
		}
		if len(lr.rows) == 0 {
			t.Errorf("%s: locale %q has no rows", name, lr.locale)
		}
		checkStrictlySorted(t, name+"["+lr.locale+"]", lr.rows)
	}
}

func TestGeneratedTablesSorted(t *testing.T) {
	checkLocaleTable(t, "byLocale", byLocale)
	checkLocaleTable(t, "byLocaleName", byLocaleName)
	checkStrictlySorted(t, "byAnyName", byAnyName)
	checkLocaleTable(t, "regionsByLocale", regionsByLocale)
	checkLocaleTable(t, "groupsByLocale", groupsByLocale)
	checkLocaleTable(t, "currenciesByLocale", currenciesByLocale)
	checkLocaleTable(t, "currencySymbolsByLocale", currencySymbolsByLocale)
	checkLocaleTable(t, "timezoneCitiesByLocale", timezoneCitiesByLocale)
	checkLocaleTable(t, "languagesByLocale", languagesByLocale)
	checkLocaleTable(t, "scriptsByLocale", scriptsByLocale)
	checkStrictlySorted(t, "nativeCountries", nativeCountries)
	checkStrictlySorted(t, "nativeLanguages", nativeLanguages)
}

func TestCountryNameEntry(t *testing.T) {
	plain := countryName{name: "Brazil"}
	if got := plain.entry(); got != (Entry{Name: "Brazil"}) {
		t.Fatalf("entry without alt names = %+v; want only Name", got)
	}

	alt := countryName{name: "United States", alt: &altNames{short: "USA", variant: "United States of America"}}
	want := Entry{Name: "United States", Short: "USA", Variant: "United States of America"}
	if got := alt.entry(); got != want {
		t.Fatalf("entry with alt names = %+v; want %+v", got, want)
	}

	partial := countryName{name: "Czechia", alt: &altNames{short: "Czechia"}}
	if got := partial.entry(); got != (Entry{Name: "Czechia", Short: "Czechia"}) {
		t.Fatalf("entry with short only = %+v", got)
	}
}
