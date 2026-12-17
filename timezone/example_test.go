package timezone_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/timezone"
)

func ExampleResolve() {
	tz, ok := timezone.Resolve("Asia/Calcutta")
	if ok {
		fmt.Printf("%s -> countries=%v\n", tz.ID, tz.Countries)
	}
	// Output:
	// Asia/Kolkata -> countries=[IN]
}

func ExampleNearest() {
	tz, _ := timezone.Nearest(choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333})
	fmt.Println(tz.ID)
	// Output:
	// America/Sao_Paulo
}
