package main

import (
	"fmt"
	"slices"
)

// zoneCountrySupplement adds country codes that zone1970.tab omits for a zone.
type zoneCountrySupplement struct {
	ZoneID    string
	Countries []string
}

// zoneCountrySupplements lists curated additions to zone1970.tab country lists.
//
// XK (Kosovo) is not an ISO 3166-1 code, so zone1970.tab lists no country for
// it. Kosovo keeps the same local time as Europe/Belgrade, so XK is appended to
// that zone's country list after the zone1970.tab entries.
var zoneCountrySupplements = []zoneCountrySupplement{
	{ZoneID: "Europe/Belgrade", Countries: []string{"XK"}},
}

// applyZoneCountrySupplements appends the supplemental country codes to their zones.
// Call it after parseZone1970 has derived country coordinates: it changes only the
// zone country lists, so Country.Coordinates stay as they are. It fails when a target
// zone is missing from zone1970.tab, and it skips codes that are already listed.
func applyZoneCountrySupplements(zones []genZone) error {
	for _, sup := range zoneCountrySupplements {
		i := slices.IndexFunc(zones, func(z genZone) bool { return z.ID == sup.ZoneID })
		if i < 0 {
			return fmt.Errorf("zone country supplement: zone %q not found in zone1970.tab", sup.ZoneID)
		}
		for _, cc := range sup.Countries {
			if !slices.Contains(zones[i].Countries, cc) {
				zones[i].Countries = append(zones[i].Countries, cc)
			}
		}
	}
	return nil
}
