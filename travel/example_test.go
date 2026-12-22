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

func ExamplePlugDetails() {
	info, ok := travel.PlugDetails(travel.PlugJ)
	if ok {
		for _, v := range info.Variants {
			fmt.Printf("Type %s: %d pins, grounded=%t, %g A\n", info.Type, v.Pins, v.Grounded, v.RatedAmps)
		}
	}
	// Output:
	// Type J: 3 pins, grounded=true, 10 A
}

func ExampleElectricalStandards() {
	for _, supply := range travel.ElectricalStandards("BR") {
		fmt.Printf("%d V, %d Hz\n", supply.Voltage, supply.Frequency)
	}
	// Output:
	// 127 V, 60 Hz
	// 220 V, 60 Hz
}

func ExampleSocketDetails() {
	socket, ok := travel.SocketDetails(travel.PlugJ)
	if ok {
		fmt.Println(socket.Accepts)
	}
	// Output: [C J]
}

func ExamplePlugDescription() {
	desc, ok := travel.PlugDescription(travel.PlugC, "pt-BR")
	if ok {
		fmt.Println(desc)
	}
	// Output: O Europlug tem dois pinos redondos e não possui contato de terra.
}

func ExamplePlugUsages() {
	for _, u := range travel.PlugUsages("BR") {
		fmt.Println(u.Type, u.Status)
		if u.Standard != "" {
			fmt.Println(u.Standard)
		}
	}
	// Output:
	// C unknown
	// N mandatory
	// ABNT NBR 14136
}
