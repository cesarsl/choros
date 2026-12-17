package textfold_test

import (
	"testing"

	"github.com/cesarsl/choros/internal/textfold"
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
