package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type genHistoricalCurrency struct {
	Code string
	From string
	To   string
}
type genCountryLanguage struct {
	Language          string
	PopulationPercent float64
	Status            string
}
type cldrData struct {
	CountryCurrencies      map[string][]string
	HistoricalCurrencies   map[string][]genHistoricalCurrency
	CurrencyDigits         map[string]int
	CashIncrements         map[string]int64
	CountryLanguages       map[string][]string
	CountryLanguageDetails map[string][]genCountryLanguage
	PreferredLanguage      map[string]string
	CountrySubregion       map[string]string
	TerritoryGroups        map[string][]string
}

// cashIncrement converts CLDR fraction data to a cash step in units of
// 10^-digits. Cash rounding counts units of 10^-cashDigits, and the cash
// attributes default to their non-cash equivalents (UTS #35, part 3).
func cashIncrement(digits, rounding, cashDigits, cashRounding string) (int64, error) {
	d, err := strconv.Atoi(digits)
	if err != nil {
		return 0, fmt.Errorf("digits: %w", err)
	}
	cd, err := strconv.Atoi(cmp.Or(cashDigits, digits))
	if err != nil {
		return 0, fmt.Errorf("cash digits: %w", err)
	}
	step, err := strconv.ParseInt(cmp.Or(cashRounding, rounding, "0"), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("cash rounding: %w", err)
	}
	if cd < 0 || cd > d || d > 6 || step < 0 {
		return 0, fmt.Errorf("unsupported digits %d, cash digits %d, rounding %d", d, cd, step)
	}
	step = max(step, 1)
	for range d - cd {
		step *= 10
	}
	return step, nil
}
func parseCLDR(dataDir string) (cldrData, error) {
	out := cldrData{
		CountryCurrencies:      make(map[string][]string),
		HistoricalCurrencies:   make(map[string][]genHistoricalCurrency),
		CurrencyDigits:         make(map[string]int),
		CashIncrements:         make(map[string]int64),
		CountryLanguages:       make(map[string][]string),
		CountryLanguageDetails: make(map[string][]genCountryLanguage),
		PreferredLanguage:      make(map[string]string),
		CountrySubregion:       make(map[string]string),
		TerritoryGroups:        make(map[string][]string),
	}

	// 1. cldr_currency_data.json
	curPath := filepath.Join(dataDir, "cldr_currency_data.json")
	if b, err := os.ReadFile(curPath); err == nil {
		var raw struct {
			Supplemental struct {
				CurrencyData struct {
					Fractions map[string]struct {
						Digits       string `json:"_digits"`
						Rounding     string `json:"_rounding"`
						CashDigits   string `json:"_cashDigits"`
						CashRounding string `json:"_cashRounding"`
					} `json:"fractions"`
					Region map[string][]map[string]struct {
						From   string `json:"_from"`
						To     string `json:"_to"`
						Tender string `json:"_tender"`
					} `json:"region"`
				} `json:"currencyData"`
			} `json:"supplemental"`
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			return out, fmt.Errorf("parse %s: %w", curPath, err)
		}
		for code, f := range raw.Supplemental.CurrencyData.Fractions {
			if d, err := strconv.Atoi(f.Digits); err == nil {
				out.CurrencyDigits[code] = d
			}
			step, err := cashIncrement(f.Digits, f.Rounding, f.CashDigits, f.CashRounding)
			if err != nil {
				return out, fmt.Errorf("cash rounding for %s: %w", code, err)
			}
			if step > 1 {
				out.CashIncrements[code] = step
			}
		}
		for a2, entries := range raw.Supplemental.CurrencyData.Region {
			var active []string
			var hist []genHistoricalCurrency
			for _, entry := range entries {
				for curCode, info := range entry {
					if info.Tender == "false" {
						continue
					}
					if info.To == "" {
						if !slices.Contains(active, curCode) {
							active = append(active, curCode)
						}
					} else {
						hist = append(hist, genHistoricalCurrency{
							Code: curCode,
							From: info.From,
							To:   info.To,
						})
					}
				}
			}
			if len(active) > 0 {
				out.CountryCurrencies[a2] = active
			}
			if len(hist) > 0 {
				slices.SortFunc(hist, func(a, b genHistoricalCurrency) int {
					if a.From != b.From {
						return strings.Compare(a.From, b.From)
					}
					if a.To != b.To {
						return strings.Compare(a.To, b.To)
					}
					return strings.Compare(a.Code, b.Code)
				})
				out.HistoricalCurrencies[a2] = hist
			}
		}
	}

	// 2. cldr_territory_info.json
	infoPath := filepath.Join(dataDir, "cldr_territory_info.json")
	if b, err := os.ReadFile(infoPath); err == nil {
		var raw struct {
			Supplemental struct {
				TerritoryInfo map[string]struct {
					LanguagePopulation map[string]struct {
						OfficialStatus    string `json:"_officialStatus"`
						PopulationPercent string `json:"_populationPercent"`
					} `json:"languagePopulation"`
				} `json:"territoryInfo"`
			} `json:"supplemental"`
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			return out, fmt.Errorf("parse %s: %w", infoPath, err)
		}
		for a2, t := range raw.Supplemental.TerritoryInfo {
			var langs []string
			bestOfficialLang := ""
			bestOfficialPct := -1.0
			bestAnyLang := ""
			bestAnyPct := -1.0
			byBase := make(map[string]genCountryLanguage, len(t.LanguagePopulation))
			statusRank := func(s string) int {
				switch s {
				case "official":
					return 3
				case "de_facto_official":
					return 2
				case "official_regional":
					return 1
				default:
					return 0
				}
			}
			for langTag, lp := range t.LanguagePopulation {
				base := langTag
				if idx := strings.IndexByte(base, '_'); idx > 0 {
					base = base[:idx]
				}
				pct, _ := strconv.ParseFloat(lp.PopulationPercent, 64)
				if cur, exists := byBase[base]; exists {
					if pct > cur.PopulationPercent {
						cur.PopulationPercent = pct
					}
					if statusRank(lp.OfficialStatus) > statusRank(cur.Status) {
						cur.Status = lp.OfficialStatus
					}
					byBase[base] = cur
				} else {
					byBase[base] = genCountryLanguage{
						Language:          base,
						PopulationPercent: pct,
						Status:            lp.OfficialStatus,
					}
				}
				if pct > bestAnyPct || (pct == bestAnyPct && base < bestAnyLang) {
					bestAnyPct = pct
					bestAnyLang = base
				}
				if lp.OfficialStatus == "official" || lp.OfficialStatus == "de_facto_official" {
					if !slices.Contains(langs, base) {
						langs = append(langs, base)
					}
					if pct > bestOfficialPct || (pct == bestOfficialPct && base < bestOfficialLang) {
						bestOfficialPct = pct
						bestOfficialLang = base
					}
				}
			}
			slices.Sort(langs)
			if len(langs) > 0 {
				out.CountryLanguages[a2] = langs
			}
			if len(byBase) > 0 {
				details := make([]genCountryLanguage, 0, len(byBase))
				for _, d := range byBase {
					details = append(details, d)
				}
				slices.SortFunc(details, func(a, b genCountryLanguage) int {
					if a.PopulationPercent != b.PopulationPercent {
						if a.PopulationPercent > b.PopulationPercent {
							return -1
						}
						return 1
					}
					return strings.Compare(a.Language, b.Language)
				})
				out.CountryLanguageDetails[a2] = details
			}
			if bestOfficialLang != "" {
				out.PreferredLanguage[a2] = bestOfficialLang
			} else if bestAnyLang != "" {
				out.PreferredLanguage[a2] = bestAnyLang
			}
		}
	}

	// 3. cldr_territory_containment.json
	contPath := filepath.Join(dataDir, "cldr_territory_containment.json")
	if b, err := os.ReadFile(contPath); err == nil {
		var raw struct {
			Supplemental struct {
				TerritoryContainment map[string]struct {
					Contains []string `json:"_contains"`
				} `json:"territoryContainment"`
			} `json:"supplemental"`
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			return out, fmt.Errorf("parse %s: %w", contPath, err)
		}
		for regCode, tc := range raw.Supplemental.TerritoryContainment {
			if strings.Contains(regCode, "-") {
				continue
			}
			if regCode == "EU" || regCode == "EZ" || regCode == "UN" {
				members := make([]string, 0, len(tc.Contains))
				for _, child := range tc.Contains {
					if len(child) == 2 {
						members = append(members, child)
					}
				}
				slices.Sort(members)
				out.TerritoryGroups[regCode] = members
				continue
			}
			if len(regCode) != 3 {
				continue
			}
			for _, child := range tc.Contains {
				if len(child) == 2 {
					out.CountrySubregion[child] = regCode
				}
			}
		}
	}

	return out, nil
}

type genNameEntry struct {
	Name    string
	Short   string
	Variant string
}

// parseCLDRCalendarPreferences parses internal/gen/data/cldr_calendar_preference.json
// and returns a territory -> primary calendar map (with "001" default).
func parseCLDRCalendarPreferences(dataDir string) (map[string]string, error) {
	path := filepath.Join(dataDir, "cldr_calendar_preference.json")
	var raw struct {
		Supplemental struct {
			CalendarPreferenceData map[string][]string `json:"calendarPreferenceData"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(path, &raw); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(raw.Supplemental.CalendarPreferenceData))
	for terr, cals := range raw.Supplemental.CalendarPreferenceData {
		if len(cals) > 0 && cals[0] != "" {
			out[terr] = cals[0]
		}
	}
	return out, nil
}

// parseCLDRLikelySubtags parses internal/gen/data/cldr_likely_subtags.json and returns
// the CLDR supplemental likelySubtags map.
func parseCLDRLikelySubtags(dataDir string) (map[string]string, error) {
	path := filepath.Join(dataDir, "cldr_likely_subtags.json")
	var raw struct {
		Supplemental struct {
			LikelySubtags map[string]string `json:"likelySubtags"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(path, &raw); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(raw.Supplemental.LikelySubtags))
	for k, v := range raw.Supplemental.LikelySubtags {
		out[strings.ReplaceAll(k, "_", "-")] = strings.ReplaceAll(v, "_", "-")
	}
	return out, nil
}

type genLocalizedNames struct {
	Countries       map[string]map[string]genNameEntry
	Regions         map[string]map[string]string
	Groups          map[string]map[string]string
	Currencies      map[string]map[string]string
	CurrencySymbols map[string]map[string]string
	Languages       map[string]map[string]string
	Scripts         map[string]map[string]string
	TimezoneCities  map[string]map[string]string
	NativeCountries map[string]string
	NativeLanguages map[string]string
}

// parseCLDRNames parses localized territory, region, group, currency, language,
// script display names, timezone exemplar cities, and native endonyms.
func parseCLDRNames(dataDir string, locales []string, validAlpha2, validRegions, validCurrencies, validLanguages, validScripts, validZones map[string]bool) (genLocalizedNames, error) {
	out := genLocalizedNames{
		Countries:       make(map[string]map[string]genNameEntry, len(locales)),
		Regions:         make(map[string]map[string]string, len(locales)),
		Groups:          make(map[string]map[string]string, len(locales)),
		Currencies:      make(map[string]map[string]string, len(locales)),
		CurrencySymbols: make(map[string]map[string]string, len(locales)),
		Languages:       make(map[string]map[string]string, len(locales)),
		Scripts:         make(map[string]map[string]string, len(locales)),
		TimezoneCities:  make(map[string]map[string]string, len(locales)),
		NativeCountries: make(map[string]string, len(validAlpha2)),
		NativeLanguages: make(map[string]string),
	}
	validGroups := map[string]bool{"EU": true, "EZ": true, "UN": true}
	for _, loc := range locales {
		path := filepath.Join(dataDir, fmt.Sprintf("cldr_territories_%s.json", loc))
		b, err := os.ReadFile(path)
		if err != nil {
			return out, fmt.Errorf("read %s: %w", path, err)
		}
		var raw struct {
			Main map[string]struct {
				LocaleDisplayNames struct {
					Territories map[string]string `json:"territories"`
				} `json:"localeDisplayNames"`
			} `json:"main"`
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			return out, fmt.Errorf("parse %s: %w", path, err)
		}
		entry, ok := raw.Main[loc]
		if !ok {
			return out, fmt.Errorf("parse %s: missing main.%s", path, loc)
		}
		perCountry := make(map[string]genNameEntry, len(validAlpha2))
		perRegion := make(map[string]string, len(validRegions))
		perGroup := make(map[string]string, len(validGroups))
		for key, val := range entry.LocaleDisplayNames.Territories {
			if len(key) == 2 && validAlpha2[key] {
				e := perCountry[key]
				e.Name = val
				perCountry[key] = e
			} else if len(key) == 3 && validRegions[key] {
				perRegion[key] = val
			} else if validGroups[key] {
				perGroup[key] = val
			} else if code, ok := strings.CutSuffix(key, "-alt-short"); ok {
				if len(code) == 2 && validAlpha2[code] {
					e := perCountry[code]
					e.Short = val
					perCountry[code] = e
				}
			} else if code, ok := strings.CutSuffix(key, "-alt-variant"); ok {
				if len(code) == 2 && validAlpha2[code] {
					e := perCountry[code]
					e.Variant = val
					perCountry[code] = e
				}
			}
		}
		out.Countries[loc] = perCountry
		out.Regions[loc] = perRegion
		out.Groups[loc] = perGroup
	}

	var rawCurNames map[string]map[string]string
	if err := readJSONFile(filepath.Join(dataDir, "cldr_currency_names.json"), &rawCurNames); err != nil {
		return out, err
	}
	for _, loc := range locales {
		perCur := make(map[string]string, len(rawCurNames[loc]))
		for code, name := range rawCurNames[loc] {
			if validCurrencies[code] && name != "" {
				perCur[code] = name
			}
		}
		out.Currencies[loc] = perCur
	}

	var rawLangNames map[string]map[string]string
	if err := readJSONFile(filepath.Join(dataDir, "cldr_language_names.json"), &rawLangNames); err != nil {
		return out, err
	}
	for _, loc := range locales {
		perLang := make(map[string]string, len(rawLangNames[loc]))
		for code, name := range rawLangNames[loc] {
			if validLanguages[code] && name != "" {
				perLang[code] = name
			}
		}
		out.Languages[loc] = perLang
	}

	var rawScriptNames map[string]map[string]string
	if err := readJSONFile(filepath.Join(dataDir, "cldr_script_names.json"), &rawScriptNames); err != nil {
		return out, err
	}
	for _, loc := range locales {
		perScript := make(map[string]string, len(rawScriptNames[loc]))
		for code, name := range rawScriptNames[loc] {
			if validScripts[code] && name != "" {
				perScript[code] = name
			}
		}
		out.Scripts[loc] = perScript
	}

	var rawCurSyms map[string]map[string]string
	if err := readJSONFile(filepath.Join(dataDir, "cldr_currency_symbols.json"), &rawCurSyms); err != nil {
		return out, err
	}
	for _, loc := range locales {
		perSym := make(map[string]string, len(rawCurSyms[loc]))
		for code, sym := range rawCurSyms[loc] {
			if validCurrencies[code] && sym != "" {
				perSym[code] = sym
			}
		}
		out.CurrencySymbols[loc] = perSym
	}

	var rawTZCities map[string]map[string]string
	if err := readJSONFile(filepath.Join(dataDir, "cldr_timezone_cities.json"), &rawTZCities); err != nil {
		return out, err
	}
	for _, loc := range locales {
		perTZ := make(map[string]string, len(rawTZCities[loc]))
		for id, city := range rawTZCities[loc] {
			if validZones[id] && city != "" {
				perTZ[id] = city
			}
		}
		out.TimezoneCities[loc] = perTZ
	}

	var endonyms rawEndonyms
	if err := readJSONFile(filepath.Join(dataDir, "cldr_endonyms.json"), &endonyms); err != nil {
		return out, err
	}
	for code, name := range endonyms.Countries {
		if validAlpha2[code] && name != "" {
			out.NativeCountries[code] = name
		}
	}
	for code, name := range endonyms.Languages {
		if validLanguages[code] && name != "" {
			out.NativeLanguages[code] = name
		}
	}
	return out, nil
}

// parseCLDRParentLocales parses internal/gen/data/cldr_parent_locales.json and maps
// child locale tags to their nearest supported parent locale in supportedLocales.
func parseCLDRParentLocales(dataDir string, locales []string) (map[string]string, error) {
	path := filepath.Join(dataDir, "cldr_parent_locales.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Supplemental struct {
			ParentLocales struct {
				ParentLocale map[string]string `json:"parentLocale"`
			} `json:"parentLocales"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	supported := make(map[string]bool, len(locales))
	for _, l := range locales {
		supported[l] = true
	}

	rawParents := raw.Supplemental.ParentLocales.ParentLocale
	out := make(map[string]string)
	for child, parent := range rawParents {
		cur := parent
		for steps := 0; steps < 5 && cur != "" && cur != "und" && cur != "root"; steps++ {
			if supported[cur] {
				out[child] = cur
				break
			}
			cur = rawParents[cur]
		}
	}
	return out, nil
}

type cldrPrefsData struct {
	Measurement  map[string]string
	Temperature  map[string]string
	PaperSize    map[string]string
	FirstDay     map[string]string
	WeekendStart map[string]string
	WeekendEnd   map[string]string
	HourCycle    map[string]string
}

func parseCLDRPreferences(dataDir string) (cldrPrefsData, error) {
	var out cldrPrefsData

	// 1. cldr_measurement_data.json
	measPath := filepath.Join(dataDir, "cldr_measurement_data.json")
	var rawMeas struct {
		Supplemental struct {
			MeasurementData struct {
				MeasurementSystem map[string]string `json:"measurementSystem"`
				Temperature       map[string]string `json:"measurementSystem-category-temperature"`
				PaperSize         map[string]string `json:"paperSize"`
			} `json:"measurementData"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(measPath, &rawMeas); err != nil {
		return out, err
	}
	out.Measurement = rawMeas.Supplemental.MeasurementData.MeasurementSystem
	out.Temperature = rawMeas.Supplemental.MeasurementData.Temperature
	out.PaperSize = rawMeas.Supplemental.MeasurementData.PaperSize

	// 2. cldr_week_data.json
	weekPath := filepath.Join(dataDir, "cldr_week_data.json")
	var rawWeek struct {
		Supplemental struct {
			WeekData struct {
				FirstDay     map[string]string `json:"firstDay"`
				WeekendStart map[string]string `json:"weekendStart"`
				WeekendEnd   map[string]string `json:"weekendEnd"`
			} `json:"weekData"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(weekPath, &rawWeek); err != nil {
		return out, err
	}
	out.FirstDay = rawWeek.Supplemental.WeekData.FirstDay
	out.WeekendStart = rawWeek.Supplemental.WeekData.WeekendStart
	out.WeekendEnd = rawWeek.Supplemental.WeekData.WeekendEnd

	// 3. cldr_time_data.json
	timePath := filepath.Join(dataDir, "cldr_time_data.json")
	var rawTime struct {
		Supplemental struct {
			TimeData map[string]struct {
				Preferred string `json:"_preferred"`
			} `json:"timeData"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(timePath, &rawTime); err != nil {
		return out, err
	}
	out.HourCycle = make(map[string]string, len(rawTime.Supplemental.TimeData))
	for k, v := range rawTime.Supplemental.TimeData {
		if v.Preferred != "" {
			out.HourCycle[k] = v.Preferred
		}
	}
	return out, nil
}
func parseCLDRDateFormats(dataDir string) (map[string]string, error) {
	path := filepath.Join(dataDir, "cldr_date_formats.json")
	var out map[string]string
	if err := readJSONFile(path, &out); err != nil {
		return nil, err
	}
	return out, nil
}
func parseCLDRNumberFormats(dataDir string) (map[string]numberSymbols, error) {
	path := filepath.Join(dataDir, "cldr_number_formats.json")
	var out map[string]numberSymbols
	if err := readJSONFile(path, &out); err != nil {
		return nil, err
	}
	// Reject new CLDR skeletons until FormatMinor supports them.
	supported := regexp.MustCompile(`^[^#0,;.]*#,(?:##,)?##0\.00[^#0,;.]*$`)
	for locale, symbols := range out {
		pattern := symbols.CurrencyPattern
		for part := range strings.SplitSeq(pattern, ";") {
			if strings.Count(part, "¤") != 1 || !supported.MatchString(part) {
				return nil, fmt.Errorf("unsupported currency pattern for %s: %q", locale, pattern)
			}
		}
	}
	return out, nil
}

// parseRawCLDRParentLocales returns the full raw CLDR parentLocale map.
func parseRawCLDRParentLocales(dataDir string) (map[string]string, error) {
	path := filepath.Join(dataDir, "cldr_parent_locales.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Supplemental struct {
			ParentLocales struct {
				ParentLocale map[string]string `json:"parentLocale"`
			} `json:"parentLocales"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return raw.Supplemental.ParentLocales.ParentLocale, nil
}
func deriveDateOrder(pattern string) string {
	var order [3]byte
	n := 0
	seenD, seenM, seenY := false, false, false
	inQuote := false
	for i := 0; i < len(pattern) && n < 3; i++ {
		c := pattern[i]
		if c == '\'' {
			inQuote = !inQuote
			continue
		}
		if inQuote {
			continue
		}
		switch c {
		case 'd', 'D':
			if !seenD {
				seenD = true
				order[n] = 'D'
				n++
			}
		case 'M', 'L':
			if !seenM {
				seenM = true
				order[n] = 'M'
				n++
			}
		case 'y', 'Y', 'u', 'U':
			if !seenY {
				seenY = true
				order[n] = 'Y'
				n++
			}
		}
	}
	if n == 3 {
		return string(order[:])
	}
	return "DMY"
}
