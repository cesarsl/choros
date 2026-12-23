package main

import "testing"

func TestCashIncrement(t *testing.T) {
	tests := []struct {
		digits, rounding, cashDigits, cashRounding string
		want                                       int64
		fails                                      bool
	}{
		{"2", "0", "", "", 1, false},
		{"2", "0", "", "5", 5, false},
		{"2", "0", "0", "0", 100, false},
		{"2", "0", "1", "5", 50, false},
		{"2", "5", "", "", 5, false},
		{"0", "0", "", "5", 5, false},
		{"0", "0", "2", "0", 0, true},
		{"", "0", "", "", 0, true},
		{"2", "0", "x", "", 0, true},
		{"2", "0", "", "-5", 0, true},
	}
	for _, tt := range tests {
		got, err := cashIncrement(tt.digits, tt.rounding, tt.cashDigits, tt.cashRounding)
		if got != tt.want || (err != nil) != tt.fails {
			t.Errorf("%+v: got %d, %v", tt, got, err)
		}
	}
}
