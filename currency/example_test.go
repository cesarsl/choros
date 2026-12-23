package currency_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
)

func ExampleByCode() {
	brl, ok := currency.ByCode(currency.BRL)
	if ok {
		fmt.Printf("%s (%s) minor_units=%d numeric=%s\n", brl.Name, brl.Symbol, brl.MinorUnits, brl.Numeric)
	}
	// Output:
	// Brazilian Real (R$) minor_units=2 numeric=986
}

func ExampleByCountry() {
	curs := currency.ByCountry(choros.JP)
	if len(curs) > 0 {
		fmt.Printf("%s minor_units=%d\n", curs[0].Code, curs[0].MinorUnits)
	}
	// Output:
	// JPY minor_units=0
}

func ExampleFormatMinor() {
	br, _ := currency.FormatMinor(123456, currency.BRL, choros.BR)
	us, _ := currency.FormatMinor(123456, currency.USD, choros.US)
	de, _ := currency.FormatMinor(123456, currency.EUR, choros.DE)
	fmt.Printf("%s | %s | %s\n", br, us, de)
	// Output:
	// R$ 1.234,56 | $1,234.56 | 1.234,56 €
}

func ExampleFormatMinorWithSymbol() {
	s, ok := currency.FormatMinorWithSymbol(123456, currency.USD, choros.BR, "US$")
	if ok {
		fmt.Println(s)
	}
	// Output:
	// US$ 1.234,56
}

func ExampleRoundCash() {
	total, ok := currency.RoundCash(1997, currency.CHF)
	if ok {
		s, _ := currency.FormatMinorWithSymbol(total, currency.CHF, choros.CH, "CHF")
		fmt.Println(s)
	}
	// Output:
	// CHF 19.95
}
