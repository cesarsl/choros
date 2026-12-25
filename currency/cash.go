package currency

import "math"

// CashIncrement returns the smallest cash step for code from CLDR, counted in
// the units of Currency.MinorUnits. For example, CHF returns 5 (0.05 francs) and
// SEK returns 100 (1 krona). It returns 1 when CLDR has no coarser cash step and
// false for an unknown code.
//
// CLDR records steps per currency, not per country. It omits some national
// practices, such as rounding euro cash totals to 5 cents in Finland.
func CashIncrement(code Code) (int64, bool) {
	idx, ok := lookupIndex(code)
	if !ok {
		return 0, false
	}
	if step, ok := cashIncrements.Get(allCurrencies[idx].Code); ok {
		return step, true
	}
	return 1, true
}

// RoundCash rounds amountMinor to the nearest multiple of CashIncrement(code),
// with ties away from zero. The result stays in minor units, so it can be passed
// to FormatMinor. It returns 0 and false for an unknown code or when the rounded
// amount does not fit in an int64.
func RoundCash(amountMinor int64, code Code) (int64, bool) {
	step, ok := CashIncrement(code)
	if !ok {
		return 0, false
	}
	rem := amountMinor % step
	rounded := amountMinor - rem
	switch {
	case rem > 0 && rem >= step-rem:
		if rounded > math.MaxInt64-step {
			return 0, false
		}
		rounded += step
	case rem < 0 && -rem >= step+rem:
		if rounded < math.MinInt64+step {
			return 0, false
		}
		rounded -= step
	}
	return rounded, true
}
