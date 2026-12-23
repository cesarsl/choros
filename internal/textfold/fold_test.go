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

func TestCodeInAndCodeOr(t *testing.T) {
	known := map[testCode]bool{"BR": true}
	if got := textfold.CodeIn(testCode("BR"), known); got != "BR" {
		t.Errorf("CodeIn(BR) = %q", got)
	}
	if got := textfold.CodeIn(testCode(" br"), known); got != "BR" {
		t.Errorf("CodeIn( br) = %q, want BR", got)
	}
	isUpper := func(c testCode) bool { return c == "BR" }
	if got := textfold.CodeOr(testCode("br"), isUpper); got != "BR" {
		t.Errorf("CodeOr(br) = %q, want BR", got)
	}
}
