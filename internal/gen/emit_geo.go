package main

import (
	"bytes"
	"fmt"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"slices"
	"strings"
)

type genCountry struct {
	Alpha2        string
	Alpha3        string
	Numeric       string
	IOCCode       string
	FIFACode      string
	TLD           string
	VehicleCode   string
	Name          string
	OfficialName  string
	Demonym       string
	Aliases       []string
	Region        string
	Subregion     string
	RegionName    string
	SubregionName string
	CallingCodes  []string
	Currencies    []string
	Languages     []string
	Capital       string
	Lat           float64
	Lon           float64
	Independent   bool
	UserAssigned  bool
}

func emitCountries(path string, countries []genCountry, regions []regionDef, aliases map[string]string) error {
	var buf bytes.Buffer
	emitHeader(&buf, "choros", "github.com/tabularium-orbis/choros/internal/table")

	parents := make(map[string]string, len(regions))
	sortedRegions := slices.Clone(regions)
	slices.SortFunc(sortedRegions, func(a, b regionDef) int { return strings.Compare(a.Code, b.Code) })
	buf.WriteString("var regionsByCode = table.Table[RegionCode, Region]{\n")
	for _, r := range sortedRegions {
		parents[r.Code] = r.Parent
		fmt.Fprintf(&buf, "\t{Key: %q, Value: Region{Code: %q, Name: %q, Parent: %q}},\n", r.Code, r.Code, r.Name, r.Parent)
	}
	buf.WriteString("}\n\n")

	for _, r := range sortedRegions {
		seen := make(map[string]bool)
		for code := r.Code; code != ""; code = parents[code] {
			if _, ok := parents[code]; !ok || seen[code] {
				return fmt.Errorf("invalid region ancestry for %s at %s", r.Code, code)
			}
			seen[code] = true
		}
	}

	buf.WriteString("var allCountries = []Country{\n")
	idxA2 := make(map[string]int, len(countries))
	idxA3 := make(map[string]int, len(countries))
	idxNum := make(map[string]int, len(countries))
	idxIOC := make(map[string]int, len(countries))
	idxFIFA := make(map[string]int, len(countries))
	idxTLD := make(map[string]int, len(countries))
	idxVehicle := make(map[string]int, len(countries))
	idxDemonym := make(map[string]int, len(countries))
	byName := make(map[string]string, len(countries)*2)
	byRegion := make(map[string][]string)
	byCallingCode := make(map[string][]string)
	byCurrency := make(map[string][]string)
	byLanguage := make(map[string][]string)

	for i, c := range countries {
		fmt.Fprintf(&buf, "\t{\n")
		fmt.Fprintf(&buf, "\t\tAlpha2: %q, Alpha3: %q, Numeric: %q,\n", c.Alpha2, c.Alpha3, c.Numeric)
		if c.IOCCode != "" {
			fmt.Fprintf(&buf, "\t\tIOCCode: %q,\n", c.IOCCode)
		}
		if c.FIFACode != "" {
			fmt.Fprintf(&buf, "\t\tFIFACode: %q,\n", c.FIFACode)
		}
		if c.TLD != "" {
			fmt.Fprintf(&buf, "\t\tTLD: %q,\n", c.TLD)
		}
		if c.VehicleCode != "" {
			fmt.Fprintf(&buf, "\t\tVehicleCode: %q,\n", c.VehicleCode)
		}
		fmt.Fprintf(&buf, "\t\tName: %q, OfficialName: %q,\n", c.Name, c.OfficialName)
		if c.Demonym != "" {
			fmt.Fprintf(&buf, "\t\tDemonym: %q,\n", c.Demonym)
		}
		if len(c.Aliases) > 0 {
			fmt.Fprintf(&buf, "\t\tAliases: %s,\n", formatStringSlice("string", c.Aliases))
		}
		if c.Region != "" || c.Subregion != "" {
			fmt.Fprintf(&buf, "\t\tRegion: %q, Subregion: %q, RegionName: %q, SubregionName: %q,\n",
				c.Region, c.Subregion, c.RegionName, c.SubregionName)
		}
		if len(c.CallingCodes) > 0 {
			fmt.Fprintf(&buf, "\t\tCallingCodes: %s,\n", formatStringSlice("CallingCode", c.CallingCodes))
		}
		if len(c.Currencies) > 0 {
			fmt.Fprintf(&buf, "\t\tCurrencies: %s,\n", formatStringSlice("CurrencyCode", c.Currencies))
		}
		if len(c.Languages) > 0 {
			fmt.Fprintf(&buf, "\t\tLanguages: %s,\n", formatStringSlice("LanguageCode", c.Languages))
		}
		if c.Capital != "" {
			fmt.Fprintf(&buf, "\t\tCapital: %q,\n", c.Capital)
		}
		fmt.Fprintf(&buf, "\t\tCoordinates: Coordinates{Latitude: %.4f, Longitude: %.4f},\n", c.Lat, c.Lon)
		fmt.Fprintf(&buf, "\t\tIndependent: %t,\n", c.Independent)
		if c.UserAssigned {
			fmt.Fprintf(&buf, "\t\tUserAssigned: true,\n")
		}
		fmt.Fprintf(&buf, "\t},\n")

		idxA2[c.Alpha2] = i
		if c.Alpha3 != "" {
			idxA3[c.Alpha3] = i
		}
		if c.Numeric != "" {
			idxNum[c.Numeric] = i
		}
		if c.IOCCode != "" {
			idxIOC[c.IOCCode] = i
		}
		if c.FIFACode != "" {
			idxFIFA[c.FIFACode] = i
		}
		if c.TLD != "" {
			idxTLD[c.TLD] = i
		}
		if c.VehicleCode != "" {
			idxVehicle[c.VehicleCode] = i
		}
		if c.Demonym != "" {
			lower := strings.ToLower(c.Demonym)
			if _, exists := idxDemonym[lower]; !exists {
				idxDemonym[lower] = i
			}
			if folded := textfold.Fold(c.Demonym); folded != "" && folded != lower {
				if _, exists := idxDemonym[folded]; !exists {
					idxDemonym[folded] = i
				}
			}
		}
		addNameKey := func(raw string) {
			if raw == "" {
				return
			}
			lower := strings.ToLower(raw)
			byName[lower] = c.Alpha2
			if folded := textfold.Fold(raw); folded != "" && folded != lower {
				if _, exists := byName[folded]; !exists {
					byName[folded] = c.Alpha2
				}
			}
		}
		addNameKey(c.Name)
		addNameKey(c.OfficialName)
		for _, alias := range c.Aliases {
			addNameKey(alias)
		}
		// The two chains can share ancestors. Each country occurs once per region.
		seen := make(map[string]bool)
		for _, code := range []string{c.Region, c.Subregion} {
			for code != "" && !seen[code] {
				seen[code] = true
				byRegion[code] = append(byRegion[code], c.Alpha2)
				code = parents[code]
			}
		}
		for _, cc := range c.CallingCodes {
			byCallingCode[cc] = append(byCallingCode[cc], c.Alpha2)
		}
		for _, cur := range c.Currencies {
			byCurrency[cur] = append(byCurrency[cur], c.Alpha2)
		}
		for _, lang := range c.Languages {
			byLanguage[lang] = append(byLanguage[lang], c.Alpha2)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byAlpha2", "Alpha2", sortedMapKeys(idxA2), idxA2)
	emitIndexRefTable(&buf, "byAlpha3", "Alpha3", sortedMapKeys(idxA3), idxA3)
	emitIndexRefTable(&buf, "byNumeric", "Numeric", sortedMapKeys(idxNum), idxNum)
	emitIndexRefTable(&buf, "byIOC", "string", sortedMapKeys(idxIOC), idxIOC)
	emitIndexRefTable(&buf, "byFIFA", "string", sortedMapKeys(idxFIFA), idxFIFA)
	emitIndexRefTable(&buf, "byTLD", "string", sortedMapKeys(idxTLD), idxTLD)
	emitIndexRefTable(&buf, "byVehicle", "string", sortedMapKeys(idxVehicle), idxVehicle)
	emitIndexRefTable(&buf, "byDemonym", "string", sortedMapKeys(idxDemonym), idxDemonym)

	buf.WriteString("var byName = table.Table[string, Alpha2]{\n")
	for _, k := range sortedMapKeys(byName) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, byName[k])
	}
	buf.WriteString("}\n\n")

	emitSliceTable(&buf, "byRegion", "RegionCode", "Alpha2", byRegion)
	emitSliceTable(&buf, "byCallingCode", "CallingCode", "Alpha2", byCallingCode)
	emitSliceTable(&buf, "byCurrency", "CurrencyCode", "Alpha2", byCurrency)
	for alias, canonical := range aliases {
		if codes := byLanguage[canonical]; len(codes) > 0 {
			byLanguage[alias] = codes
		}
	}
	emitSliceTable(&buf, "byLanguage", "LanguageCode", "Alpha2", byLanguage)

	return writeFormattedGo(path, buf.Bytes())
}

type genSubdivision struct {
	Code     string
	Country  string
	Name     string
	Category string
	Parent   string
}

func emitSubdivisions(path string, subs []genSubdivision) error {
	for i := 1; i < len(subs); i++ {
		if subs[i-1].Code >= subs[i].Code {
			return fmt.Errorf("subdivisions are not strictly sorted by Code: %q then %q", subs[i-1].Code, subs[i].Code)
		}
	}
	closed := make(map[string]bool)
	lastCountry := ""
	for _, s := range subs {
		if s.Country != lastCountry {
			if closed[s.Country] {
				return fmt.Errorf("subdivisions for country %q are not contiguous", s.Country)
			}
			if lastCountry != "" {
				closed[lastCountry] = true
			}
			lastCountry = s.Country
		}
	}
	var buf bytes.Buffer
	emitHeader(&buf, "subdivision", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")
	byCountry := make(map[string][2]int)
	byParent := make(map[string][]int)
	buf.WriteString("var allSubdivisions = []Subdivision{\n")
	for i, s := range subs {
		fmt.Fprintf(&buf, "\t{Code: %q, Country: %q, Name: %q", s.Code, s.Country, s.Name)
		if s.Category != "" {
			fmt.Fprintf(&buf, ", Category: %q", s.Category)
		}
		if s.Parent != "" {
			fmt.Fprintf(&buf, ", Parent: %q", s.Parent)
		}
		buf.WriteString("},\n")
		bounds, ok := byCountry[s.Country]
		if !ok {
			byCountry[s.Country] = [2]int{i, i + 1}
		} else {
			bounds[1] = i + 1
			byCountry[s.Country] = bounds
		}
		if s.Parent != "" {
			byParent[s.Parent] = append(byParent[s.Parent], i)
		}
	}
	buf.WriteString("}\n\n")
	buf.WriteString("var byCountry = table.Table[choros.Alpha2, [2]int]{\n")
	for _, k := range sortedMapKeys(byCountry) {
		v := byCountry[k]
		fmt.Fprintf(&buf, "\t{Key: %q, Value: [2]int{%d, %d}},\n", k, v[0], v[1])
	}
	buf.WriteString("}\n\nvar byParent = table.Table[Code, []int]{\n")
	for _, k := range sortedMapKeys(byParent) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %s},\n", k, formatIntSlice(byParent[k]))
	}
	buf.WriteString("}\n")
	return writeFormattedGo(path, buf.Bytes())
}

type genHistoric struct {
	Code       string
	Alpha2     string
	Alpha3     string
	Numeric    string
	Name       string
	Withdrawn  string
	Successors []string
}

func emitHistoric(path string, items []genHistoric) error {
	var buf bytes.Buffer
	emitHeader(&buf, "historic", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCode := make(map[string]int, len(items))
	byFormer := make(map[string][]string)
	bySuccessor := make(map[string][]string)

	buf.WriteString("var allHistoric = []Country{\n")
	for i, h := range items {
		fmt.Fprintf(&buf, "\t{Code: %q, Alpha2: %q, Alpha3: %q, Numeric: %q, Name: %q",
			h.Code, h.Alpha2, h.Alpha3, h.Numeric, h.Name)
		if h.Withdrawn != "" {
			fmt.Fprintf(&buf, ", Withdrawn: %q", h.Withdrawn)
		}
		if len(h.Successors) > 0 {
			fmt.Fprintf(&buf, ", Successors: %s", formatStringSlice("choros.Alpha2", h.Successors))
		}
		buf.WriteString("},\n")
		idxCode[h.Code] = i
		byFormer[h.Alpha2] = append(byFormer[h.Alpha2], h.Code)
		for _, succ := range h.Successors {
			bySuccessor[succ] = append(bySuccessor[succ], h.Code)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCode", "Code", sortedMapKeys(idxCode), idxCode)
	emitSliceTable(&buf, "byFormerAlpha2", "string", "Code", byFormer)
	emitSliceTable(&buf, "bySuccessor", "choros.Alpha2", "Code", bySuccessor)

	return writeFormattedGo(path, buf.Bytes())
}

type genZone struct {
	ID        string
	Countries []string
	Lat       float64
	Lon       float64
	Comment   string
}

func emitTimezones(path string, zones []genZone, aliases map[string]string, win genWindowsZones) error {
	var buf bytes.Buffer
	emitHeader(&buf, "timezone", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxID := make(map[string]int, len(zones))
	byCountry := make(map[string][]string)

	buf.WriteString("var allZones = []Zone{\n")
	for i, z := range zones {
		fmt.Fprintf(&buf, "\t{ID: %q, Countries: %s, Coordinates: choros.Coordinates{Latitude: %.4f, Longitude: %.4f}",
			z.ID, formatStringSlice("choros.Alpha2", z.Countries), z.Lat, z.Lon)
		if z.Comment != "" {
			fmt.Fprintf(&buf, ", Comment: %q", z.Comment)
		}
		buf.WriteString("},\n")
		idxID[z.ID] = i
		for _, a2 := range z.Countries {
			byCountry[a2] = append(byCountry[a2], z.ID)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byID", "ID", sortedMapKeys(idxID), idxID)
	emitSliceTable(&buf, "byCountry", "choros.Alpha2", "ID", byCountry)

	canonicalToAliases := make(map[string][]string)
	buf.WriteString("var aliasToCanonical = table.Table[string, ID]{\n")
	for _, alias := range sortedMapKeys(aliases) {
		canon := aliases[alias]
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", alias, canon)
		canonicalToAliases[canon] = append(canonicalToAliases[canon], alias)
	}
	buf.WriteString("}\n\n")

	emitSliceTable(&buf, "canonicalToAliases", "ID", "string", canonicalToAliases)

	buf.WriteString("var windowsToIANA = table.Table[string, ID]{\n")
	for _, name := range sortedMapKeys(win.DefaultToIANA) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", name, win.DefaultToIANA[name])
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var windowsTerritoryToIANA = table.Table[string, ID]{\n")
	for _, key := range sortedMapKeys(win.TerritoryToIANA) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", key, win.TerritoryToIANA[key])
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var ianaToWindows = table.Table[ID, string]{\n")
	for _, id := range sortedMapKeys(win.IANAToWindows) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", id, win.IANAToWindows[id])
	}
	buf.WriteString("}\n\n")

	return writeFormattedGo(path, buf.Bytes())
}

type genGroup struct {
	Code     string
	Name     string
	Category string
	Members  []string
}

func emitGroups(path string, groups []genGroup) error {
	var buf bytes.Buffer
	emitHeader(&buf, "group", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCode := make(map[string]int, len(groups))
	byCountry := make(map[string][]string)

	buf.WriteString("var allGroups = []Group{\n")
	for i, g := range groups {
		if !slices.IsSorted(g.Members) {
			return fmt.Errorf("group %s members are not sorted", g.Code)
		}
		fmt.Fprintf(&buf, "\t{Code: %q, Name: %q, Category: %q, Members: %s},\n",
			g.Code, g.Name, g.Category, formatStringSlice("choros.Alpha2", g.Members))
		idxCode[g.Code] = i
		for _, a2 := range g.Members {
			byCountry[a2] = append(byCountry[a2], g.Code)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCode", "Code", sortedMapKeys(idxCode), idxCode)

	for a2 := range byCountry {
		slices.Sort(byCountry[a2])
	}
	emitSliceTable(&buf, "byCountry", "choros.Alpha2", "Code", byCountry)

	return writeFormattedGo(path, buf.Bytes())
}
func emitGeo(path string, borders map[string][]string, landlocked []string) error {
	landlocked = slices.Clone(landlocked)
	slices.Sort(landlocked)
	var buf bytes.Buffer
	emitHeader(&buf, "geo", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	emitSliceTable(&buf, "byCountry", "choros.Alpha2", "choros.Alpha2", borders)

	buf.WriteString("var allLandlocked = ")
	buf.WriteString(formatStringSlice("choros.Alpha2", landlocked))
	buf.WriteString("\n\n")

	return writeFormattedGo(path, buf.Bytes())
}
