package group_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros/group"
)

func ExampleIsMember() {
	fmt.Println("DE in EU:", group.IsMember("DE", "EU"))
	fmt.Println("CH in SCHENGEN:", group.IsMember("CH", "SCHENGEN"))
	fmt.Println("BR in MERCOSUR:", group.IsMember("BR", "MERCOSUR"))
	// Output:
	// DE in EU: true
	// CH in SCHENGEN: true
	// BR in MERCOSUR: true
}

func ExampleByCode() {
	g7, ok := group.ByCode("G7")
	if ok {
		fmt.Printf("%s: %v\n", g7.Name, g7.Members)
	}
	// Output:
	// Group of Seven: [CA DE FR GB IT JP US]
}

func ExampleByCategory() {
	for _, g := range group.ByCategory(group.CategoryMilitary) {
		fmt.Printf("%s (%s)\n", g.Code, g.Name)
	}
	// Output:
	// NATO (North Atlantic Treaty Organization)
}
