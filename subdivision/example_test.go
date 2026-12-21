package subdivision_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros/subdivision"
)

func ExampleByName() {
	sp, ok := subdivision.ByName("BR", "Sao Paulo")
	if ok {
		fmt.Printf("%s: %s (%s)\n", sp.Code, sp.Name, sp.Category)
	}
	// Output:
	// BR-SP: São Paulo (State)
}

func ExampleByCategory() {
	states := subdivision.ByCategory("BR", "state")
	fmt.Println("BR states:", len(states))
	// Output:
	// BR states: 26
}
