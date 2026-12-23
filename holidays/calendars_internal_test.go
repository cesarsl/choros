package holidays

import (
	"cmp"
	"slices"
	"strings"
	"testing"
)

// Lookups use binary search, so the generated tables must stay sorted.
func TestCalendarsSorted(t *testing.T) {
	if !slices.IsSortedFunc(calendars, func(a, b areaCalendar) int { return strings.Compare(a.area, b.area) }) {
		t.Error("calendars are not sorted by area")
	}
	for i, c := range calendars {
		if i > 0 && calendars[i-1].area == c.area {
			t.Errorf("duplicate area %s", c.area)
		}
		for j, y := range c.years {
			if j > 0 && cmp.Compare(c.years[j-1].year, y.year) >= 0 {
				t.Errorf("%s: %d is out of order", c.area, y.year)
			}
			if len(entriesFor(c.area, y.year)) != len(y.entries) || len(y.entries) == 0 {
				t.Errorf("%s %d: lookup does not find its entries", c.area, y.year)
			}
		}
	}
	if yearsFor("ZZ") != nil || entriesFor("BR", 1) != nil || entriesFor("", 2026) != nil {
		t.Error("missing calendars must return nil")
	}
}
