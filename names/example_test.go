package names_test

import (
	"fmt"

	"github.com/cesarsl/choros/names"
)

func ExampleCountry() {
	de, _ := names.Country("DE", "pt")
	sa, _ := names.Country("SA", "es-CO")
	fmt.Printf("DE(pt)=%s SA(es-CO)=%s\n", de, sa)
	// Output:
	// DE(pt)=Alemanha SA(es-CO)=Arabia Saudita
}

func ExampleByAnyName() {
	c, ok := names.ByAnyName("Deutschland")
	if ok {
		fmt.Println(c.Alpha2)
	}
	// Output:
	// DE
}
