package travel_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros/travel"
)

func ExampleByCountry() {
	jp, ok := travel.ByCountry("JP")
	if ok {
		fmt.Printf("drive=%s %dV/%dHz plugs=%v\n", jp.DrivingSide, jp.Voltage, jp.Frequency, jp.PlugTypes)
	}
	// Output:
	// drive=left 100V/50Hz plugs=[A B]
}

func ExampleIsEmergencyNumber() {
	fmt.Println("US 911:", travel.IsEmergencyNumber("US", "911"))
	fmt.Println("BR 190:", travel.IsEmergencyNumber("BR", "190"))
	// Output:
	// US 911: true
	// BR 190: true
}

func ExampleByPlugType() {
	for _, info := range travel.ByPlugType(travel.PlugN) {
		fmt.Println(info.Country)
	}
	// Output:
	// BR
	// ZA
}
