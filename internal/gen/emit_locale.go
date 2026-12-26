package main

import (
	"bytes"
	"fmt"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"slices"
	"strings"
)

type genCurrency struct {
	Code       string
	Numeric    string
	Name       string
	Symbol     string
	MinorUnits int
	Countries  []string
}

func emitCurrencies(path string, currencies []genCurrency, historical map[string][]genHistoricalCurrency, cash map[string]int64) error {
	var buf bytes.Buffer
	emitHeader(&buf, "currency", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCode := make(map[string]int, len(currencies))
	byNumeric := make(map[string]string, len(currencies))
	byName := make(map[string]string, len(currencies))
	byCountry := make(map[string][]string)
	activeCode := make(map[string]bool, len(currencies))

	buf.WriteString("var allCurrencies = []Currency{\n")
	for i, c := range currencies {
		activeCode[c.Code] = len(c.Countries) > 0
		fmt.Fprintf(&buf, "\t{Code: %q, Numeric: %q, Name: %q, Symbol: %q, MinorUnits: %d",
			c.Code, c.Numeric, c.Name, c.Symbol, c.MinorUnits)
		if len(c.Countries) > 0 {
			fmt.Fprintf(&buf, ", Countries: %s", formatStringSlice("choros.Alpha2", c.Countries))
		}
		buf.WriteString("},\n")
		idxCode[c.Code] = i
		if c.Numeric != "" {
			byNumeric[c.Numeric] = c.Code
		}
		setName := func(key string) {
			if key == "" {
				return
			}
			if prev, exists := byName[key]; !exists || (!activeCode[prev] && len(c.Countries) > 0) {
				byName[key] = c.Code
			}
		}
		lower := strings.ToLower(c.Name)
		setName(lower)
		if folded := textfold.Fold(c.Name); folded != lower {
			setName(folded)
		}
		for _, a2 := range c.Countries {
			byCountry[a2] = append(byCountry[a2], c.Code)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCode", "Code", sortedMapKeys(idxCode), idxCode)

	buf.WriteString("// cashIncrements holds CLDR cash steps above one minor unit.\n")
	buf.WriteString("var cashIncrements = table.Table[Code, int64]{\n")
	for _, code := range sortedMapKeys(cash) {
		if _, ok := idxCode[code]; ok {
			fmt.Fprintf(&buf, "\t{Key: %q, Value: %d},\n", code, cash[code])
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var byNumeric = table.Table[string, Code]{\n")
	for _, k := range sortedMapKeys(byNumeric) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, byNumeric[k])
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var byName = table.Table[string, Code]{\n")
	for _, k := range sortedMapKeys(byName) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, byName[k])
	}
	buf.WriteString("}\n\n")

	emitSliceTable(&buf, "byCountry", "choros.Alpha2", "Code", byCountry)

	buf.WriteString("var historicalByCountry = table.Table[choros.Alpha2, []HistoricalEntry]{\n")
	for _, a2 := range sortedMapKeys(historical) {
		entries := historical[a2]
		if len(entries) == 0 {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: []HistoricalEntry{\n", a2)
		for _, e := range entries {
			fmt.Fprintf(&buf, "\t\t{Code: %q", e.Code)
			if e.From != "" {
				fmt.Fprintf(&buf, ", From: %q", e.From)
			}
			if e.To != "" {
				fmt.Fprintf(&buf, ", To: %q", e.To)
			}
			buf.WriteString("},\n")
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n\n")

	return writeFormattedGo(path, buf.Bytes())
}

type genLanguage struct {
	Code      string
	Alpha2    string
	Alpha3    string
	Name      string
	Scope     string
	Type      string
	Countries []string
}
type genScript struct {
	Code      string
	Numeric   string
	Name      string
	Direction string
}

func emitLocale(path string, langs []genLanguage, aliases map[string]string, scripts []genScript, likely map[string]string, spoken map[string][]genCountryLanguage) error {
	langCodes := make(map[string]struct{}, len(langs))
	for i, l := range langs {
		if i > 0 && langs[i-1].Code >= l.Code {
			return fmt.Errorf("languages are not strictly sorted by Code: %q then %q", langs[i-1].Code, l.Code)
		}
		langCodes[l.Code] = struct{}{}
	}
	for alias := range aliases {
		if _, exists := langCodes[alias]; exists {
			return fmt.Errorf("language alias %q collides with canonical language code", alias)
		}
	}
	for i := 1; i < len(scripts); i++ {
		if scripts[i-1].Code >= scripts[i].Code {
			return fmt.Errorf("scripts are not strictly sorted by Code: %q then %q", scripts[i-1].Code, scripts[i].Code)
		}
	}
	var buf bytes.Buffer
	emitHeader(&buf, "locale", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")
	byCountry := make(map[string][]int)
	buf.WriteString("var allLanguages = []Language{\n")
	for i, l := range langs {
		fmt.Fprintf(&buf, "\t{Code: %q", l.Code)
		if l.Alpha2 != "" {
			fmt.Fprintf(&buf, ", Alpha2: %q", l.Alpha2)
		}
		if l.Alpha3 != "" {
			fmt.Fprintf(&buf, ", Alpha3: %q", l.Alpha3)
		}
		fmt.Fprintf(&buf, ", Name: %q", l.Name)
		if l.Scope != "" {
			fmt.Fprintf(&buf, ", Scope: %q", l.Scope)
		}
		if l.Type != "" {
			fmt.Fprintf(&buf, ", Type: %q", l.Type)
		}
		if len(l.Countries) > 0 {
			fmt.Fprintf(&buf, ", Countries: %s", formatStringSlice("choros.Alpha2", l.Countries))
		}
		buf.WriteString("},\n")
		for _, a2 := range l.Countries {
			byCountry[a2] = append(byCountry[a2], i)
		}
	}
	buf.WriteString("}\n\nvar allScripts = []Script{\n")
	for _, s := range scripts {
		dir := "DirectionLTR"
		if s.Direction == "RTL" {
			dir = "DirectionRTL"
		}
		fmt.Fprintf(&buf, "\t{Code: %q, Numeric: %q, Name: %q, Direction: %s},\n", s.Code, s.Numeric, s.Name, dir)
	}
	buf.WriteString("}\n\nvar langAliases = table.Table[LanguageCode, LanguageCode]{\n")
	for _, k := range sortedMapKeys(aliases) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, aliases[k])
	}
	buf.WriteString("}\n\n")
	buf.WriteString("var byCountry = table.Table[choros.Alpha2, []int]{\n")
	for _, k := range sortedMapKeys(byCountry) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %s},\n", k, formatIntSlice(byCountry[k]))
	}
	buf.WriteString("}\n\n")
	buf.WriteString("var likelySubtags = table.Table[string, string]{\n")
	for _, k := range sortedMapKeys(likely) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, likely[k])
	}
	buf.WriteString("}\n\n")
	buf.WriteString("var spokenByCountry = table.Table[choros.Alpha2, []CountryLanguage]{\n")
	for _, a2 := range sortedMapKeys(spoken) {
		entries := spoken[a2]
		if len(entries) == 0 {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: []CountryLanguage{\n", a2)
		for _, e := range entries {
			status := ""
			switch e.Status {
			case "official":
				status = "StatusOfficial"
			case "de_facto_official":
				status = "StatusDeFactoOfficial"
			case "official_regional":
				status = "StatusOfficialRegional"
			}
			fmt.Fprintf(&buf, "\t\t{Language: %q, PopulationPercent: %g", e.Language, e.PopulationPercent)
			if status != "" {
				fmt.Fprintf(&buf, ", Status: %s", status)
			}
			buf.WriteString("},\n")
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n")
	return writeFormattedGo(path, buf.Bytes())
}
func emitNames(path string, locales []string, data genLocalizedNames, parentLocales, aliases map[string]string) error {
	var buf bytes.Buffer
	emitHeader(&buf, "namedata", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/group", "github.com/tabularium-orbis/choros/timezone", "github.com/tabularium-orbis/choros/internal/table")

	sortedLocales := slices.Clone(locales)
	slices.Sort(sortedLocales)

	buf.WriteString("var SupportedLocales = ")
	buf.WriteString(formatStringSlice("string", sortedLocales))
	buf.WriteString("\n\n")

	// Keep locale fallback usable without linking the full ISO language catalog.
	buf.WriteString("var LocaleAliases = table.Table[string, string]{\n")
	for _, alias := range sortedMapKeys(aliases) {
		if slices.Contains(sortedLocales, aliases[alias]) {
			fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", alias, aliases[alias])
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var ParentLocales = table.Table[string, string]{\n")
	for _, k := range sortedMapKeys(parentLocales) {
		fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", k, parentLocales[k])
	}
	buf.WriteString("}\n\n")

	quote := func(v string) string { return fmt.Sprintf("%q", v) }
	emitLocaleTable(&buf, "CountriesByLocale", "choros.Alpha2", "CountryName", sortedLocales, data.Countries, func(e genNameEntry) string {
		if e.Short == "" && e.Variant == "" {
			return fmt.Sprintf("CountryName{Name: %q}", e.Name)
		}
		return fmt.Sprintf("CountryName{Name: %q, Alt: &AltNames{Short: %q, Variant: %q}}", e.Name, e.Short, e.Variant)
	})

	// The first code in sorted order keeps a name shared by several countries.
	byLocaleName := make(map[string]map[string]string, len(sortedLocales))
	byAnyName := make(map[string]string)
	index := func(m map[string]string, name, code string) {
		for _, k := range []string{strings.ToLower(name), textfold.Fold(name)} {
			if _, exists := m[k]; !exists && k != "" {
				m[k] = code
			}
		}
	}
	for _, loc := range sortedLocales {
		perCountry := data.Countries[loc]
		idx := make(map[string]string, len(perCountry)*2)
		for _, a2 := range sortedMapKeys(perCountry) {
			e := perCountry[a2]
			for _, name := range []string{e.Name, e.Short, e.Variant} {
				index(idx, name, a2)
				index(byAnyName, name, a2)
			}
		}
		byLocaleName[loc] = idx
	}
	for _, a2 := range sortedMapKeys(data.NativeCountries) {
		index(byAnyName, data.NativeCountries[a2], a2)
	}
	emitLocaleTable(&buf, "CountryByLocaleName", "string", "choros.Alpha2", sortedLocales, byLocaleName, quote)
	emitTable(&buf, "CountryByAnyName", "string", "choros.Alpha2", byAnyName)

	emitLocaleTable(&buf, "RegionsByLocale", "choros.RegionCode", "string", sortedLocales, data.Regions, quote)
	emitLocaleTable(&buf, "GroupsByLocale", "group.Code", "string", sortedLocales, data.Groups, quote)
	emitLocaleTable(&buf, "CurrenciesByLocale", "choros.CurrencyCode", "string", sortedLocales, data.Currencies, quote)
	emitLocaleTable(&buf, "CurrencySymbolsByLocale", "choros.CurrencyCode", "string", sortedLocales, data.CurrencySymbols, quote)
	emitLocaleTable(&buf, "TimezoneCitiesByLocale", "timezone.ID", "string", sortedLocales, data.TimezoneCities, quote)
	emitLocaleTable(&buf, "LanguagesByLocale", "choros.LanguageCode", "string", sortedLocales, data.Languages, quote)
	emitLocaleTable(&buf, "ScriptsByLocale", "choros.ScriptCode", "string", sortedLocales, data.Scripts, quote)
	emitTable(&buf, "NativeCountries", "choros.Alpha2", "string", data.NativeCountries)
	emitTable(&buf, "NativeLanguages", "choros.LanguageCode", "string", data.NativeLanguages)

	return writeFormattedGo(path, buf.Bytes())
}

type genPreferences struct {
	Country           string
	PreferredLanguage string
	Measurement       string
	Temperature       string
	PaperSize         string
	CurrencyPattern   string
	DecimalSeparator  string
	GroupSeparator    string
	HourCycle         string
	DateOrder         string
	DateFormat        string
	Calendar          string
	NumberingSystem   string
	FirstDayOfWeek    string
	WeekendStart      string
	WeekendEnd        string
}

func emitPreferences(path string, prefs []genPreferences) error {
	var buf bytes.Buffer
	emitHeader(&buf, "preferences", "time", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCountry := make(map[string]int, len(prefs))
	buf.WriteString("var allPreferences = []Preferences{\n")
	for i, p := range prefs {
		fmt.Fprintf(&buf, "\t{Country: %q", p.Country)
		if p.PreferredLanguage != "" {
			fmt.Fprintf(&buf, ", PreferredLanguage: %q", p.PreferredLanguage)
		}
		fmt.Fprintf(&buf, ", MeasurementSystem: %q, TemperatureUnit: %q, PaperSize: %q, DecimalSeparator: %q, GroupSeparator: %q",
			p.Measurement, p.Temperature, p.PaperSize, p.DecimalSeparator, p.GroupSeparator)
		fmt.Fprintf(&buf, ", CurrencyPattern: %q", p.CurrencyPattern)
		fmt.Fprintf(&buf, ", HourCycle: %q, DateOrder: %q, DateFormat: %q, Calendar: %q, NumberingSystem: %q, FirstDayOfWeek: %s, WeekendStart: %s, WeekendEnd: %s},\n",
			p.HourCycle, p.DateOrder, p.DateFormat, p.Calendar, p.NumberingSystem, p.FirstDayOfWeek, p.WeekendStart, p.WeekendEnd)
		idxCountry[p.Country] = i
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCountry", "choros.Alpha2", sortedMapKeys(idxCountry), idxCountry)

	return writeFormattedGo(path, buf.Bytes())
}

type genTravel struct {
	Country          string
	DrivingSide      string
	Voltage          int
	Frequency        int
	PlugTypes        []string
	EmergencyNumbers []string
	EmergencyPattern string
}

func emitTravel(path string, items []genTravel) error {
	var buf bytes.Buffer
	emitHeader(&buf, "travel", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCountry := make(map[string]int, len(items))
	byDrivingSide := make(map[string][]string)
	byPlugType := make(map[string][]string)

	buf.WriteString("var allTravel = []Info{\n")
	for i, t := range items {
		fmt.Fprintf(&buf, "\t{Country: %q", t.Country)
		if t.DrivingSide != "" {
			fmt.Fprintf(&buf, ", DrivingSide: %q", t.DrivingSide)
		}
		if t.Voltage > 0 {
			fmt.Fprintf(&buf, ", Voltage: %d", t.Voltage)
		}
		if t.Frequency > 0 {
			fmt.Fprintf(&buf, ", Frequency: %d", t.Frequency)
		}
		if len(t.PlugTypes) > 0 {
			fmt.Fprintf(&buf, ", PlugTypes: %s", formatStringSlice("PlugType", t.PlugTypes))
		}
		if len(t.EmergencyNumbers) > 0 {
			fmt.Fprintf(&buf, ", EmergencyNumbers: %s", formatStringSlice("string", t.EmergencyNumbers))
		}
		if t.EmergencyPattern != "" {
			fmt.Fprintf(&buf, ", EmergencyPattern: %q", t.EmergencyPattern)
		}
		buf.WriteString("},\n")
		idxCountry[t.Country] = i
		if t.DrivingSide != "" {
			byDrivingSide[t.DrivingSide] = append(byDrivingSide[t.DrivingSide], t.Country)
		}
		for _, p := range t.PlugTypes {
			byPlugType[p] = append(byPlugType[p], t.Country)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCountry", "choros.Alpha2", sortedMapKeys(idxCountry), idxCountry)
	emitSliceTable(&buf, "byDrivingSide", "DrivingSide", "choros.Alpha2", byDrivingSide)
	emitSliceTable(&buf, "byPlugType", "PlugType", "choros.Alpha2", byPlugType)

	return writeFormattedGo(path, buf.Bytes())
}

// emitSearch writes the group search labels in the normalized form that
// textfold.Words gives queries, so the first search builds no index.
func emitSearch(path string, groups []groupDef, byLocale map[string]map[string]string) error {
	var buf bytes.Buffer
	emitHeader(&buf, "search", "github.com/tabularium-orbis/choros/group")
	buf.WriteString("var groupLabels = []labeledEntry[group.Code]{\n")
	sorted := slices.SortedFunc(slices.Values(groups), func(a, b groupDef) int { return strings.Compare(a.Code, b.Code) })
	for _, g := range sorted {
		labels := []string{textfold.Words(g.Code), textfold.Words(g.Name), textfold.Words(g.Category)}
		for _, perGroup := range byLocale {
			labels = append(labels, textfold.Words(perGroup[g.Code]))
		}
		slices.Sort(labels)
		fmt.Fprintf(&buf, "\t{%q, labelSet{\n", g.Code)
		for _, l := range slices.Compact(labels) {
			if l != "" {
				fmt.Fprintf(&buf, "\t\t{%q, %#x},\n", l, textfold.RuneMask(l))
			}
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n")
	return writeFormattedGo(path, buf.Bytes())
}
