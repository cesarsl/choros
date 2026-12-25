package holidays_test

import (
	"errors"
	"fmt"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func ExampleIsHoliday() {
	christmas := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	fmt.Println(holidays.IsHoliday(choros.BR, christmas))
	// Output:
	// true
}

func ExampleHolidayOn() {
	carnival := time.Date(2026, time.February, 16, 0, 0, 0, 0, time.UTC)
	h, ok := holidays.HolidayOn(choros.BR, carnival)
	fmt.Println(ok, h.Name, h.Type, holidays.IsHoliday(choros.BR, carnival))
	// Output:
	// true Carnaval optional false
}

func ExampleNextHoliday() {
	start := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	if h, ok := holidays.NextHoliday(choros.BR, start); ok {
		fmt.Printf("%s %s (%s)\n", h.Date.Format(time.DateOnly), h.Name, h.EnglishName())
	}
	// Output:
	// 2026-12-25 Natal (Christmas Day)
}

func ExampleAddBusinessDays() {
	thu := time.Date(2026, time.December, 24, 9, 0, 0, 0, time.UTC)
	next, err := holidays.AddBusinessDays(choros.BR, thu, 1)
	if err == nil {
		fmt.Println(next.Format(time.DateOnly))
	}
	// Output:
	// 2026-12-28
}

func ExampleBusinessDaysBetween() {
	start := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.December, 29, 0, 0, 0, 0, time.UTC)
	days, err := holidays.BusinessDaysBetween(choros.BR, start, end)
	if err == nil {
		fmt.Println(days)
	}
	// Output:
	// 2
}

func ExampleCalendar_Holidays() {
	for _, h := range holidays.ForSubdivision("BR-SP").Holidays(2026) {
		if h.Type == holidays.Regional {
			fmt.Printf("%s %s (%s)\n", h.Date.Format(time.DateOnly), h.Name, h.EnglishName())
		}
	}
	// Output:
	// 2026-07-09 Revolução Constitucionalista (Constitutionalist Revolution Day)
}

func ExampleForSubdivision() {
	bavaria := holidays.ForSubdivision("DE-BY")
	berlin := holidays.ForSubdivision("DE-BE")
	mon := time.Date(2026, time.January, 5, 9, 0, 0, 0, time.UTC)

	nextBY, _ := bavaria.AddBusinessDays(mon, 1) // skips Jan 6 (Epiphany)
	nextBE, _ := berlin.AddBusinessDays(mon, 1)
	fmt.Printf("DE-BY=%s DE-BE=%s\n", nextBY.Format(time.DateOnly), nextBE.Format(time.DateOnly))
	// Output:
	// DE-BY=2026-01-07 DE-BE=2026-01-06
}

func ExampleForCountry() {
	jp := holidays.ForCountry(choros.JP)
	fri := time.Date(2026, time.September, 18, 9, 0, 0, 0, time.UTC)
	next, _ := jp.AddBusinessDays(fri, 1) // skips Sep 21, Sep 22 (Citizen's Holiday), and Sep 23
	fmt.Println(next.Format(time.DateOnly))
	// Output:
	// 2026-09-24
}

func ExampleBetween() {
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, time.January, 31, 0, 0, 0, 0, time.UTC)
	entries, err := holidays.Between(choros.DE, start, end)
	if err == nil {
		for _, h := range entries {
			fmt.Println(h.Date.Format(time.DateOnly), h.EnglishName())
		}
	}
	// Output:
	// 2026-12-25 Christmas Day
	// 2026-12-26 Second Day of Christmas
	// 2027-01-01 New Year's Day
}

func ExampleBusinessDaysBetween_coverage() {
	start := time.Date(2030, time.December, 31, 0, 0, 0, 0, time.UTC)
	_, errHalfOpen := holidays.BusinessDaysBetween(choros.DE, start, time.Date(2031, time.January, 1, 0, 0, 0, 0, time.UTC))
	_, errUncovered := holidays.BusinessDaysBetween(choros.DE, start, time.Date(2031, time.January, 2, 0, 0, 0, 0, time.UTC))
	fmt.Printf("endJan1=%v endJan2NoCoverage=%v\n", errHalfOpen == nil, errors.Is(errUncovered, holidays.ErrNoCoverage))
	// Output:
	// endJan1=true endJan2NoCoverage=true
}
