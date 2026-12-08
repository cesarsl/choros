package choros_test

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/historic"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/names"
	"github.com/cesarsl/choros/subdivision"
	"github.com/cesarsl/choros/timezone"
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
	countries, cc, ok := choros.ByPhoneNumber("+1-809-555-0100")
	if ok {
		fmt.Printf("+%s -> %s\n", cc, countries[0].Alpha2)
	}
	// Output:
	// +1809 -> DO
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
	sp, _ := subdivision.ByCode("BR-SP")
	brl, _ := currency.ByCode("BRL")
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	su, _ := historic.ByCode("SUHH")
	tz, _ := timezone.ByID("America/Sao_Paulo")
	ptName, _ := names.Country("DE", "pt")
	latAmName, _ := names.Country("SA", "es-CO")

	fmt.Printf("sub=%s cur=%s(%s) tag=%s hist=%s tz=%s de_pt=%s sa_esCO=%s\n",
		sp.Name, brl.Code, brl.Symbol, tag, su.Alpha2, tz.ID, ptName, latAmName)
	// Output:
	// sub=São Paulo cur=BRL(R$) tag=pt-Latn-BR hist=SU tz=America/Sao_Paulo de_pt=Alemanha sa_esCO=Arabia Saudita
}
