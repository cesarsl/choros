package phone_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/phone"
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

func ExampleParse() {
	local, err := phone.Parse("020 7946 0958", choros.GB)
	if err == nil {
		fmt.Printf("local: %s (%s)\n", local.E164, local.Type)
	}
	idd, err := phone.Parse("011 55 11 96123-4567", choros.US)
	if err == nil {
		fmt.Printf("idd: %s (%s)\n", idd.E164, idd.Country)
	}
	// Output:
	// local: +442079460958 (fixed_line)
	// idd: +5511961234567 (BR)
}

func ExampleFormatE164() {
	e164, ok := phone.FormatE164(choros.BR, "(11) 96123-4567")
	if ok {
		fmt.Println(e164)
	}
	// Output:
	// +5511961234567
}

func ExampleParseWithExtension() {
	n, ext, err := phone.ParseWithExtension("(650) 253-0000 ext. 123", choros.US)
	if err == nil {
		uri, _ := n.RFC3966(ext)
		fmt.Println(n.E164, ext, uri)
	}
	// Output:
	// +16502530000 123 tel:+16502530000;ext=123
}

func ExampleFormatDialing_sharedCode() {
	dial, ok := phone.FormatDialing(choros.AI, choros.AG, "2684641234")
	num, err := phone.Parse(dial, choros.AI)
	if ok && err == nil {
		fmt.Printf("dial=%s e164=%s country=%s\n", dial, num.E164, num.Country)
	}
	// Output:
	// dial=12684641234 e164=+12684641234 country=AG
}
