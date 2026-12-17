package address_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
)

func ExampleByCountry() {
	us, ok := address.ByCountry(choros.US)
	if ok {
		fmt.Printf("postal_type=%s state_type=%s requires_zip=%v\n",
			us.PostalCodeType, us.StateType, address.RequiresField(choros.US, address.FieldPostalCode))
	}
	// Output:
	// postal_type=zip state_type=state requires_zip=true
}

func ExampleFormatAddress() {
	lines := address.FormatAddress(choros.BR, address.Input{
		Name:              "Maria Silva",
		StreetLines:       []string{"Av. Paulista, 1578"},
		DependentLocality: "Bela Vista",
		City:              "São Paulo",
		State:             "SP",
		PostalCode:        "01310-200",
	})
	for _, line := range lines {
		fmt.Println(line)
	}
	// Output:
	// Maria Silva
	// Av. Paulista, 1578
	// Bela Vista
	// SÃO PAULO-SP
	// 01310-200
}
