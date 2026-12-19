package search_test

import (
	"fmt"

	"github.com/cesarsl/choros/search"
)

func ExampleCountries() {
	for _, query := range []string{"Brazli", "Deutschland", "🇯🇵"} {
		matches := search.Countries(query)
		if len(matches) > 0 {
			fmt.Printf("%s -> %s (%s)\n", query, matches[0].Alpha2, matches[0].Name)
		}
	}
	// Output:
	// Brazli -> BR (Brazil)
	// Deutschland -> DE (Germany)
	// 🇯🇵 -> JP (Japan)
}
