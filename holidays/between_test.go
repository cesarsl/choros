package holidays_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestBetween(t *testing.T) {
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	br := holidays.ForCountry(choros.BR)
	years := br.Coverage()
	first, last := years[0], years[len(years)-1]
	west := time.FixedZone("west", -10*3600)

	tests := []struct {
		name       string
		cal        holidays.Calendar
		start, end time.Time
		want       []string
		noCoverage bool
	}{
		{"crosses a year", br, day(2026, 12, 25), day(2027, 1, 2), []string{"2026-12-25", "2026-12-31", "2027-01-01"}, false},
		{"end is excluded", br, day(2026, 12, 20), day(2026, 12, 25), []string{"2026-12-24"}, false},
		{"reversed", br, day(2027, 1, 2), day(2026, 12, 25), []string{"2026-12-25", "2026-12-31", "2027-01-01"}, false},
		{"includes optional days", br, day(2026, 2, 16), day(2026, 2, 17), []string{"2026-02-16"}, false},
		{"equal dates", br, day(2026, 12, 25), day(2026, 12, 25), nil, false},
		{"clock times are ignored", br, day(2026, 12, 25).Add(23 * time.Hour), day(2026, 12, 26).Add(time.Hour), []string{"2026-12-25"}, false},
		{"local dates", br, time.Date(2026, 12, 25, 20, 0, 0, 0, west), time.Date(2026, 12, 26, 20, 0, 0, 0, west), []string{"2026-12-25"}, false},
		{"ends on January 1 without coverage", br, day(last, 12, 31), day(last+1, 1, 1), nil, false},
		{"runs into a missing year", br, day(last, 12, 1), day(last+1, 1, 2), nil, true},
		{"starts in a missing year", br, day(first-1, 12, 31), day(first, 2, 1), nil, true},
		{"equal dates without coverage", br, day(last+1, 1, 1), day(last+1, 1, 1), nil, true},
		{"zero calendar", holidays.Calendar{}, day(2026, 1, 1), day(2026, 2, 1), nil, true},
		{"very long range", br, day(first, 1, 1), day(1<<30, 1, 1), nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.cal.Between(tt.start, tt.end)
			if errors.Is(err, holidays.ErrNoCoverage) != tt.noCoverage || (err != nil) != tt.noCoverage {
				t.Fatalf("error = %v, want no coverage %v", err, tt.noCoverage)
			}
			var dates []string
			for _, h := range got {
				dates = append(dates, h.Date.Format(time.DateOnly))
			}
			if !reflect.DeepEqual(dates, tt.want) {
				t.Errorf("got %v, want %v", dates, tt.want)
			}
		})
	}

	sp := holidays.ForSubdivision("BR-SP")
	got, err := sp.Between(day(2026, 1, 1), day(2027, 1, 1))
	if err != nil || !reflect.DeepEqual(got, sp.Holidays(2026)) {
		t.Errorf("full year differs from Holidays: %v, %v", got, err)
	}
	national, err := holidays.Between("br", day(2026, 1, 1), day(2027, 1, 1))
	if err != nil || !reflect.DeepEqual(national, holidays.ByCountry(choros.BR, 2026)) {
		t.Errorf("package function differs from ByCountry: %v, %v", national, err)
	}
}
