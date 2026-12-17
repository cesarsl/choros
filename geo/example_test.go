package geo_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/geo"
)

func ExampleNeighbors() {
	fmt.Println("US neighbors:", geo.Neighbors("US"))
	fmt.Println("BR borders AR:", geo.SharesBorder("BR", "AR"))
	fmt.Println("CH landlocked:", geo.IsLandlocked("CH"))
	fmt.Println("JP island:", geo.IsIsland("JP"))
	// Output:
	// US neighbors: [CA MX]
	// BR borders AR: true
	// CH landlocked: true
	// JP island: true
}

func ExampleNearest() {
	c, _ := geo.Nearest(choros.Coordinates{Latitude: 35.6762, Longitude: 139.6503})
	fmt.Println(c.Alpha2)
	// Output:
	// JP
}
