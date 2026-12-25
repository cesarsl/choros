package locale_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros/locale"
)

func ExampleParseBCP47() {
	tag, _ := locale.ParseBCP47("pt_latn_br")
	fmt.Printf("canonical=%s minimized=%s\n", tag, tag.Minimize())
	// Output:
	// canonical=pt-Latn-BR minimized=pt
}

func ExampleMatchAcceptLanguage() {
	en, _ := locale.ParseBCP47("en-US")
	zhHans, _ := locale.ParseBCP47("zh-Hans-CN")
	zhHant, _ := locale.ParseBCP47("zh-Hant-TW")
	matched, ok := locale.MatchAcceptLanguage("zh-TW, en;q=0.8", []locale.Tag{en, zhHans, zhHant})
	if ok {
		fmt.Println(matched)
	}
	// Output:
	// zh-Hant-TW
}

func ExampleByScript() {
	arab, _ := locale.ByScript("Arab")
	fmt.Printf("%s direction=%s rtl=%v\n", arab.Name, arab.Direction, arab.IsRTL())
	// Output:
	// Arabic direction=RTL rtl=true
}

func ExampleTag_IsRTL() {
	ar, _ := locale.ParseBCP47("ar-EG")
	pt, _ := locale.ParseBCP47("pt-BR")
	fmt.Printf("ar-EG=%v pt-BR=%v\n", ar.IsRTL(), pt.IsRTL())
	// Output:
	// ar-EG=true pt-BR=false
}

func ExampleMatchAcceptLanguage_aliases() {
	ptBR, _ := locale.ParseBCP47("pt-BR")
	matched, ok := locale.MatchAcceptLanguage("por", []locale.Tag{ptBR})
	_, excluded := locale.MatchAcceptLanguage("por;q=0, *", []locale.Tag{ptBR})
	fmt.Printf("alias=%s/%v excluded=%v\n", matched, ok, excluded)
	// Output:
	// alias=pt-BR/true excluded=false
}
