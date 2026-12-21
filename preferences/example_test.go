package preferences_test

import (
	"fmt"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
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

func ExampleBusinessDaysBetween() {
	fri := time.Date(2026, time.December, 18, 0, 0, 0, 0, time.UTC)
	sun := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	fmt.Printf("US=%d SA=%d\n",
		preferences.BusinessDaysBetween(choros.US, fri, sun),
		preferences.BusinessDaysBetween(choros.SA, fri, sun))
	// Output:
	// US=1 SA=0
}
