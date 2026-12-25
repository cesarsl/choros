package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type rawISO3166_1 struct {
	Items []struct {
		Alpha2       string `json:"alpha_2"`
		Alpha3       string `json:"alpha_3"`
		Name         string `json:"name"`
		CommonName   string `json:"common_name"`
		OfficialName string `json:"official_name"`
		Numeric      string `json:"numeric"`
	} `json:"3166-1"`
}

type rawISO3166_2 struct {
	Items []struct {
		Code   string `json:"code"`
		Name   string `json:"name"`
		Type   string `json:"type"`
		Parent string `json:"parent"`
	} `json:"3166-2"`
}

type rawISO3166_3 struct {
	Items []struct {
		Alpha2         string `json:"alpha_2"`
		Alpha3         string `json:"alpha_3"`
		Alpha4         string `json:"alpha_4"`
		Name           string `json:"name"`
		Numeric        string `json:"numeric"`
		WithdrawalDate string `json:"withdrawal_date"`
		Comment        string `json:"comment"`
	} `json:"3166-3"`
}

type rawISO4217 struct {
	Items []struct {
		Alpha3  string `json:"alpha_3"`
		Name    string `json:"name"`
		Numeric string `json:"numeric"`
	} `json:"4217"`
}

type rawISO639_2 struct {
	Items []struct {
		Alpha2        string `json:"alpha_2"`
		Alpha3        string `json:"alpha_3"`
		Bibliographic string `json:"bibliographic"`
		Name          string `json:"name"`
	} `json:"639-2"`
}

type rawISO639_3 struct {
	Items []struct {
		Alpha2 string `json:"alpha_2"`
		Alpha3 string `json:"alpha_3"`
		Name   string `json:"name"`
		Scope  string `json:"scope"`
		Type   string `json:"type"`
	} `json:"639-3"`
}

type rawISO15924 struct {
	Items []struct {
		Alpha4  string `json:"alpha_4"`
		Name    string `json:"name"`
		Numeric string `json:"numeric"`
	} `json:"15924"`
}

type coordPair struct {
	Lat float64
	Lon float64
}

func readJSONFile(path string, target any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(b, target); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}
	return nil
}

// parseZone1970 parses internal/gen/data/zone1970.tab into both the full list of IANA
// timezones and the primary ISO 6709 coordinates per ISO 3166-1 alpha-2 country code.
func parseZone1970(dataDir string) ([]genZone, map[string]coordPair, error) {
	f, err := os.Open(filepath.Join(dataDir, "zone1970.tab"))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var zones []genZone
	coords := make(map[string]coordPair)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		ccList := strings.Split(fields[0], ",")
		var countries []string
		for _, cc := range ccList {
			cc = strings.TrimSpace(cc)
			if cc != "" {
				countries = append(countries, cc)
			}
		}
		c, err := parseISO6709(fields[1])
		if err != nil {
			continue
		}
		for _, cc := range countries {
			if _, exists := coords[cc]; !exists {
				coords[cc] = c
			}
		}
		comment := ""
		if len(fields) >= 4 {
			comment = strings.TrimSpace(fields[3])
		}
		zones = append(zones, genZone{
			ID:        strings.TrimSpace(fields[2]),
			Countries: countries,
			Lat:       c.Lat,
			Lon:       c.Lon,
			Comment:   comment,
		})
	}
	return zones, coords, scanner.Err()
}

// parseISO6709 parses ±DDMM±DDDMM or ±DDMMSS±DDDMMSS into decimal degrees.
func parseISO6709(s string) (coordPair, error) {
	if len(s) < 11 {
		return coordPair{}, fmt.Errorf("short iso6709: %q", s)
	}
	// Find second sign (+/-) after index 0.
	splitIdx := -1
	for i := 1; i < len(s); i++ {
		if s[i] == '+' || s[i] == '-' {
			splitIdx = i
			break
		}
	}
	if splitIdx < 0 {
		return coordPair{}, fmt.Errorf("invalid iso6709: %q", s)
	}
	lat, err := parseDMS(s[:splitIdx], true)
	if err != nil {
		return coordPair{}, err
	}
	lon, err := parseDMS(s[splitIdx:], false)
	if err != nil {
		return coordPair{}, err
	}
	return coordPair{Lat: lat, Lon: lon}, nil
}

func parseDMS(s string, isLat bool) (float64, error) {
	if len(s) == 0 {
		return 0, fmt.Errorf("invalid dms %q", s)
	}
	sign := 1.0
	if s[0] == '-' {
		sign = -1.0
	}
	digits := s[1:]
	degLen := 3
	if isLat {
		degLen = 2
	}
	if len(digits) < degLen+2 {
		return 0, fmt.Errorf("invalid dms %q", s)
	}
	deg, err := strconv.Atoi(digits[:degLen])
	if err != nil {
		return 0, err
	}
	min, err := strconv.Atoi(digits[degLen : degLen+2])
	if err != nil {
		return 0, err
	}
	sec := 0
	if len(digits) >= degLen+4 {
		sec, err = strconv.Atoi(digits[degLen+2 : degLen+4])
		if err != nil {
			return 0, err
		}
	}
	val := sign * (float64(deg) + float64(min)/60.0 + float64(sec)/3600.0)
	return math.Round(val*10000) / 10000, nil
}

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

// parseTZBackward parses IANA tzdb's backward file and returns a map of legacy alias
// names to canonical zone1970.tab zone IDs.
func parseTZBackward(dataDir string, canonicalZones map[string]bool) (map[string]string, error) {
	path := filepath.Join(dataDir, "tz_backward")
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	rawLinks := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "Link" {
			continue
		}
		target, linkName := fields[1], fields[2]
		if target != "" && linkName != "" && target != linkName {
			rawLinks[linkName] = target
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	resolved := make(map[string]string, len(rawLinks))
	for linkName := range rawLinks {
		if canonicalZones[linkName] {
			continue
		}
		cur := linkName
		for range 8 {
			next, ok := rawLinks[cur]
			if !ok {
				break
			}
			cur = next
			if canonicalZones[cur] {
				resolved[linkName] = cur
				break
			}
		}
	}
	return resolved, nil
}

type genWindowsZones struct {
	DefaultToIANA   map[string]string
	TerritoryToIANA map[string]string
	IANAToWindows   map[string]string
}

// parseCLDRWindowsZones parses internal/gen/data/cldr_windows_zones.json and maps
// Windows timezone names to canonical IANA zone IDs (plus Etc/UTC for UTC).
func parseCLDRWindowsZones(dataDir string, canonicalZones map[string]bool, aliases map[string]string) (genWindowsZones, error) {
	path := filepath.Join(dataDir, "cldr_windows_zones.json")
	var raw struct {
		Supplemental struct {
			WindowsZones struct {
				MapTimezones []struct {
					MapZone struct {
						Other     string `json:"_other"`
						Type      string `json:"_type"`
						Territory string `json:"_territory"`
					} `json:"mapZone"`
				} `json:"mapTimezones"`
			} `json:"windowsZones"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(path, &raw); err != nil {
		return genWindowsZones{}, err
	}
	resolve := func(tok string) (string, bool) {
		if canonicalZones[tok] {
			return tok, true
		}
		if mapped, ok := aliases[tok]; ok && canonicalZones[mapped] {
			return mapped, true
		}
		if tok == "Etc/UTC" || tok == "UTC" {
			return "Etc/UTC", true
		}
		return "", false
	}

	out := genWindowsZones{
		DefaultToIANA:   make(map[string]string),
		TerritoryToIANA: make(map[string]string),
		IANAToWindows:   make(map[string]string),
	}
	entries := raw.Supplemental.WindowsZones.MapTimezones
	// First pass: golden "001" mappings establish defaults for both directions.
	for _, entry := range entries {
		mz := entry.MapZone
		if mz.Other == "" || mz.Territory != "001" {
			continue
		}
		for tok := range strings.FieldsSeq(mz.Type) {
			if canon, ok := resolve(tok); ok {
				if _, exists := out.DefaultToIANA[mz.Other]; !exists {
					out.DefaultToIANA[mz.Other] = canon
				}
				if _, exists := out.IANAToWindows[canon]; !exists {
					out.IANAToWindows[canon] = mz.Other
				}
			}
		}
	}
	// Second pass: territory-specific overrides and reverse mappings for secondary zones.
	for _, entry := range entries {
		mz := entry.MapZone
		if mz.Other == "" || mz.Territory == "" || mz.Territory == "001" {
			continue
		}
		for tok := range strings.FieldsSeq(mz.Type) {
			canon, ok := resolve(tok)
			if !ok {
				continue
			}
			if _, exists := out.DefaultToIANA[mz.Other]; !exists {
				out.DefaultToIANA[mz.Other] = canon
			}
			key := mz.Other + "|" + mz.Territory
			if _, exists := out.TerritoryToIANA[key]; !exists && canon != out.DefaultToIANA[mz.Other] {
				out.TerritoryToIANA[key] = canon
			}
			if _, exists := out.IANAToWindows[canon]; !exists {
				out.IANAToWindows[canon] = mz.Other
			}
		}
	}
	return out, nil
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

// parseLibaddressinput parses internal/gen/data/libaddressinput.json.
func parseLibaddressinput(dataDir string) (map[string]rawAddressEntry, error) {
	path := filepath.Join(dataDir, "libaddressinput.json")
	var out map[string]rawAddressEntry
	if err := readJSONFile(path, &out); err != nil {
		return nil, err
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
	b, err := os.ReadFile(measPath)
	if err != nil {
		return out, fmt.Errorf("read %s: %w", measPath, err)
	}
	var rawMeas struct {
		Supplemental struct {
			MeasurementData struct {
				MeasurementSystem map[string]string `json:"measurementSystem"`
				Temperature       map[string]string `json:"measurementSystem-category-temperature"`
				PaperSize         map[string]string `json:"paperSize"`
			} `json:"measurementData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(b, &rawMeas); err != nil {
		return out, fmt.Errorf("parse %s: %w", measPath, err)
	}
	out.Measurement = rawMeas.Supplemental.MeasurementData.MeasurementSystem
	out.Temperature = rawMeas.Supplemental.MeasurementData.Temperature
	out.PaperSize = rawMeas.Supplemental.MeasurementData.PaperSize

	// 2. cldr_week_data.json
	weekPath := filepath.Join(dataDir, "cldr_week_data.json")
	b, err = os.ReadFile(weekPath)
	if err != nil {
		return out, fmt.Errorf("read %s: %w", weekPath, err)
	}
	var rawWeek struct {
		Supplemental struct {
			WeekData struct {
				FirstDay     map[string]string `json:"firstDay"`
				WeekendStart map[string]string `json:"weekendStart"`
				WeekendEnd   map[string]string `json:"weekendEnd"`
			} `json:"weekData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(b, &rawWeek); err != nil {
		return out, fmt.Errorf("parse %s: %w", weekPath, err)
	}
	out.FirstDay = rawWeek.Supplemental.WeekData.FirstDay
	out.WeekendStart = rawWeek.Supplemental.WeekData.WeekendStart
	out.WeekendEnd = rawWeek.Supplemental.WeekData.WeekendEnd

	// 3. cldr_time_data.json
	timePath := filepath.Join(dataDir, "cldr_time_data.json")
	b, err = os.ReadFile(timePath)
	if err != nil {
		return out, fmt.Errorf("read %s: %w", timePath, err)
	}
	var rawTime struct {
		Supplemental struct {
			TimeData map[string]struct {
				Preferred string `json:"_preferred"`
			} `json:"timeData"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(b, &rawTime); err != nil {
		return out, fmt.Errorf("parse %s: %w", timePath, err)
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

type emergencyInfo struct {
	Numbers []string
	Pattern string
}

func parseLibphonenumberEmergency(dataDir string) (map[string]emergencyInfo, error) {
	path := filepath.Join(dataDir, "libphonenumber_short_numbers.xml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Territories struct {
			List []struct {
				ID        string `xml:"id,attr"`
				Emergency *struct {
					PossibleLengths struct {
						National string `xml:"national,attr"`
					} `xml:"possibleLengths"`
					ExampleNumber string `xml:"exampleNumber"`
					Pattern       string `xml:"nationalNumberPattern"`
				} `xml:"emergency"`
			} `xml:"territory"`
		} `xml:"territories"`
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	out := make(map[string]emergencyInfo, len(raw.Territories.List))
	for _, t := range raw.Territories.List {
		if t.ID == "" || t.Emergency == nil {
			continue
		}
		pat := stripAllWhitespace(t.Emergency.Pattern)
		if pat == "" {
			continue
		}
		re, err := regexp.Compile("^(?:" + pat + ")$")
		if err != nil {
			return nil, fmt.Errorf("compile emergency regex for %s (%q): %w", t.ID, pat, err)
		}
		lengths := parsePossibleLengths(t.Emergency.PossibleLengths.National)
		var nums []string
		for _, l := range lengths {
			if l < 1 || l > 4 {
				continue
			}
			limit := 1
			for range l {
				limit *= 10
			}
			var matches []string
			for v := 0; v < limit; v++ {
				cand := fmt.Sprintf("%0*d", l, v)
				if re.MatchString(cand) {
					matches = append(matches, cand)
				}
			}
			if len(matches) <= 25 {
				nums = append(nums, matches...)
			}
		}
		ex := strings.TrimSpace(t.Emergency.ExampleNumber)
		if ex != "" && !slices.Contains(nums, ex) {
			nums = append(nums, ex)
		}
		slices.Sort(nums)
		out[t.ID] = emergencyInfo{
			Numbers: nums,
			Pattern: pat,
		}
	}
	return out, nil
}

func stripAllWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func parsePossibleLengths(spec string) []int {
	var out []int
	for part := range strings.SplitSeq(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
			inner := part[1 : len(part)-1]
			if bounds := strings.SplitN(inner, "-", 2); len(bounds) == 2 {
				lo, err1 := strconv.Atoi(bounds[0])
				hi, err2 := strconv.Atoi(bounds[1])
				if err1 == nil && err2 == nil && lo <= hi && uint(hi)-uint(lo) <= 1000 {
					for l := lo; ; l++ {
						out = append(out, l)
						if l == hi {
							break
						}
					}
				}
			}
			continue
		}
		if v, err := strconv.Atoi(part); err == nil {
			out = append(out, v)
		}
	}
	return out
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

type genPhoneFormat struct {
	Pattern            string
	Format             string
	IntlFormat         string
	LeadingDigits      string
	NationalPrefixRule string
}

type genPhoneTypes struct {
	FixedLine      string
	Mobile         string
	TollFree       string
	PremiumRate    string
	SharedCost     string
	VoIP           string
	PersonalNumber string
	Pager          string
	UAN            string
	Voicemail      string
}

type genPhone struct {
	SpecificPattern             string
	Country                     string
	CallingCode                 string
	MainCountry                 bool
	InternationalPrefix         string
	NationalPrefix              string
	NationalPrefixForParsing    string
	NationalPrefixTransformRule string
	NationalPrefixRule          string
	LeadingDigits               string
	NationalPattern             string
	NationalLengths             []int
	ExampleNumber               string
	Types                       genPhoneTypes
	Formats                     []genPhoneFormat
}

func parseLibphonenumberMetadata(dataDir string, validAlpha2 map[string]bool) ([]genPhone, error) {
	path := filepath.Join(dataDir, "libphonenumber_phone_metadata.xml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	type phoneDesc struct {
		PossibleLengths struct {
			National string `xml:"national,attr"`
		} `xml:"possibleLengths"`
		ExampleNumber         string `xml:"exampleNumber"`
		NationalNumberPattern string `xml:"nationalNumberPattern"`
	}
	type rawNumFormat struct {
		Pattern            string   `xml:"pattern,attr"`
		NationalPrefixRule string   `xml:"nationalPrefixFormattingRule,attr"`
		LeadingDigits      []string `xml:"leadingDigits"`
		Format             string   `xml:"format"`
		IntlFormat         string   `xml:"intlFormat"`
	}
	var raw struct {
		Territories struct {
			List []struct {
				ID                           string `xml:"id,attr"`
				CountryCode                  string `xml:"countryCode,attr"`
				MainCountryForCode           string `xml:"mainCountryForCode,attr"`
				InternationalPrefix          string `xml:"internationalPrefix,attr"`
				PreferredInternationalPrefix string `xml:"preferredInternationalPrefix,attr"`
				NationalPrefix               string `xml:"nationalPrefix,attr"`
				NationalPrefixForParsing     string `xml:"nationalPrefixForParsing,attr"`
				NationalPrefixTransformRule  string `xml:"nationalPrefixTransformRule,attr"`
				NationalPrefixRule           string `xml:"nationalPrefixFormattingRule,attr"`
				LeadingDigits                string `xml:"leadingDigits,attr"`
				AvailableFormats             struct {
					Formats []rawNumFormat `xml:"numberFormat"`
				} `xml:"availableFormats"`
				GeneralDesc    phoneDesc `xml:"generalDesc"`
				FixedLine      phoneDesc `xml:"fixedLine"`
				Mobile         phoneDesc `xml:"mobile"`
				TollFree       phoneDesc `xml:"tollFree"`
				PremiumRate    phoneDesc `xml:"premiumRate"`
				SharedCost     phoneDesc `xml:"sharedCost"`
				PersonalNumber phoneDesc `xml:"personalNumber"`
				VoIP           phoneDesc `xml:"voip"`
				Pager          phoneDesc `xml:"pager"`
				UAN            phoneDesc `xml:"uan"`
				Voicemail      phoneDesc `xml:"voicemail"`
			} `xml:"territory"`
		} `xml:"territories"`
	}
	if err := xml.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	stripWS := func(s string) string {
		var sb strings.Builder
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
				sb.WriteByte(c)
			}
		}
		return sb.String()
	}
	isDigits := func(s string) bool {
		if s == "" {
			return false
		}
		for i := 0; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				return false
			}
		}
		return true
	}

	out := make([]genPhone, 0, len(raw.Territories.List))
	for _, t := range raw.Territories.List {
		if len(t.ID) != 2 || !validAlpha2[t.ID] || t.CountryCode == "" {
			continue
		}
		idd := strings.ReplaceAll(strings.TrimSpace(t.PreferredInternationalPrefix), "~", "")
		if !isDigits(idd) {
			rawIDD := strings.ReplaceAll(strings.TrimSpace(t.InternationalPrefix), "~", "")
			switch {
			case isDigits(rawIDD):
				idd = rawIDD
			case strings.HasPrefix(rawIDD, "00"):
				idd = "00"
			case rawIDD != "":
				idd = ""
				if re, err := regexp.Compile("^(?:" + rawIDD + ")$"); err == nil {
					for _, cand := range []string{"00", "001", "002", "011"} {
						if re.MatchString(cand) {
							idd = cand
							break
						}
					}
				}
			default:
				idd = ""
			}
		}

		lenSet := make(map[int]bool)
		descs := []phoneDesc{
			t.GeneralDesc, t.FixedLine, t.Mobile, t.TollFree, t.PremiumRate,
			t.SharedCost, t.PersonalNumber, t.VoIP, t.Pager, t.UAN, t.Voicemail,
		}
		for _, d := range descs {
			for _, l := range parsePossibleLengths(d.PossibleLengths.National) {
				if l > 0 {
					lenSet[l] = true
				}
			}
		}
		var patterns []string
		for _, d := range descs[1:] {
			if pattern := stripWS(d.NationalNumberPattern); pattern != "" && !slices.Contains(patterns, pattern) {
				patterns = append(patterns, pattern)
			}
		}
		lengths := make([]int, 0, len(lenSet))
		for l := range lenSet {
			lengths = append(lengths, l)
		}
		slices.Sort(lengths)

		example := stripWS(t.Mobile.ExampleNumber)
		if example == "" {
			example = stripWS(t.FixedLine.ExampleNumber)
		}

		var formats []genPhoneFormat
		for _, nf := range t.AvailableFormats.Formats {
			ld := ""
			if len(nf.LeadingDigits) > 0 {
				ld = stripWS(nf.LeadingDigits[len(nf.LeadingDigits)-1])
			}
			npRule := strings.TrimSpace(nf.NationalPrefixRule)
			if npRule == "" {
				npRule = strings.TrimSpace(t.NationalPrefixRule)
			}
			formats = append(formats, genPhoneFormat{
				Pattern:            stripWS(nf.Pattern),
				Format:             strings.TrimSpace(nf.Format),
				IntlFormat:         strings.TrimSpace(nf.IntlFormat),
				LeadingDigits:      ld,
				NationalPrefixRule: npRule,
			})
		}

		out = append(out, genPhone{
			SpecificPattern:             strings.Join(patterns, "|"),
			Country:                     t.ID,
			CallingCode:                 t.CountryCode,
			MainCountry:                 t.MainCountryForCode == "true",
			InternationalPrefix:         idd,
			NationalPrefix:              strings.TrimSpace(t.NationalPrefix),
			NationalPrefixForParsing:    stripWS(t.NationalPrefixForParsing),
			NationalPrefixTransformRule: strings.TrimSpace(t.NationalPrefixTransformRule),
			NationalPrefixRule:          strings.TrimSpace(t.NationalPrefixRule),
			LeadingDigits:               stripWS(t.LeadingDigits),
			NationalPattern:             stripWS(t.GeneralDesc.NationalNumberPattern),
			NationalLengths:             lengths,
			ExampleNumber:               example,
			Types: genPhoneTypes{
				FixedLine:      stripWS(t.FixedLine.NationalNumberPattern),
				Mobile:         stripWS(t.Mobile.NationalNumberPattern),
				TollFree:       stripWS(t.TollFree.NationalNumberPattern),
				PremiumRate:    stripWS(t.PremiumRate.NationalNumberPattern),
				SharedCost:     stripWS(t.SharedCost.NationalNumberPattern),
				VoIP:           stripWS(t.VoIP.NationalNumberPattern),
				PersonalNumber: stripWS(t.PersonalNumber.NationalNumberPattern),
				Pager:          stripWS(t.Pager.NationalNumberPattern),
				UAN:            stripWS(t.UAN.NationalNumberPattern),
				Voicemail:      stripWS(t.Voicemail.NationalNumberPattern),
			},
			Formats: formats,
		})
	}
	slices.SortFunc(out, func(a, b genPhone) int {
		return strings.Compare(a.Country, b.Country)
	})
	return out, nil
}
