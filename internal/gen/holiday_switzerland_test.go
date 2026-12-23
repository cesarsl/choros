package main

import (
	"strings"
	"testing"
)

func TestSwissMovableDays(t *testing.T) {
	for _, tt := range []struct {
		day  string
		year int
		want string
	}{
		// Dates published by the cantons of Glarus, Geneva and Vaud.
		{"fahrt", 2026, "2026-04-09"}, {"fahrt", 2027, "2027-04-01"}, {"fahrt", 2028, "2028-04-06"}, {"fahrt", 2029, "2029-04-05"},
		{"geneva-fast", 2026, "2026-09-10"}, {"geneva-fast", 2027, "2027-09-09"}, {"geneva-fast", 2028, "2028-09-07"}, {"geneva-fast", 2029, "2029-09-06"},
		{"fast-monday", 2026, "2026-09-21"}, {"fast-monday", 2027, "2027-09-20"},
	} {
		if got := swissDate(tt.day, tt.year); got != tt.want {
			t.Errorf("%s %d = %s, want %s", tt.day, tt.year, got, tt.want)
		}
	}
}

func TestSwissExceptions(t *testing.T) {
	has := func(canton, date string, year int) bool {
		for _, e := range swissCanton(canton, year) {
			if strings.HasSuffix(e.date, date) {
				return true
			}
		}
		return false
	}
	for _, tt := range []struct {
		canton, date string
		year         int
		want         bool
	}{
		// December 25 is a Friday in 2026, a Saturday in 2027, a Monday in 2028 and a Sunday in 2033.
		{"CH-AR", "12-26", 2026, false}, {"CH-AR", "12-26", 2027, true}, {"CH-AR", "12-26", 2028, false},
		{"CH-AI", "12-26", 2026, false}, {"CH-AI", "12-26", 2029, true},
		{"CH-ZH", "12-26", 2026, true},
		{"CH-NE", "12-26", 2026, false}, {"CH-NE", "12-26", 2033, true},
		// January 2 is a Saturday in 2027 and a Monday in 2034.
		{"CH-NE", "01-02", 2027, false}, {"CH-NE", "01-02", 2034, true}, {"CH-BE", "01-02", 2027, true},
	} {
		if got := has(tt.canton, tt.date, tt.year); got != tt.want {
			t.Errorf("%s %d-%s = %v, want %v", tt.canton, tt.year, tt.date, got, tt.want)
		}
	}
	if len(swissCantons) != 26 {
		t.Errorf("%d cantons", len(swissCantons))
	}
}
