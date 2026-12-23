package currency_test

import (
	"math"
	"testing"

	"github.com/tabularium-orbis/choros/currency"
)

func TestCashIncrement(t *testing.T) {
	for code, want := range map[currency.Code]int64{
		"CHF": 5, "CAD": 5, "DKK": 50, "MRU": 20, "HUF": 5, "SEK": 100, "USD": 1, "JPY": 1, "BHD": 1, " chf ": 5,
	} {
		if got, ok := currency.CashIncrement(code); !ok || got != want {
			t.Errorf("CashIncrement(%q) = %d, %v, want %d", code, got, ok, want)
		}
	}
	for _, code := range []currency.Code{"", "ZZZ"} {
		if got, ok := currency.CashIncrement(code); ok || got != 0 {
			t.Errorf("CashIncrement(%q) = %d, %v", code, got, ok)
		}
	}
}

func TestRoundCash(t *testing.T) {
	const lo, hi = math.MinInt64, math.MaxInt64
	tests := []struct {
		code     currency.Code
		in, want int64
		ok       bool
	}{
		{"CHF", 0, 0, true}, {"CHF", 2, 0, true}, {"CHF", 3, 5, true}, {"CHF", 7, 5, true}, {"CHF", 8, 10, true},
		{"CHF", -2, 0, true}, {"CHF", -3, -5, true},
		{"SEK", 49, 0, true}, {"SEK", 50, 100, true}, {"SEK", 150, 200, true}, {"SEK", -49, 0, true}, {"SEK", -50, -100, true},
		{"DKK", 25, 50, true}, {"DKK", 74, 50, true}, {"DKK", -75, -100, true}, {"MRU", 10, 20, true},
		{"USD", 123, 123, true}, {"USD", lo, lo, true}, {"USD", hi, hi, true},
		// MaxInt64 ends in ...807 and MinInt64 in ...808.
		{"CHF", hi, hi - 2, true}, {"CHF", lo, 0, false}, {"SEK", hi, hi - 7, true}, {"SEK", lo, lo + 8, true},
		{"MRU", hi, hi - 7, true}, {"DKK", lo, lo + 8, true},
		{"ZZZ", 100, 0, false}, {"", 100, 0, false},
	}
	for _, tt := range tests {
		if got, ok := currency.RoundCash(tt.in, tt.code); got != tt.want || ok != tt.ok {
			t.Errorf("RoundCash(%d, %q) = %d, %v, want %d, %v", tt.in, tt.code, got, ok, tt.want, tt.ok)
		}
	}
}

func FuzzRoundCash(f *testing.F) {
	f.Add(int64(math.MaxInt64), uint8(0))
	f.Add(int64(math.MinInt64), uint8(1))
	codes := []currency.Code{"CHF", "HUF", "DKK", "MRU", "SEK", "USD"}
	f.Fuzz(func(t *testing.T, amount int64, i uint8) {
		code := codes[int(i)%len(codes)]
		step, _ := currency.CashIncrement(code)
		got, ok := currency.RoundCash(amount, code)
		if !ok {
			if amount < math.MaxInt64-step && amount > math.MinInt64+step {
				t.Fatalf("RoundCash(%d, %s) failed away from the limits", amount, code)
			}
			return
		}
		diff := max(got, amount) - min(got, amount)
		if got%step != 0 || diff > step/2 {
			t.Fatalf("RoundCash(%d, %s) = %d", amount, code, got)
		}
		if again, ok := currency.RoundCash(got, code); !ok || again != got {
			t.Fatalf("not idempotent: %d then %d", got, again)
		}
	})
}
