package finance_test

import (
	"fmt"

	"github.com/cesarsl/choros/finance"
)

func ExampleParseIBAN() {
	iban, err := finance.ParseIBAN("de89-3704 0044 0532 0130 00")
	if err == nil {
		fmt.Printf("country=%s sepa=%v print=%s\n", iban.Country, finance.IsSEPA(iban.Country), iban.Print)
	}
	// Output:
	// country=DE sepa=true print=DE89 3704 0044 0532 0130 00
}

func ExampleValidateVAT() {
	fmt.Println("BR CNPJ:", finance.ValidateVAT("BR", "11.222.333/0001-81"))
	fmt.Println("AU ABN:", finance.ValidateVAT("AU", "51 824 753 556"))
	fmt.Println("BE VAT:", finance.ValidateVAT("BE", "BE 0403.019.261"))
	// Output:
	// BR CNPJ: true
	// AU ABN: true
	// BE VAT: true
}

func ExampleParseBIC() {
	bic, err := finance.ParseBIC("DEUTDEFF500")
	if err == nil {
		fmt.Printf("bank=%s country=%s location=%s branch=%s\n", bic.Bank, bic.Country, bic.Location, bic.Branch)
	}
	// Output:
	// bank=DEUT country=DE location=FF branch=500
}
