package search_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/search"
)

func ExampleCountries() {
	for _, query := range []string{"Brazli", "Deutschland", "Ελλάδα", "🇯🇵"} {
		matches := search.Countries(query)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s (%s)\n", query, matches[0].Alpha2, matches[0].Name)
		}
	}
	// Output:
	// Brazli -> BR (Brazil)
	// Deutschland -> DE (Germany)
	// Ελλάδα -> GR (Greece)
	// 🇯🇵 -> JP (Japan)
}

func ExampleCurrencies() {
	for _, q := range []string{"$", "r$", "Real brasileiro", "日本円"} {
		matches := search.Currencies(q)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s\n", q, matches[0].Code)
		}
	}
	// Output:
	// $ -> USD
	// r$ -> BRL
	// Real brasileiro -> BRL
	// 日本円 -> JPY
}

func ExampleSubdivisions() {
	sp := search.Subdivisions("São Paulo", choros.BR)
	ca := search.Subdivisions("CA", choros.US)
	fmt.Printf("%s %s\n", sp[0].Code, ca[0].Code)
	// Output:
	// BR-SP US-CA
}

func ExampleTimezones() {
	for _, q := range []string{"São Paulo", "calcutta", "tokoy"} {
		matches := search.Timezones(q)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s\n", q, matches[0].ID)
		}
	}
	// Output:
	// São Paulo -> America/Sao_Paulo
	// calcutta -> Asia/Kolkata
	// tokoy -> Asia/Tokyo
}

func ExampleLanguages() {
	for _, q := range []string{"por", "Deutsch", "alemao"} {
		matches := search.Languages(q)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s (%s)\n", q, matches[0].Code, matches[0].Name)
		}
	}
	// Output:
	// por -> pt (Portuguese)
	// Deutsch -> de (German)
	// alemao -> de (German)
}

func ExampleScripts() {
	for _, q := range []string{"Latn", "cirilico"} {
		matches := search.Scripts(q)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s (%s)\n", q, matches[0].Code, matches[0].Name)
		}
	}
	// Output:
	// Latn -> Latn (Latin)
	// cirilico -> Cyrl (Cyrillic)
}

func ExampleGroups() {
	for _, q := range []string{"Uniao Europeia", "Schengn"} {
		matches := search.Groups(q)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s\n", q, matches[0].Code)
		}
	}
	// Output:
	// Uniao Europeia -> EU
	// Schengn -> SCHENGEN
}
