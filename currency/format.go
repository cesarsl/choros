package currency

import (
	"strconv"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/preferences"
)

// FormatMinor formats an integer amount in the currency's minor units (e.g. cents for USD/BRL,
// yen for JPY, fils for BHD) using the currency's ISO 4217 MinorUnits & Symbol and the
// country's CLDR decimal and group separators from choros/preferences.
//
// Examples:
//   - FormatMinor(123456, currency.USD, choros.US) -> "$1,234.56", true
//   - FormatMinor(123456, currency.BRL, choros.BR) -> "R$ 1.234,56", true
//   - FormatMinor(123456, currency.JPY, choros.JP) -> "¥123,456", true
//   - FormatMinor(123456, currency.EUR, choros.DE) -> "1.234,56 €", true
func FormatMinor(amountMinor int64, code Code, country choros.Alpha2) (string, bool) {
	idx, ok := byCode[code]
	if !ok {
		return "", false
	}
	cur := allCurrencies[idx]

	decSep, grpSep := ".", ","
	if p, ok := preferences.ByCountry(country); ok {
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

	wholeStr := insertGroupSep(strconv.FormatUint(whole, 10), grpSep)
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

	sym := cur.Symbol
	if sym == "" {
		sym = string(cur.Code)
	}

	var out strings.Builder
	if neg {
		out.WriteByte('-')
	}
	if useSuffixSymbol(cur.Code, country) {
		out.WriteString(num)
		out.WriteByte(' ')
		out.WriteString(sym)
	} else {
		out.WriteString(sym)
		if needsPrefixSpace(sym) {
			out.WriteByte(' ')
		}
		out.WriteString(num)
	}
	return out.String(), true
}

func insertGroupSep(digits, sep string) string {
	n := len(digits)
	if n <= 3 || sep == "" {
		return digits
	}
	var b strings.Builder
	b.Grow(n + (n-1)/3*len(sep))
	rem := n % 3
	if rem > 0 {
		b.WriteString(digits[:rem])
	}
	for i := rem; i < n; i += 3 {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

func useSuffixSymbol(code Code, country choros.Alpha2) bool {
	if code == EUR {
		// Ireland, Malta, Netherlands, and English-speaking regions commonly prefix €;
		// most continental Eurozone locales suffix €.
		switch country {
		case choros.IE, choros.MT, choros.NL, choros.GB, choros.US:
			return false
		default:
			return true
		}
	}
	switch code {
	case CZK, DKK, HUF, ISK, NOK, PLN, RON, RSD, RUB, SEK, UAH:
		return true
	default:
		return false
	}
}

func needsPrefixSpace(sym string) bool {
	// Single-glyph currency signs attach directly ("$100", "£100", "¥100", "€100", "₹100");
	// multi-character symbols like "R$", "US$", "CHF", "kr" separate with a space.
	return len([]rune(sym)) > 1
}
