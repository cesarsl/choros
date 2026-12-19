package phone_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/phone"
)

func ExampleParseE164() {
	num, err := phone.ParseE164("+1 (809) 234-5678")
	if err == nil {
		fmt.Printf("country=%s cc=+%s e164=%s\n", num.Country, num.CallingCode, num.E164)
	}
	// Output:
	// country=DO cc=+1 e164=+18092345678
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
