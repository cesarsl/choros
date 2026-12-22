package travel_test

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/travel"
)

func TestElectricalStandards(t *testing.T) {
	for _, info := range travel.All() {
		got := travel.ElectricalStandards(info.Country)
		if len(got) == 0 || got[0].Voltage != info.Voltage || got[0].Frequency != info.Frequency {
			t.Errorf("%s lost primary supply: %v", info.Country, got)
		}
	}
	for c, want := range map[choros.Alpha2][]travel.ElectricalStandard{
		" br ": {{Voltage: 127, Frequency: 60}, {Voltage: 220, Frequency: 60}},
		"CU":   {{Voltage: 110, Frequency: 60}, {Voltage: 220, Frequency: 60}},
		"JP":   {{Voltage: 100, Frequency: 50}, {Voltage: 100, Frequency: 60}},
		"ZZ":   nil,
	} {
		got := travel.ElectricalStandards(c)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", c, got, want)
		}
		clear(got)
		if !slices.Equal(travel.ElectricalStandards(c), want) {
			t.Errorf("changed catalog for %s", c)
		}
	}
}

func TestSocketDetails(t *testing.T) {
	for letter := 'A'; letter <= 'O'; letter++ {
		plug := travel.PlugType(string(letter))
		info, ok := travel.SocketDetails(plug)
		if !ok || info.Type != plug || (!slices.Contains(info.Accepts, plug) && !slices.Contains(info.VariantDependent, plug)) {
			t.Errorf("missing own plug for %s", plug)
		}
		seen := map[travel.PlugType]bool{}
		for _, p := range slices.Concat(info.Accepts, info.VariantDependent) {
			if _, found := travel.PlugDetails(p); !found || seen[p] {
				t.Errorf("invalid or duplicate %s in %s", p, plug)
			}
			seen[p] = true
		}
	}
	for _, bad := range []travel.PlugType{"", "Z", "ı", "AA"} {
		if _, ok := travel.SocketDetails(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	j, _ := travel.SocketDetails(" j ")
	c, _ := travel.SocketDetails("C")
	l, _ := travel.SocketDetails("L")
	if !slices.Equal(j.Accepts, []travel.PlugType{"C", "J"}) || slices.Contains(c.Accepts, "J") || !slices.Contains(l.VariantDependent, "C") {
		t.Fatalf("unexpected fit: %+v %+v %+v", j, c, l)
	}
	clear(j.Accepts)
	clear(l.VariantDependent)
	j, _ = travel.SocketDetails("J")
	l, _ = travel.SocketDetails("L")
	if !slices.Contains(j.Accepts, "C") || !slices.Contains(l.VariantDependent, "C") {
		t.Error("mutated socket catalog")
	}
}

func TestPlugDescription(t *testing.T) {
	for letter := 'A'; letter <= 'O'; letter++ {
		p := travel.PlugType(string(letter))
		info, _ := travel.PlugDetails(p)
		en, ok := travel.PlugDescription(p, "en-GB")
		if !ok || en != info.Description {
			t.Errorf("English mismatch for %s", p)
		}
		for loc, tag := range map[string]string{"pt": " PT_br ", "es": "es-MX"} {
			desc, ok := travel.PlugDescription(p, tag)
			base, _ := travel.PlugDescription(p, loc)
			if !ok || desc == "" || desc == en || desc != base {
				t.Errorf("missing translation for %s in %s", p, tag)
			}
		}
	}
	for _, args := range [][2]string{{"J", "fr"}, {"Z", "pt"}, {"A", ""}} {
		if _, ok := travel.PlugDescription(travel.PlugType(args[0]), args[1]); ok {
			t.Errorf("accepted %v", args)
		}
	}
}
