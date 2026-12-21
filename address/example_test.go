package address_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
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

func ExampleRender() {
	lines := address.Render(choros.BR, address.Input{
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

func ExampleValidate() {
	issues := address.Validate(choros.US, address.Input{
		StreetLines: []string{"1600 Amphitheatre Pkwy"},
		City:        "Mountain View",
		PostalCode:  "ABCDE",
	})
	for _, issue := range issues {
		fmt.Printf("%s: %s\n", issue.Field, issue.Code)
	}
	// Output:
	// S: missing_required
	// Z: invalid_postal_code
}
