package historic_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros/historic"
)

func ExampleByCode() {
	su, ok := historic.ByCode("SUHH")
	if ok {
		fmt.Printf("%s (alpha2=%s, withdrawn=%s, successors=%d)\n", su.Name, su.Alpha2, su.Withdrawn, len(su.Successors))
	}
	// Output:
	// USSR, Union of Soviet Socialist Republics (alpha2=SU, withdrawn=1992-08-30, successors=15)
}
