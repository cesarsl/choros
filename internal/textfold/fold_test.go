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
	}
	for _, tc := range tests {
		if got := textfold.Fold(tc.in); got != tc.want {
			t.Errorf("Fold(%q) = %q, want %q", tc.in, got, tc.want)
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
