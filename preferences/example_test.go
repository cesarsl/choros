package preferences_test

import (
	"fmt"

	"github.com/cesarsl/choros/preferences"
)

func ExampleByCountry() {
	p, ok := preferences.ByCountry("BR")
	if ok {
		fmt.Printf("lang=%s units=%s temp=%s date=%s clock=%s\n",
			p.PreferredLanguage, p.MeasurementSystem, p.TemperatureUnit, p.DateOrder, p.HourCycle)
	}
	// Output:
	// lang=pt units=metric temp=celsius date=DMY clock=24h
}

func ExampleValidatePostalCode() {
	fmt.Println("BR valid:", preferences.ValidatePostalCode("BR", "01310-100"))
	fmt.Println("US valid:", preferences.ValidatePostalCode("US", "94107"))
	// Output:
	// BR valid: true
	// US valid: true
}
