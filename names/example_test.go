package names_test

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
)

func ExampleCountry() {
	de, _ := names.Country("DE", "pt")
	sa, _ := names.Country("SA", "es-CO")
	fmt.Printf("DE(pt)=%s SA(es-CO)=%s\n", de, sa)
	// Output:
	// DE(pt)=Alemanha SA(es-CO)=Arabia Saudita
}

func ExampleCountryByAnyName() {
	c, ok := names.CountryByAnyName("Deutschland")
	if ok {
		fmt.Println(c.Alpha2)
	}
	// Output:
	// DE
}

func ExampleCurrency() {
	brl, _ := names.Currency("BRL", "pt")
	jpy, _ := names.Currency("JPY", "ja")
	fmt.Printf("BRL(pt)=%s JPY(ja)=%s\n", brl, jpy)
	// Output:
	// BRL(pt)=Real brasileiro JPY(ja)=日本円
}

func ExampleLanguage() {
	de, _ := names.Language("de", "pt")
	pt, _ := names.Language("por", "en")
	fmt.Printf("de(pt)=%s por(en)=%s\n", de, pt)
	// Output:
	// de(pt)=alemão por(en)=Portuguese
}

func ExampleNativeCountry() {
	gr, _ := names.NativeCountry(choros.GR)
	jp, _ := names.NativeCountry(choros.JP)
	fmt.Printf("GR=%s JP=%s\n", gr, jp)
	// Output:
	// GR=Ελλάδα JP=日本
}

func ExampleTag() {
	tag, _ := locale.ParseBCP47("zh-Hant-TW")
	label, _ := names.Tag(tag, "en")
	fmt.Println(label)
	// Output:
	// Chinese (Traditional, Taiwan)
}

func ExampleRegionByName() {
	reg, ok := names.RegionByName("América do Sul", "pt")
	if ok {
		fmt.Printf("%s %s\n", reg.Code, reg.Name)
	}
	// Output:
	// 005 South America
}

func ExampleTimezoneCityByName() {
	tz, ok := names.TimezoneCityByName("Nova York", "pt")
	if ok {
		fmt.Println(tz.ID)
	}
	// Output:
	// America/New_York
}

func ExampleFormatMinor() {
	usd, _ := names.FormatMinor(123456, "USD", choros.BR, "pt")
	jpy, _ := names.FormatMinor(123456, "JPY", choros.BR, "pt")
	fmt.Printf("%s | %s\n", usd, jpy)
	// Output:
	// US$ 1.234,56 | JP¥ 123.456
}
