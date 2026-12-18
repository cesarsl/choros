package search_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/search"
)

func TestCountries(t *testing.T) {
	for q, want := range map[string]choros.Alpha2{
		" brasil ": choros.BR, "Deutschland": choros.DE, "sao tome": choros.ST, "🇯🇵": choros.JP, "+55": choros.BR,
		"Brazli": choros.BR, "Brazl": choros.BR, "Brrazil": choros.BR, "Brazyl": choros.BR,
		"br": choros.BR, "bRa": choros.BR, "076": choros.BR, "Brazilian": choros.BR, "日本": choros.JP,
		"cote d ivoire": choros.CI, "São Tomé": choros.ST, "Tu\u0308rkiye": choros.TR,
	} {
		got := search.Countries(q)
		if len(got) == 0 || got[0].Alpha2 != want {
			t.Errorf("%q: want %s first, got %v", q, want, codes(got))
		}
	}
	for _, q := range []string{"", "  ", "!?", "🇿🇿", "+999", "zzzzzzzzzz"} {
		if got := search.Countries(q); got != nil {
			t.Errorf("%q matched %v", q, codes(got))
		}
	}
}

func codes(list []choros.Country) []choros.Alpha2 {
	var out []choros.Alpha2
	for _, c := range list {
		out = append(out, c.Alpha2)
	}
	return out
}

func TestRanking(t *testing.T) {
	shared := codes(search.Countries("+1"))
	if !slices.Contains(shared, choros.US) || !slices.Contains(shared, choros.CA) || !slices.IsSorted(shared) {
		t.Fatal(shared)
	}
	got := codes(search.Countries("guinea"))
	if len(got) < 3 || got[0] != choros.GN {
		t.Fatal(got)
	}
	if !slices.Equal(got, codes(search.Countries("GUINEA"))) {
		t.Fatal("unstable ordering")
	}
	slices.Sort(got)
	if len(slices.Compact(got)) != len(got) {
		t.Fatal("duplicate match")
	}
	br := search.Countries("brasil")[0]
	br.CallingCodes[0] = "999"
	if search.Countries("brasil")[0].CallingCodes[0] != "55" {
		t.Fatal("mutated result")
	}
}

func ExampleCountries() {
	fmt.Println(search.Countries("Brazli")[0].Alpha2)
	// Output: BR
}

func BenchmarkCountries(b *testing.B) {
	search.Countries("Brasil")
	for b.Loop() {
		search.Countries("Brazli")
	}
}
