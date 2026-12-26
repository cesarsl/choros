package holidays_test

import (
	"slices"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestTaiwanDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "02-15", "02-16", "02-17", "02-18", "02-19", "02-20", "02-27", "02-28", "04-03", "04-04", "04-05", "04-06", "05-01", "06-19", "09-25", "09-28", "10-09", "10-10", "10-25", "10-26", "12-25"},
		2027: {"01-01", "02-04", "02-05", "02-06", "02-07", "02-08", "02-09", "02-10", "02-28", "03-01", "04-04", "04-05", "04-06", "04-30", "05-01", "06-09", "09-15", "09-28", "10-10", "10-11", "10-25", "12-24", "12-25", "12-31"},
	}
	if got := holidays.Coverage(choros.TW); !slices.Equal(got, []int{2026, 2027}) {
		t.Fatalf("TW coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.TW, year); !slices.Equal(got, dates) {
			t.Errorf("TW %d dates = %v, want %v", year, got, dates)
		}
		for _, h := range holidays.ByCountry(choros.TW, year) {
			if h.Type != holidays.National || h.Status != holidays.Confirmed {
				t.Errorf("TW %s %q type/status = %q/%q", h.Date.Format(time.DateOnly), h.Name, h.Type, h.Status)
			}
		}
	}
}

func TestTaiwanObservedDays(t *testing.T) {
	want := map[int]map[string]string{
		2026: {"02-20": "小年夜", "02-27": "和平紀念日", "04-03": "兒童節", "04-06": "清明節", "10-09": "國慶日", "10-26": "臺灣光復暨金門古寧頭大捷紀念日"},
		2027: {"02-09": "除夕及春節", "02-10": "除夕及春節", "03-01": "和平紀念日", "04-06": "兒童節", "04-30": "勞動節", "10-11": "國慶日", "12-24": "行憲紀念日", "12-31": "中華民國開國紀念日"},
	}
	for year, expected := range want {
		got := map[string]string{}
		for _, h := range holidays.ByCountry(choros.TW, year) {
			if h.Observed {
				got[h.Date.Format("01-02")] = h.Note
			}
		}
		if len(got) != len(expected) {
			t.Errorf("TW %d compensatory days = %v, want %v", year, got, expected)
		}
		for date, name := range expected {
			if got[date] != "Compensatory day for "+name+"." {
				t.Errorf("TW %d observed %s note = %q, want underlying %q", year, date, got[date], name)
			}
		}
	}
}

func TestTaiwanEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.TW) {
		for _, h := range holidays.ByCountry(choros.TW, year) {
			if en := h.EnglishName(); en == "" || en == h.Name {
				t.Errorf("TW %s %q lacks English translation (got %q)", h.Date.Format(time.DateOnly), h.Name, en)
			}
		}
	}
}
