package currency

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
)

// FormatMinor formats an integer amount in the currency's minor units (e.g. cents for USD/BRL,
// yen for JPY, fils for BHD) using the currency's ISO 4217 MinorUnits & Symbol and the
// country's CLDR standard currency pattern and separators for Latin digits.
// Pattern spacing uses ordinary spaces. Unknown countries use English defaults.
//
// Examples:
//   - FormatMinor(123456, currency.USD, choros.US) -> "$1,234.56", true
//   - FormatMinor(123456, currency.BRL, choros.BR) -> "R$ 1.234,56", true
//   - FormatMinor(123456, currency.JPY, choros.JP) -> "¥123,456", true
//   - FormatMinor(123456, currency.EUR, choros.DE) -> "1.234,56 €", true
func FormatMinor(amountMinor int64, code Code, country choros.Alpha2) (string, bool) {
	return FormatMinorWithSymbol(amountMinor, code, country, "")
}

// FormatMinorWithSymbol formats an integer amount in the currency's minor units
// like FormatMinor, overriding the catalog symbol when symbol is non-empty.
// Callers can pass a locale-specific symbol from names.CurrencySymbol.
func FormatMinorWithSymbol(amountMinor int64, code Code, country choros.Alpha2, symbol string) (string, bool) {
	idx, ok := lookupIndex(code)
	if !ok {
		return "", false
	}
	cur := allCurrencies[idx]

	decSep, grpSep, pattern := ".", ",", "¤#,##0.00"
	if p, ok := preferences.ByCountry(country); ok {
		if p.CurrencyPattern != "" {
			pattern = p.CurrencyPattern
		}
		if p.DecimalSeparator != "" {
			decSep = p.DecimalSeparator
		}
		if p.GroupSeparator != "" {
			grpSep = p.GroupSeparator
		}
	}

	neg := amountMinor < 0
	var mag uint64
	if neg {
		mag = uint64(-(amountMinor + 1)) + 1
	} else {
		mag = uint64(amountMinor)
	}

	minorUnits := max(cur.MinorUnits, 0)
	scale := uint64(1)
	for range minorUnits {
		scale *= 10
	}
	whole := mag / scale
	frac := mag % scale

	positive, negative, explicit := strings.Cut(pattern, ";")
	pattern = positive
	if neg {
		if explicit {
			pattern = negative
		} else {
			pattern = "-" + positive
		}
	}
	// CLDR uses the final group width for the least significant digits,
	// and repeats the preceding width for the rest (e.g. #,##,##0).
	prefix, suffix, found := strings.Cut(pattern, "#,##,##0.00")
	secondary := 2
	if !found {
		prefix, suffix, found = strings.Cut(pattern, "#,##0.00")
		if !found {
			return "", false
		}
		secondary = 3
	}
	wholeStr := insertGroupSep(strconv.FormatUint(whole, 10), grpSep, secondary)
	var numBuf strings.Builder
	numBuf.WriteString(wholeStr)
	if minorUnits > 0 {
		numBuf.WriteString(decSep)
		fracStr := strconv.FormatUint(frac, 10)
		for range minorUnits - len(fracStr) {
			numBuf.WriteByte('0')
		}
		numBuf.WriteString(fracStr)
	}
	num := numBuf.String()

	sym := symbol
	if sym == "" {
		sym = cur.Symbol
	}
	if sym == "" {
		sym = string(cur.Code)
	}

	affix := func(s string) string {
		s = strings.ReplaceAll(s, "\u00a0", " ")
		return strings.ReplaceAll(s, "¤", sym)
	}
	// Separate alphabetic currency codes from adjacent digits.
	first, _ := utf8.DecodeRuneInString(sym)
	last, _ := utf8.DecodeLastRuneInString(sym)
	if strings.HasSuffix(prefix, "¤") && unicode.IsLetter(last) {
		prefix += " "
	}
	if strings.HasPrefix(suffix, "¤") && unicode.IsLetter(first) {
		suffix = " " + suffix
	}
	return affix(prefix) + num + affix(suffix), true
}

func insertGroupSep(digits, sep string, secondary int) string {
	n := len(digits)
	if n <= 3 || sep == "" {
		return digits
	}
	var b strings.Builder
	b.Grow(n + (1+(n-4)/secondary)*len(sep))
	first := (n-4)%secondary + 1
	b.WriteString(digits[:first])
	for i := first; i < n-3; i += secondary {
		b.WriteString(sep)
		b.WriteString(digits[i : i+secondary])
	}
	b.WriteString(sep)
	b.WriteString(digits[n-3:])
	return b.String()
}
