package phone_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/phone"
)

func ExampleParseE164() {
	num, err := phone.ParseE164("+55 11 96123-4567")
	if err == nil {
		fmt.Printf("country=%s type=%s national=%s intl=%s\n",
			num.Country, num.Type, num.FormatNational(), num.FormatInternational())
	}
	// Output:
	// country=BR type=mobile national=(11) 96123-4567 intl=+55 11 96123-4567
}

func ExampleFormatDialing() {
	dial, ok := phone.FormatDialing(choros.US, choros.BR, "11 96123-4567")
	if ok {
		fmt.Println(dial)
	}
	// Output:
	// 0115511961234567
}

func ExampleParseE164Candidates() {
	candidates, err := phone.ParseE164Candidates("+61 412 345 678")
	if err == nil {
		for _, c := range candidates {
			fmt.Println(c.Country)
		}
	}
	// Output:
	// AU
	// CC
	// CX
}
