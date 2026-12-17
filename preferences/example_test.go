package preferences_test

import (
	"fmt"

	"github.com/cesarsl/choros/preferences"
)

func ExampleByCountry() {
	p, ok := preferences.ByCountry("BR")
	if ok {
		fmt.Printf("lang=%s units=%s temp=%s date=%s clock=%s cal=%s num=%s\n",
			p.PreferredLanguage, p.MeasurementSystem, p.TemperatureUnit,
			p.DateOrder, p.HourCycle, p.Calendar, p.NumberingSystem)
	}
	// Output:
	// lang=pt units=metric temp=celsius date=DMY clock=24h cal=gregorian num=latn
}
