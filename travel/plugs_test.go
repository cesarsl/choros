package travel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros/travel"
)

func TestPlugDetails(t *testing.T) {
	for letter := 'A'; letter <= 'O'; letter++ {
		plug := travel.PlugType(string(letter))
		info, ok := travel.PlugDetails(plug)
		if !ok || info.Type != plug || info.Description == "" || len(info.Variants) == 0 {
			t.Fatalf("missing details for %s: %+v", plug, info)
		}
		for _, v := range info.Variants {
			if v.Pins < 2 || v.Pins > 3 || v.RatedAmps <= 0 {
				t.Errorf("invalid %s variant: %+v", plug, v)
			}
		}
		info.Variants[0].Pins = 0
		again, ok := travel.PlugDetails(travel.PlugType(" " + strings.ToLower(string(plug)) + " "))
		if !ok || again.Type != plug || len(again.Variants) == 0 || again.Variants[0].Pins == 0 {
			t.Errorf("normalized lookup or defensive copy failed for %s", plug)
		}
	}
	for _, bad := range []travel.PlugType{"", " ", "P", "AA", "ı", "K"} {
		if _, ok := travel.PlugDetails(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestPlugVariants(t *testing.T) {
	for plug, want := range map[travel.PlugType][]travel.PlugVariant{
		travel.PlugC: {{Pins: 2, RatedAmps: 2.5}},
		travel.PlugF: {{Pins: 2, Grounded: true, RatedAmps: 16}},
		travel.PlugI: {{Pins: 2, RatedAmps: 10}, {Pins: 3, Grounded: true, RatedAmps: 10}, {Pins: 3, Grounded: true, RatedAmps: 15}},
		travel.PlugJ: {{Pins: 3, Grounded: true, RatedAmps: 10}},
	} {
		info, _ := travel.PlugDetails(plug)
		if !slices.Equal(info.Variants, want) {
			t.Errorf("%s variants = %v, want %v", plug, info.Variants, want)
		}
	}
}
