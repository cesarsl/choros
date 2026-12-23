package holidays_test

import (
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestHolidayOn(t *testing.T) {
	tests := []struct {
		name     string
		cal      holidays.Calendar
		date     time.Time
		wantOK   bool
		wantName string
		wantType holidays.Type
		wantSub  string
	}{
		{"national day", holidays.ForCountry(choros.BR), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), true, "Confraternização Universal", holidays.National, ""},
		{"optional day", holidays.ForCountry(choros.BR), time.Date(2026, 2, 16, 0, 0, 0, 0, time.UTC), true, "Carnaval", holidays.Optional, ""},
		{"subdivision only", holidays.ForSubdivision("DE-BY"), time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC), true, "Heilige Drei Könige", holidays.Regional, "DE-BY"},
		{"subdivision day not national", holidays.ForCountry(choros.DE), time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC), false, "", "", ""},
		{"non-holiday", holidays.ForCountry(choros.BR), time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC), false, "", "", ""},
		{"uncovered year", holidays.ForCountry(choros.BR), time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), false, "", "", ""},
		{"zero calendar", holidays.Calendar{}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), false, "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, ok := tc.cal.HolidayOn(tc.date)
			if ok != tc.wantOK {
				t.Fatalf("HolidayOn(%s) ok = %v, want %v", tc.date.Format(time.DateOnly), ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if h.Name != tc.wantName || h.Type != tc.wantType || string(h.Subdivision) != tc.wantSub {
				t.Fatalf("HolidayOn = %+v, want name %q type %q subdivision %q", h, tc.wantName, tc.wantType, tc.wantSub)
			}
			if !h.Date.Equal(tc.date) {
				t.Fatalf("Date = %v, want %v", h.Date, tc.date)
			}
		})
	}
}

func TestHolidayOnOptionalDifferentFromIsHoliday(t *testing.T) {
	carnival := time.Date(2026, 2, 16, 0, 0, 0, 0, time.UTC)
	if holidays.IsHoliday(choros.BR, carnival) {
		t.Fatal("IsHoliday must not report optional days")
	}
	h, ok := holidays.HolidayOn(choros.BR, carnival)
	if !ok || h.Type != holidays.Optional {
		t.Fatalf("HolidayOn(BR, carnival) = (%+v, %v), want optional entry", h, ok)
	}
}

func TestHolidayOnUsesLocalDate(t *testing.T) {
	// 00:30 on 2026-01-01 at UTC+9 is still 2025-12-31 in UTC.
	local := time.FixedZone("UTC+9", 9*60*60)
	t1 := time.Date(2026, 1, 1, 0, 30, 0, 0, local)
	h, ok := holidays.HolidayOn(choros.BR, t1)
	if !ok || !h.Date.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("HolidayOn(local 2026-01-01) = (%+v, %v), want 2026-01-01", h, ok)
	}
	if _, ok := holidays.HolidayOn(choros.BR, t1.UTC()); ok {
		t.Fatal("HolidayOn must use the local date of t, not the UTC date")
	}
}

func TestHolidayOnPackageFunction(t *testing.T) {
	if _, ok := holidays.HolidayOn("XX", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); ok {
		t.Fatal("unsupported country must return false")
	}
	h, ok := holidays.HolidayOn(choros.BR, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if !ok || h.Country != choros.BR {
		t.Fatalf("HolidayOn(BR, 2026-01-01) = (%+v, %v)", h, ok)
	}
}
