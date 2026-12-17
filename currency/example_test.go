package currency_test

import (
	"fmt"

	"github.com/cesarsl/choros/currency"
)

func ExampleByCode() {
	brl, ok := currency.ByCode("BRL")
	if ok {
		fmt.Printf("%s (%s) minor_units=%d numeric=%s\n", brl.Name, brl.Symbol, brl.MinorUnits, brl.Numeric)
	}
	// Output:
	// Brazilian Real (R$) minor_units=2 numeric=986
}

func ExampleByCountry() {
	curs := currency.ByCountry("JP")
	if len(curs) > 0 {
		fmt.Printf("%s minor_units=%d\n", curs[0].Code, curs[0].MinorUnits)
	}
	// Output:
	// JPY minor_units=0
}
