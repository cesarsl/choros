package textfold_test

import (
	"testing"

	"github.com/tabularium-orbis/choros/internal/textfold"
)

func TestFold(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"Brazil", "brazil"},
		{"São Paulo", "sao paulo"},
		{"SAO PAULO", "sao paulo"},
		{"Türkiye", "turkiye"},
		{"TÜRKIYE", "turkiye"},
		{"İstanbul", "istanbul"},
		{"Åland Islands", "aland islands"},
		{"Côte d’Ivoire", "cote d'ivoire"},
		{"Việt Nam", "viet nam"},
		{"Brașov", "brasov"},
		{"Łódź", "lodz"},
		{"München", "munchen"},
		{"S\u0061\u0303o Paulo", "sao paulo"}, // NFD combining tilde
		{"مُحَمَّد", "محمد"},                  // Arabic short vowels
		{"टोंगा", "टोंगा"},                    // Hindi vowel signs and anusvara
	}
	for _, tc := range tests {
		if got := textfold.Fold(tc.in); got != tc.want {
			t.Errorf("Fold(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWords(t *testing.T) {
	for in, want := range map[string]string{
		"America/Sao_Paulo": "america sao paulo",
		"Côte d’Ivoire":     "cote d ivoire",
		"टोंगा, टोगो":       "टोंगा टोगो",
		"ประเทศไทย":         "ประเทศไทย",
		" - ":               "",
	} {
		if got := textfold.Words(in); got != want {
			t.Errorf("Words(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestASCIIHelpers(t *testing.T) {
	if !textfold.IsASCIIAlpha("Latn") || !textfold.IsASCIIAlpha("abcXYZ") ||
		textfold.IsASCIIAlpha("") || textfold.IsASCIIAlpha("ab1") || textfold.IsASCIIAlpha("São") {
		t.Fatal("unexpected IsASCIIAlpha result")
	}
	if !textfold.IsASCIIDigit("419") || !textfold.IsASCIIDigit("0") ||
		textfold.IsASCIIDigit("") || textfold.IsASCIIDigit("41a") || textfold.IsASCIIDigit("١٢٣") {
		t.Fatal("unexpected IsASCIIDigit result")
	}
	if textfold.TitleCaseASCII("") != "" || textfold.TitleCaseASCII("lATN") != "Latn" || textfold.TitleCaseASCII("a") != "A" {
		t.Fatal("unexpected TitleCaseASCII result")
	}
}

type testCode string

func TestCode(t *testing.T) {
	tests := []struct{ in, want string }{
		{"br", "BR"},
		{"  de ", "DE"},
		{"ſu", "ſu"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := textfold.Code(testCode(tc.in)); got != testCode(tc.want) {
			t.Errorf("Code(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDigits(t *testing.T) {
	for in, want := range map[string]string{"(11) 9.9999-0000\t": "11999990000", "": "", " - ": ""} {
		if got, ok := textfold.Digits(in); !ok || got != want {
			t.Errorf("Digits(%q) = %q, %v, want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"+55", "12a", "١٢"} {
		if got, ok := textfold.Digits(in); ok || got != "" {
			t.Errorf("Digits(%q) = %q, %v, want a rejection", in, got, ok)
		}
	}
}

func TestLookupAndCodeOr(t *testing.T) {
	known := map[testCode]int{"BR": 1}
	for in, want := range map[testCode]int{"BR": 1, " br": 1, "XX": 0, "": 0} {
		if got, ok := textfold.Lookup(known, in); got != want || ok != (want != 0) {
			t.Errorf("Lookup(%q) = %d, %v, want %d", in, got, ok, want)
		}
	}
	isUpper := func(c testCode) bool { return c == "BR" }
	if got := textfold.CodeOr(testCode("br"), isUpper); got != "BR" {
		t.Errorf("CodeOr(br) = %q, want BR", got)
	}
}
