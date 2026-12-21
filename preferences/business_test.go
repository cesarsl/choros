package preferences_test

import (
	"math"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
)

func TestBusinessDayArithmetic(t *testing.T) {
	// Compare the week shortcut with stepping through a leap day, for every
	// starting weekday and the different weekend shapes in the catalog.
	base := time.Date(2024, 2, 25, 13, 45, 0, 42, time.UTC)
	for _, country := range []choros.Alpha2{choros.US, choros.SA, choros.IN, "XX"} {
		for i := range 7 {
			start := base.AddDate(0, 0, i)
			for _, step := range []int{-1, 1} {
				want := start
				for n := 0; n <= 35; n++ {
					if got := preferences.AddBusinessDays(country, start, n*step); got != want {
						t.Fatalf("%s %v %+d: got %v want %v", country, start, n*step, got, want)
					}
					for {
						want = want.AddDate(0, 0, step)
						if preferences.IsBusinessDay(country, want) {
							break
						}
					}
				}
			}
			count := 0
			for n := range 36 {
				end := start.AddDate(0, 0, n)
				if preferences.BusinessDaysBetween(country, start, end) != count || preferences.BusinessDaysBetween(country, end, start) != -count {
					t.Fatalf("%s %v to %v: expected ±%d", country, start, end, count)
				}
				if preferences.IsBusinessDay(country, end) {
					count++
				}
			}
		}
	}
}

func TestBusinessDayLargeIntervals(t *testing.T) {
	start := time.Date(2000, 1, 3, 0, 0, 0, 0, time.UTC) // Monday
	for _, n := range []int{-100000000, 100000000} {
		end := preferences.AddBusinessDays(choros.US, start, n)
		if end != start.AddDate(0, 0, n/5*7) || preferences.BusinessDaysBetween(choros.US, start, end) != n {
			t.Fatal("incorrect large interval", n, end)
		}
	}
	for _, n := range []int{math.MinInt, math.MaxInt} {
		if !preferences.AddBusinessDays(choros.US, start, n).IsZero() {
			t.Fatal("overflow", n)
		}
	}
}

func TestHolidayCallback(t *testing.T) {
	start := time.Date(2025, 1, 6, 10, 0, 0, 0, time.UTC)
	for _, n := range []int{-1, 1} {
		calls := 0
		got := preferences.AddBusinessDaysFunc(choros.US, start, n, func(d time.Time) bool {
			calls++
			if calls > 3660 || preferences.IsWeekend(choros.US, d) {
				t.Fatal("unexpected callback", calls, d)
			}
			return true
		})
		if !got.IsZero() || calls != 3660 {
			t.Errorf("got %v after %d calls", got, calls)
		}
	}
	got := preferences.AddBusinessDaysFunc(choros.US, start, -2, func(d time.Time) bool { return d.Day() == 3 })
	if got.Day() != 1 {
		t.Fatal(got)
	}

	// Overflow inside AddBusinessDays must stop immediately without invoking the callback on zero time.
	nearMax := time.Unix(math.MaxInt64-62135596800-3600, 0).UTC()
	if res := preferences.AddBusinessDaysFunc(choros.US, nearMax, 5, func(d time.Time) bool {
		if d.IsZero() {
			t.Fatal("callback invoked with zero time")
		}
		return false
	}); !res.IsZero() {
		t.Fatalf("expected zero time on overflow, got %v", res)
	}
}

func TestBusinessDaysDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	fri := time.Date(2024, 3, 8, 15, 30, 0, 0, loc)
	mon := time.Date(2024, 3, 11, 15, 30, 0, 0, loc)
	if got := preferences.NextBusinessDay(choros.US, fri); got != mon {
		t.Fatal(got)
	}
	if got := preferences.BusinessDaysBetween(choros.US, fri, mon.Add(time.Hour*9)); got != 2 {
		t.Fatal(got)
	}
	if got := preferences.BusinessDaysBetween(choros.US, fri, fri.Add(time.Hour)); got != 0 {
		t.Fatal(got)
	}
}

func BenchmarkAddBusinessDaysLarge(b *testing.B) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for b.Loop() {
		preferences.AddBusinessDays(choros.US, start, 100000000)
	}
}

func TestMissingLocalDate(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	for _, hour := range []int{0, 12} {
		thu := time.Date(2011, 12, 29, hour, 0, 0, 0, loc)
		mon := time.Date(2012, 1, 2, hour, 0, 0, 0, loc)
		// With a Friday–Saturday weekend the missing Friday costs no workday.
		if got := preferences.AddBusinessDays(choros.SA, thu, 2); got != mon {
			t.Errorf("Friday weekend: got %v, want %v", got, mon)
		}
		if got := preferences.BusinessDaysBetween(choros.WS, thu, mon); got != 1 {
			t.Errorf("Thursday to Monday counted %d business days, want 1", got)
		}
		if got := preferences.BusinessDaysBetween(choros.WS, mon, thu); got != -1 {
			t.Errorf("Monday to Thursday counted %d business days, want -1", got)
		}
		if got := preferences.BusinessDaysBetween(choros.WS, thu, mon.In(time.UTC)); got != 2 {
			t.Errorf("mixed locations counted %d business days, want 2", got)
		}
		if got := preferences.NextBusinessDay(choros.WS, thu); got != mon {
			t.Error(got)
		}
		if got := preferences.AddBusinessDays(choros.WS, mon, -1); got != thu {
			t.Error(got)
		}
	}
}

func TestBusinessDaysAcrossMissingDate(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []int{1, -1} {
		start := time.Date(2011, 12, 30-step*3, 12, 0, 0, 0, loc)
		want := start
		for n := 1; n <= 12; n++ {
			want = preferences.AddBusinessDays(choros.WS, want, step)
			if got := preferences.AddBusinessDays(choros.WS, start, step*n); got != want {
				t.Errorf("%v %+d: got %v, want %v", start, step*n, got, want)
			}
		}
	}
}
