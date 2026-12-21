package choros_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
)

func ExampleByAlpha2() {
	br, ok := choros.ByAlpha2("BR")
	if ok {
		fmt.Printf("%s %s (%s, numeric=%s, calling=+%s)\n", br.Alpha2.Flag(), br.Name, br.Alpha3, br.Numeric, br.CallingCodes[0])
	}
	// Output:
	// 🇧🇷 Brazil (BRA, numeric=076, calling=+55)
}

func ExampleByPhoneNumber() {
	countries, cc, ok := choros.ByPhoneNumber("+55 11 99999-9999")
	if ok {
		fmt.Printf("+%s -> %s\n", cc, countries[0].Alpha2)
	}
	// Output:
	// +55 -> BR
}

func ExampleByNumeric() {
	af, ok := choros.ByNumeric("004")
	if ok {
		fmt.Printf("%s -> %s\n", af.Numeric, af.Name)
	}
	// Output:
	// 004 -> Afghanistan
}

func Example_subpackages() {
	sp, _ := subdivision.ByName("BR", "Sao Paulo")
	brl, _ := currency.ByCode("BRL")
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	su, _ := historic.ByCode("SUHH")
	tz, _ := timezone.Resolve("Brazil/East")
	ptName, _ := names.Country("DE", "pt")
	inEU := group.IsMember("DE", "EU")
	brBordersAR := geo.SharesBorder("BR", "AR")

	fmt.Printf("sub=%s cur=%s(%s) tag=%s hist=%s tz=%s de_pt=%s eu=%v border=%v\n",
		sp.Name, brl.Code, brl.Symbol, tag, su.Alpha2, tz.ID, ptName, inEU, brBordersAR)
	// Output:
	// sub=São Paulo cur=BRL(R$) tag=pt-Latn-BR hist=SU tz=America/Sao_Paulo de_pt=Alemanha eu=true border=true
}
