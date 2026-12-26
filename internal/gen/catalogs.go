package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// generation holds the inputs shared by the catalog builders and the outputs
// that later catalogs read. Each build method reads what it needs into locals
// and stores its outputs here before returning.
type generation struct {
	rootDir, dataDir string
	zones            []genZone
	coords           map[string]coordPair
	cldr             cldrData
	regionNames      map[string]string

	countries         []genCountry
	seenAlpha2        map[string]bool
	currencyCountries map[string][]string
	langCountries     map[string][]string
	rawAddresses      map[string]rawAddressEntry
	subs              []genSubdivision
	currencies        []genCurrency
	langs             []genLanguage
	scripts           []genScript
	aliases           map[string]string
	canonicalZones    map[string]bool
}

// buildCountries builds ISO 3166-1 countries and their derived currency, language and region indexes.
func (g *generation) buildCountries() error {
	coords := g.coords
	cldr := g.cldr
	regionNames := g.regionNames
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 1. ISO 3166-1 Countries
	var rawCountries rawISO3166_1
	if err := readJSONFile(filepath.Join(dataDir, "iso_3166-1.json"), &rawCountries); err != nil {
		return err
	}

	currencyCountries := make(map[string][]string)
	langCountries := make(map[string][]string)

	seenAlpha2 := make(map[string]bool, len(rawCountries.Items)+len(userAssignedCountries))
	countries := make([]genCountry, 0, len(rawCountries.Items)+len(userAssignedCountries))
	addCountry := func(alpha2, alpha3, numeric, name, commonName, officialName string, fallbackLat, fallbackLon float64, userAssigned bool) {
		if seenAlpha2[alpha2] {
			return
		}
		seenAlpha2[alpha2] = true
		extra := countryExtras[alpha2]
		subregion := extra.Subregion
		if cldrSub, ok := cldr.CountrySubregion[alpha2]; ok && cldrSub != "" {
			subregion = cldrSub
		}
		topReg := topRegionForSubregion(subregion)
		cCoord, hasCoord := coords[alpha2]
		if !hasCoord {
			cCoord = coordPair{Lat: fallbackLat, Lon: fallbackLon}
		}

		currencies := extra.Currencies
		if cldrCurs, ok := cldr.CountryCurrencies[alpha2]; ok && len(cldrCurs) > 0 {
			currencies = cldrCurs
		}
		languages := extra.Languages
		if cldrLangs, ok := cldr.CountryLanguages[alpha2]; ok && len(cldrLangs) > 0 {
			languages = cldrLangs
		}

		aliases := append([]string(nil), extra.Aliases...)
		if commonName != "" && commonName != name {
			aliases = append(aliases, commonName)
		}

		for _, cur := range currencies {
			currencyCountries[cur] = append(currencyCountries[cur], alpha2)
		}
		for _, lang := range languages {
			langCountries[lang] = append(langCountries[lang], alpha2)
		}

		tld := "." + strings.ToLower(alpha2)
		if override, hasOverride := tldOverrides[alpha2]; hasOverride {
			tld = override
		}

		countries = append(countries, genCountry{
			Alpha2:        alpha2,
			Alpha3:        alpha3,
			Numeric:       numeric,
			IOCCode:       iocCodes[alpha2],
			FIFACode:      fifaCodes[alpha2],
			TLD:           tld,
			VehicleCode:   vehicleCodes[alpha2],
			Name:          name,
			OfficialName:  officialName,
			Demonym:       demonyms[alpha2],
			Aliases:       aliases,
			Region:        topReg,
			Subregion:     subregion,
			RegionName:    regionNames[topReg],
			SubregionName: regionNames[subregion],
			CallingCodes:  extra.CallingCodes,
			Currencies:    currencies,
			Languages:     languages,
			Capital:       extra.Capital,
			Lat:           cCoord.Lat,
			Lon:           cCoord.Lon,
			Independent:   !extra.NonIndep,
			UserAssigned:  userAssigned,
		})
	}

	for _, rc := range rawCountries.Items {
		addCountry(rc.Alpha2, rc.Alpha3, rc.Numeric, rc.Name, rc.CommonName, rc.OfficialName, 0, 0, false)
	}
	for _, ua := range userAssignedCountries {
		addCountry(ua.Alpha2, ua.Alpha3, ua.Numeric, ua.Name, "", ua.OfficialName, ua.Lat, ua.Lon, true)
	}
	slices.SortFunc(countries, func(a, b genCountry) int {
		return cmp.Compare(a.Alpha2, b.Alpha2)
	})
	countryConsts := make([]constEntry, len(countries))
	for i, c := range countries {
		countryConsts[i] = constEntry{Ident: c.Alpha2, Value: c.Alpha2, Comment: c.Name}
	}
	if err := emitConstants(
		filepath.Join(rootDir, "codes_gen.go"),
		"choros", "Alpha2",
		"ISO 3166-1 alpha-2 country and territory code constants.",
		countryConsts,
	); err != nil {
		return err
	}

	g.countries = countries
	g.seenAlpha2 = seenAlpha2
	g.currencyCountries = currencyCountries
	g.langCountries = langCountries

	return nil
}

// buildSubdivisions builds ISO 3166-2 subdivisions.
func (g *generation) buildSubdivisions() error {
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 2. ISO 3166-2 Subdivisions
	var rawSubs rawISO3166_2
	if err := readJSONFile(filepath.Join(dataDir, "iso_3166-2.json"), &rawSubs); err != nil {
		return err
	}
	subs := make([]genSubdivision, 0, len(rawSubs.Items))
	for _, rs := range rawSubs.Items {
		country := ""
		if idx := strings.IndexByte(rs.Code, '-'); idx > 0 {
			country = rs.Code[:idx]
		}
		subs = append(subs, genSubdivision{
			Code:     rs.Code,
			Country:  country,
			Name:     rs.Name,
			Category: rs.Type,
			Parent:   rs.Parent,
		})
	}
	slices.SortFunc(subs, func(a, b genSubdivision) int {
		return cmp.Compare(a.Code, b.Code)
	})
	if err := emitSubdivisions(filepath.Join(rootDir, "subdivision", "data_gen.go"), subs); err != nil {
		return err
	}

	g.subs = subs

	return nil
}

// buildHistoric builds ISO 3166-3 historic countries.
func (g *generation) buildHistoric() error {
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 5. ISO 3166-3 Historic Countries
	var rawHist rawISO3166_3
	if err := readJSONFile(filepath.Join(dataDir, "iso_3166-3.json"), &rawHist); err != nil {
		return err
	}
	histItems := make([]genHistoric, 0, len(rawHist.Items))
	for _, h := range rawHist.Items {
		histItems = append(histItems, genHistoric{
			Code:       h.Alpha4,
			Alpha2:     h.Alpha2,
			Alpha3:     h.Alpha3,
			Numeric:    h.Numeric,
			Name:       h.Name,
			Withdrawn:  h.WithdrawalDate,
			Successors: historicSuccessors[h.Alpha4],
		})
	}
	slices.SortFunc(histItems, func(a, b genHistoric) int {
		return cmp.Compare(a.Code, b.Code)
	})
	if err := emitHistoric(filepath.Join(rootDir, "historic", "data_gen.go"), histItems); err != nil {
		return err
	}

	return nil
}

// buildTimezones builds IANA timezones and their backward links.
func (g *generation) buildTimezones() error {
	zones := g.zones
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 6. IANA Timezones (zone1970.tab + backward links)
	canonicalZones := make(map[string]bool, len(zones))
	for _, z := range zones {
		canonicalZones[z.ID] = true
	}
	tzAliases, err := parseTZBackward(dataDir, canonicalZones)
	if err != nil {
		return err
	}
	winZones, err := parseCLDRWindowsZones(dataDir, canonicalZones, tzAliases)
	if err != nil {
		return err
	}
	if err := emitTimezones(filepath.Join(rootDir, "timezone", "data_gen.go"), zones, tzAliases, winZones); err != nil {
		return err
	}

	g.canonicalZones = canonicalZones

	return nil
}

// buildGroups builds geopolitical and economic groupings.
func (g *generation) buildGroups() error {
	cldr := g.cldr
	seenAlpha2 := g.seenAlpha2
	rootDir := g.rootDir

	// 10. Geopolitical & Economic Groupings (CLDR territoryContainment + curated blocs)
	groups := make([]genGroup, 0, len(curatedGroups))
	for _, def := range curatedGroups {
		rawMembers := def.Members
		if cldrMembers, ok := cldr.TerritoryGroups[def.Code]; ok && len(cldrMembers) > 0 {
			rawMembers = cldrMembers
		}
		members := make([]string, 0, len(rawMembers))
		for _, a2 := range rawMembers {
			if !seenAlpha2[a2] {
				return fmt.Errorf("group %s references unknown alpha2 %q", def.Code, a2)
			}
			if !slices.Contains(members, a2) {
				members = append(members, a2)
			}
		}
		slices.Sort(members)
		groups = append(groups, genGroup{
			Code:     def.Code,
			Name:     def.Name,
			Category: def.Category,
			Members:  members,
		})
	}
	slices.SortFunc(groups, func(a, b genGroup) int {
		return cmp.Compare(a.Code, b.Code)
	})
	if err := emitGroups(filepath.Join(rootDir, "group", "data_gen.go"), groups); err != nil {
		return err
	}
	groupConsts := make([]constEntry, len(groups))
	for i, g := range groups {
		groupConsts[i] = constEntry{Ident: g.Code, Value: g.Code, Comment: g.Name}
	}
	if err := emitConstants(
		filepath.Join(rootDir, "group", "codes_gen.go"),
		"group", "Code",
		"Geopolitical and economic grouping code constants.",
		groupConsts,
	); err != nil {
		return err
	}

	return nil
}

// buildBorders builds land borders and landlocked countries.
func (g *generation) buildBorders() error {
	seenAlpha2 := g.seenAlpha2
	rootDir := g.rootDir

	// 11. Geographic Borders & Landlocked Topology
	symBorders := make(map[string][]string, len(landBorders))
	addBorder := func(a, b string) error {
		if !seenAlpha2[a] {
			return fmt.Errorf("landBorders references unknown alpha2 %q", a)
		}
		if !seenAlpha2[b] {
			return fmt.Errorf("landBorders references unknown alpha2 %q", b)
		}
		if a == b {
			return nil
		}
		if !slices.Contains(symBorders[a], b) {
			symBorders[a] = append(symBorders[a], b)
		}
		return nil
	}
	for a, neighbors := range landBorders {
		for _, b := range neighbors {
			if err := addBorder(a, b); err != nil {
				return err
			}
			if err := addBorder(b, a); err != nil {
				return err
			}
		}
	}
	for a := range symBorders {
		slices.Sort(symBorders[a])
	}
	landlocked := make([]string, 0, len(landlockedCountries))
	for _, a2 := range landlockedCountries {
		if !seenAlpha2[a2] {
			return fmt.Errorf("landlockedCountries references unknown alpha2 %q", a2)
		}
		if !slices.Contains(landlocked, a2) {
			landlocked = append(landlocked, a2)
		}
	}
	slices.Sort(landlocked)
	if err := emitGeo(filepath.Join(rootDir, "geo", "data_gen.go"), symBorders, landlocked); err != nil {
		return err
	}

	return nil
}
