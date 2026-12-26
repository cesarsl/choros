package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestKoreaDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "02-16", "02-17", "02-18", "03-01", "03-02", "05-01", "05-05", "05-24", "05-25", "06-03", "06-06", "07-17", "08-15", "08-17", "09-24", "09-25", "09-26", "10-03", "10-05", "10-09", "12-25"},
		2027: {"01-01", "02-06", "02-07", "02-08", "02-09", "03-01", "05-01", "05-03", "05-05", "05-13", "06-06", "07-17", "07-19", "08-15", "08-16", "09-14", "09-15", "09-16", "10-03", "10-04", "10-09", "10-11", "12-25", "12-27"},
		2028: {"01-01", "01-26", "01-27", "01-28", "03-01", "04-12", "05-01", "05-02", "05-05", "06-06", "07-17", "08-15", "10-02", "10-03", "10-04", "10-05", "10-09", "12-25"},
		2029: {"01-01", "02-12", "02-13", "02-14", "03-01", "05-01", "05-05", "05-07", "05-20", "05-21", "06-06", "07-17", "08-15", "09-21", "09-22", "09-23", "09-24", "10-03", "10-09", "12-25"},
		2030: {"01-01", "02-02", "02-03", "02-04", "02-05", "03-01", "05-01", "05-05", "05-06", "05-09", "06-06", "06-12", "07-17", "08-15", "09-11", "09-12", "09-13", "10-03", "10-09", "12-25"},
	}
	if got := holidays.Coverage(choros.KR); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("KR coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.KR, year); !slices.Equal(got, dates) {
			t.Errorf("KR %d dates = %v, want %v", year, got, dates)
		}
		for _, h := range holidays.ByCountry(choros.KR, year) {
			if h.Type != holidays.National || h.Status == "" {
				t.Errorf("KR %s %q type/status = %q/%q", h.Date.Format(time.DateOnly), h.Name, h.Type, h.Status)
			}
		}
	}
}

func TestKoreaSubstitutes(t *testing.T) {
	want := map[int]map[string]string{
		2026: {"03-02": "삼일절", "05-25": "부처님오신날", "08-17": "광복절", "10-05": "개천절"},
		2027: {"02-09": "설날 연휴", "05-03": "노동절", "07-19": "제헌절", "08-16": "광복절", "10-04": "개천절", "10-11": "한글날", "12-27": "기독탄신일"},
		2028: {"10-05": "개천절; 추석 연휴"},
		2029: {"05-07": "어린이날", "05-21": "부처님오신날", "09-24": "추석 연휴"},
		2030: {"02-05": "설날 연휴", "05-06": "어린이날"},
	}
	for year, expected := range want {
		got := map[string]string{}
		for _, h := range holidays.ByCountry(choros.KR, year) {
			if h.Observed {
				got[h.Date.Format("01-02")] = h.Note
				if h.Name != "대체공휴일" {
					t.Errorf("KR %s observed name = %q", h.Date.Format(time.DateOnly), h.Name)
				}
			}
		}
		if len(got) != len(expected) {
			t.Errorf("KR %d substitutes = %v, want %v", year, got, expected)
		}
		for date, name := range expected {
			if got[date] != name {
				t.Errorf("KR %d substitute %s underlying = %q, want %q", year, date, got[date], name)
			}
		}
	}
}

func TestKoreaEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.KR) {
		for _, h := range holidays.ByCountry(choros.KR, year) {
			if en := h.EnglishName(); en == "" || en == h.Name {
				t.Errorf("KR %s %q lacks English translation (got %q)", h.Date.Format(time.DateOnly), h.Name, en)
			}
		}
	}
}
