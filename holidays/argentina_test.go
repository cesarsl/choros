package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestArgentinaDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "02-16", "02-17", "03-23", "03-24", "04-02", "04-03", "05-01", "05-25", "06-15", "06-20", "07-09", "07-10", "08-17", "10-12", "11-09", "11-23", "12-07", "12-08", "12-25"},
		2027: {"01-01", "02-08", "02-09", "03-24", "03-25", "03-26", "04-02", "05-01", "05-25", "06-20", "06-21", "07-09", "08-16", "10-11", "11-20", "12-08", "12-25"},
		2028: {"01-01", "02-28", "02-29", "03-24", "04-02", "04-13", "04-14", "05-01", "05-25", "06-17", "06-20", "07-09", "08-21", "10-16", "11-20", "12-08", "12-25"},
		2029: {"01-01", "02-12", "02-13", "03-24", "03-29", "03-30", "04-02", "05-01", "05-25", "06-17", "06-20", "07-09", "08-20", "10-15", "11-19", "12-08", "12-25"},
		2030: {"01-01", "03-04", "03-05", "03-24", "04-02", "04-18", "04-19", "05-01", "05-25", "06-17", "06-20", "07-09", "08-17", "10-12", "11-18", "12-08", "12-25"},
	}
	if got := holidays.Coverage(choros.AR); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("AR coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.AR, year); !slices.Equal(got, dates) {
			t.Errorf("AR %d dates = %v, want %v", year, got, dates)
		}
		status := holidays.Calculated
		if year == 2026 {
			status = holidays.Confirmed
		}
		for _, h := range holidays.ByCountry(choros.AR, year) {
			if h.Status != status {
				t.Errorf("AR %s %q status = %q, want %q", h.Date.Format(time.DateOnly), h.Name, h.Status, status)
			}
		}
	}
}

func TestArgentinaOptionalDaysAndTransfers(t *testing.T) {
	check := func(date string, name string) holidays.Holiday {
		t.Helper()
		for _, h := range holidays.ByCountry(choros.AR, 2026) {
			if h.Date.Format(time.DateOnly) == date && h.Name == name {
				return h
			}
		}
		t.Fatalf("AR %s %q missing", date, name)
		return holidays.Holiday{}
	}
	bridge := check("2026-03-23", "Día no laborable con fines turísticos")
	if bridge.Type != holidays.Optional || bridge.Status != holidays.Confirmed || bridge.Note == "" {
		t.Errorf("tourism day = %+v, want confirmed optional with legal note", bridge)
	}
	shifted := check("2026-06-15", "Paso a la Inmortalidad del General Don Martín Miguel de Güemes")
	if shifted.Type != holidays.National || !shifted.Observed {
		t.Errorf("June transfer = %+v, want observed national holiday", shifted)
	}
	thursday := holidays.ByCountry(choros.AR, 2027)
	for _, h := range thursday {
		if h.Name == "Jueves Santo" && (h.Type != holidays.Optional || h.Note == "") {
			t.Errorf("Jueves Santo = %+v, want optional with legal note", h)
		}
	}
}

func TestArgentinaEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.AR) {
		for _, h := range holidays.ByCountry(choros.AR, year) {
			en := h.EnglishName()
			if en == "" || en == h.Name {
				t.Errorf("AR %s %q lacks English translation (got %q)", h.Date.Format(time.DateOnly), h.Name, en)
			}
		}
	}
}
