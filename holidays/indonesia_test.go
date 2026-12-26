package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestIndonesiaDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "01-16", "02-16", "02-17", "03-18", "03-19", "03-20", "03-21", "03-22", "03-23", "03-24", "04-03", "04-05", "05-01", "05-14", "05-15", "05-27", "05-28", "05-31", "06-01", "06-16", "08-17", "08-25", "12-24", "12-25"},
		2027: {"01-01", "01-05", "02-05", "02-06", "03-08", "03-09", "03-10", "03-11", "03-12", "03-15", "03-25", "03-26", "03-28", "05-01", "05-06", "05-17", "05-18", "05-19", "05-20", "06-01", "06-06", "08-15", "08-17", "12-24", "12-25", "12-26"},
	}
	if got := holidays.Coverage(choros.ID); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("ID coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.ID, year); !slices.Equal(got, dates) {
			t.Errorf("ID %d dates = %v, want %v", year, got, dates)
		}
		for _, h := range holidays.ByCountry(choros.ID, year) {
			if h.Status != holidays.Confirmed {
				t.Errorf("ID %s %q status = %q, want confirmed", h.Date.Format(time.DateOnly), h.Name, h.Status)
			}
			if h.Type != holidays.National && h.Type != holidays.Optional {
				t.Errorf("ID %s %q type = %q", h.Date.Format(time.DateOnly), h.Name, h.Type)
			}
		}
	}
	for _, year := range []int{2028, 2029, 2030} {
		if got := holidays.ByCountry(choros.ID, year); got != nil {
			t.Errorf("ID %d = %v, want nil", year, got)
		}
	}
}

func TestIndonesiaCollectiveLeave(t *testing.T) {
	for _, year := range []int{2026, 2027} {
		var national, optional int
		for _, h := range holidays.ByCountry(choros.ID, year) {
			if h.Type == holidays.National {
				national++
			} else if h.Type == holidays.Optional {
				optional++
				if h.Note == "" || h.Status != holidays.Confirmed {
					t.Errorf("ID %d optional %q has missing note or status", year, h.Name)
				}
			}
		}
		wantNational, wantOptional := 17, 8
		if year == 2027 {
			wantNational = 18
		}
		if national != wantNational || optional != wantOptional {
			t.Errorf("ID %d National/Optional = %d/%d, want %d/%d", year, national, optional, wantNational, wantOptional)
		}
	}
}

func TestIndonesiaEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.ID) {
		for _, h := range holidays.ByCountry(choros.ID, year) {
			en := h.EnglishName()
			if en == "" || en == h.Name {
				t.Errorf("ID %s %q lacks English translation (got %q)", h.Date.Format(time.DateOnly), h.Name, en)
			}
		}
	}
}
