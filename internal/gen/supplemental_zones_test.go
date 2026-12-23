package main

import (
	"slices"
	"testing"
)

func TestApplyZoneCountrySupplementsAddsKosovo(t *testing.T) {
	zones, coords, err := parseZone1970("data")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := coords["XK"]; ok {
		t.Fatal("zone1970.tab unexpectedly lists XK; remove the supplement")
	}
	before := make(map[string][]string, len(zones))
	for _, z := range zones {
		before[z.ID] = slices.Clone(z.Countries)
	}

	if err := applyZoneCountrySupplements(zones); err != nil {
		t.Fatal(err)
	}
	if err := applyZoneCountrySupplements(zones); err != nil {
		t.Fatal(err)
	}

	for _, z := range zones {
		want := before[z.ID]
		if z.ID == "Europe/Belgrade" {
			want = append(slices.Clone(want), "XK")
		}
		if !slices.Equal(z.Countries, want) {
			t.Errorf("%s countries = %v, want %v", z.ID, z.Countries, want)
		}
	}
	_, coordsAfter, err := parseZone1970("data")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sortedKeys(coords), sortedKeys(coordsAfter)) {
		t.Fatal("coordinate map changed")
	}
	if _, ok := coords["XK"]; ok {
		t.Fatal("XK must not gain country coordinates from Europe/Belgrade")
	}
}

func TestApplyZoneCountrySupplementsMissingZone(t *testing.T) {
	zones := []genZone{{ID: "Europe/Paris", Countries: []string{"FR"}}}
	if err := applyZoneCountrySupplements(zones); err == nil {
		t.Fatal("expected error when Europe/Belgrade is missing")
	}
}

func sortedKeys(m map[string]coordPair) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
