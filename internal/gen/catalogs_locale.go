package main

import (
	"cmp"
	"path/filepath"
	"slices"
)

// buildCurrencies builds ISO 4217 currencies.
func (g *generation) buildCurrencies() error {
	cldr := g.cldr
	currencyCountries := g.currencyCountries
	seenAlpha2 := g.seenAlpha2
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 3. ISO 4217 Currencies
	var rawCurs rawISO4217
	if err := readJSONFile(filepath.Join(dataDir, "iso_4217.json"), &rawCurs); err != nil {
		return err
	}
	currencies := make([]genCurrency, 0, len(rawCurs.Items))
	for _, rc := range rawCurs.Items {
		meta, ok := currencyExtras[rc.Alpha3]
		minor := 2
		if d, hasCLDR := cldr.CurrencyDigits[rc.Alpha3]; hasCLDR {
			minor = d
		} else if ok {
			minor = meta.MinorUnits
		}
		cList := currencyCountries[rc.Alpha3]
		slices.Sort(cList)
		currencies = append(currencies, genCurrency{
			Code:       rc.Alpha3,
			Numeric:    rc.Numeric,
			Name:       rc.Name,
			Symbol:     meta.Symbol,
			MinorUnits: minor,
			Countries:  cList,
		})
	}
	slices.SortFunc(currencies, func(a, b genCurrency) int {
		return cmp.Compare(a.Code, b.Code)
	})
	histCur := make(map[string][]genHistoricalCurrency, len(cldr.HistoricalCurrencies))
	for a2, entries := range cldr.HistoricalCurrencies {
		if seenAlpha2[a2] {
			histCur[a2] = entries
		}
	}
	if err := emitCurrencies(filepath.Join(rootDir, "currency", "data_gen.go"), currencies, histCur, cldr.CashIncrements); err != nil {
		return err
	}
	curConsts := make([]constEntry, len(currencies))
	for i, c := range currencies {
		curConsts[i] = constEntry{Ident: c.Code, Value: c.Code, Comment: c.Name}
	}
	if err := emitConstants(
		filepath.Join(rootDir, "currency", "codes_gen.go"),
		"currency", "Code",
		"ISO 4217 currency code constants.",
		curConsts,
	); err != nil {
		return err
	}

	g.currencies = currencies

	return nil
}

// buildLanguagesAndScripts builds ISO 639 languages and ISO 15924 scripts.
func (g *generation) buildLanguagesAndScripts() error {
	langCountries := g.langCountries
	seenAlpha2 := g.seenAlpha2
	cldr := g.cldr
	countries := g.countries
	rootDir := g.rootDir
	dataDir := g.dataDir

	// 4. ISO 639-1/2/3 Languages & ISO 15924 Scripts
	var rawLangs2 rawISO639_2
	if err := readJSONFile(filepath.Join(dataDir, "iso_639-2.json"), &rawLangs2); err != nil {
		return err
	}
	var rawLangs3 rawISO639_3
	if err := readJSONFile(filepath.Join(dataDir, "iso_639-3.json"), &rawLangs3); err != nil {
		return err
	}

	langMap := make(map[string]genLanguage)
	aliases := make(map[string]string)

	for _, l := range rawLangs2.Items {
		code := l.Alpha3
		if l.Alpha2 != "" {
			code = l.Alpha2
			aliases[l.Alpha3] = l.Alpha2
		}
		// Skip ISO 639-2 reserved range placeholders such as "qaa-qtz".
		if len(code) != 2 && len(code) != 3 {
			continue
		}
		if l.Bibliographic != "" && l.Bibliographic != code {
			aliases[l.Bibliographic] = code
		}
		cList := langCountries[code]
		slices.Sort(cList)
		langMap[code] = genLanguage{
			Code:      code,
			Alpha2:    l.Alpha2,
			Alpha3:    l.Alpha3,
			Name:      l.Name,
			Countries: cList,
		}
	}

	for _, l := range rawLangs3.Items {
		code := l.Alpha3
		if l.Alpha2 != "" {
			code = l.Alpha2
			aliases[l.Alpha3] = l.Alpha2
		}
		if len(code) != 2 && len(code) != 3 {
			continue
		}
		if existing, ok := langMap[code]; ok {
			existing.Scope = l.Scope
			existing.Type = l.Type
			langMap[code] = existing
			continue
		}
		cList := langCountries[code]
		slices.Sort(cList)
		langMap[code] = genLanguage{
			Code:      code,
			Alpha2:    l.Alpha2,
			Alpha3:    l.Alpha3,
			Name:      l.Name,
			Scope:     l.Scope,
			Type:      l.Type,
			Countries: cList,
		}
	}

	// The country language index also accepts ISO 639-2/3 aliases.
	if err := emitCountries(filepath.Join(rootDir, "data_gen.go"), countries, m49Regions, aliases); err != nil {
		return err
	}

	langs := make([]genLanguage, 0, len(langMap))
	for _, l := range langMap {
		langs = append(langs, l)
	}
	slices.SortFunc(langs, func(a, b genLanguage) int {
		return cmp.Compare(a.Code, b.Code)
	})

	var rawScripts rawISO15924
	if err := readJSONFile(filepath.Join(dataDir, "iso_15924.json"), &rawScripts); err != nil {
		return err
	}
	scripts := make([]genScript, 0, len(rawScripts.Items))
	for _, s := range rawScripts.Items {
		dir := "LTR"
		if rtlScripts[s.Alpha4] {
			dir = "RTL"
		}
		scripts = append(scripts, genScript{
			Code:      s.Alpha4,
			Numeric:   s.Numeric,
			Name:      s.Name,
			Direction: dir,
		})
	}
	slices.SortFunc(scripts, func(a, b genScript) int {
		return cmp.Compare(a.Code, b.Code)
	})
	likelySubtags, err := parseCLDRLikelySubtags(dataDir)
	if err != nil {
		return err
	}
	spokenByCountry := make(map[string][]genCountryLanguage, len(cldr.CountryLanguageDetails))
	for a2, entries := range cldr.CountryLanguageDetails {
		if seenAlpha2[a2] {
			spokenByCountry[a2] = entries
		}
	}
	if err := emitLocale(filepath.Join(rootDir, "locale", "data_gen.go"), langs, aliases, scripts, likelySubtags, spokenByCountry); err != nil {
		return err
	}
	scriptConsts := make([]constEntry, len(scripts))
	for i, s := range scripts {
		scriptConsts[i] = constEntry{Ident: "Script" + s.Code, Value: s.Code, Comment: s.Name}
	}
	if err := emitConstants(
		filepath.Join(rootDir, "locale", "codes_gen.go"),
		"locale", "ScriptCode",
		"ISO 15924 script code constants.",
		scriptConsts,
	); err != nil {
		return err
	}

	g.langs = langs
	g.scripts = scripts
	g.aliases = aliases

	return nil
}

// buildNames builds localized CLDR names for each supported locale.
func (g *generation) buildNames() error {
	dataDir := g.dataDir
	seenAlpha2 := g.seenAlpha2
	currencies := g.currencies
	langs := g.langs
	scripts := g.scripts
	canonicalZones := g.canonicalZones
	aliases := g.aliases
	rootDir := g.rootDir

	// 7. Localized Country, Region, Group, Currency & Language Names (CLDR + parentLocales)
	validRegions := make(map[string]bool, len(m49Regions))
	for _, r := range m49Regions {
		validRegions[r.Code] = true
	}
	validCurrencies := make(map[string]bool, len(currencies))
	for _, c := range currencies {
		validCurrencies[c.Code] = true
	}
	validLanguages := make(map[string]bool, len(langs))
	for _, l := range langs {
		validLanguages[l.Code] = true
	}
	validScripts := make(map[string]bool, len(scripts))
	for _, s := range scripts {
		validScripts[s.Code] = true
	}
	locNames, err := parseCLDRNames(dataDir, supportedNameLocales, seenAlpha2, validRegions, validCurrencies, validLanguages, validScripts, canonicalZones)
	if err != nil {
		return err
	}
	if err := addWikidataGroupNames(dataDir, supportedNameLocales, locNames.Groups); err != nil {
		return err
	}
	addEnglishGroupNames(locNames.Groups)
	parentLocales, err := parseCLDRParentLocales(dataDir, supportedNameLocales)
	if err != nil {
		return err
	}
	if err := emitNames(filepath.Join(rootDir, "internal", "namedata", "data_gen.go"), supportedNameLocales, locNames, parentLocales, aliases); err != nil {
		return err
	}
	if err := emitSearch(filepath.Join(rootDir, "search", "data_gen.go"), curatedGroups, locNames.Groups); err != nil {
		return err
	}

	return nil
}

// buildPreferences builds regional preferences from CLDR and libaddressinput data.
func (g *generation) buildPreferences() error {
	dataDir := g.dataDir
	cldr := g.cldr
	countries := g.countries
	rootDir := g.rootDir

	// 8. Regional Preferences (CLDR measurementData, weekData, timeData, dateFormats, numberFormats, calendarPreferenceData, territoryInfo + libaddressinput postal regexes)
	cldrPrefs, err := parseCLDRPreferences(dataDir)
	if err != nil {
		return err
	}
	dateFormats, err := parseCLDRDateFormats(dataDir)
	if err != nil {
		return err
	}
	numberFormats, err := parseCLDRNumberFormats(dataDir)
	if err != nil {
		return err
	}
	calPrefs, err := parseCLDRCalendarPreferences(dataDir)
	if err != nil {
		return err
	}
	rawAddresses, err := parseLibaddressinput(dataDir)
	if err != nil {
		return err
	}
	// Parsed here so a libaddressinput error is reported in the preferences step, as before.
	g.rawAddresses = rawAddresses
	rawParents, err := parseRawCLDRParentLocales(dataDir)
	if err != nil {
		return err
	}
	prefs := make([]genPreferences, 0, len(countries))
	for _, c := range countries {
		prefLang := cldr.PreferredLanguage[c.Alpha2]
		if prefLang == "" && len(c.Languages) > 0 {
			prefLang = c.Languages[0]
		}
		meas := cldrFallback(cldrPrefs.Measurement, c.Alpha2, "metric")
		tempRaw := cldrFallback(cldrPrefs.Temperature, c.Alpha2, meas)
		tempUnit := "celsius"
		if tempRaw == "US" {
			tempUnit = "fahrenheit"
		}
		paper := cldrFallback(cldrPrefs.PaperSize, c.Alpha2, "A4")
		hcRaw := cldrFallback(cldrPrefs.HourCycle, c.Alpha2, "H")
		hc := "24h"
		if hcRaw == "h" || hcRaw == "K" {
			hc = "12h"
		}
		dateFmt := resolveByLocale(prefLang, c.Alpha2, dateFormats, rawParents, "en-001")
		numFmt := resolveByLocale(prefLang, c.Alpha2, numberFormats, rawParents, "en")
		numSys := numFmt.System
		if numSys == "" {
			numSys = "latn"
		}
		cal := cldrFallback(calPrefs, c.Alpha2, "gregorian")
		prefs = append(prefs, genPreferences{
			Country:           c.Alpha2,
			PreferredLanguage: prefLang,
			Measurement:       meas,
			Temperature:       tempUnit,
			PaperSize:         paper,
			CurrencyPattern:   numFmt.CurrencyPattern,
			DecimalSeparator:  numFmt.Decimal,
			GroupSeparator:    numFmt.Group,
			HourCycle:         hc,
			DateOrder:         deriveDateOrder(dateFmt),
			DateFormat:        dateFmt,
			Calendar:          cal,
			NumberingSystem:   numSys,
			FirstDayOfWeek:    cldrWeekday(cldrFallback(cldrPrefs.FirstDay, c.Alpha2, "mon")),
			WeekendStart:      cldrWeekday(cldrFallback(cldrPrefs.WeekendStart, c.Alpha2, "sat")),
			WeekendEnd:        cldrWeekday(cldrFallback(cldrPrefs.WeekendEnd, c.Alpha2, "sun")),
		})
	}
	if err := emitPreferences(filepath.Join(rootDir, "preferences", "data_gen.go"), prefs); err != nil {
		return err
	}

	return nil
}

// buildTravel builds travel, electrical and emergency standards.
func (g *generation) buildTravel() error {
	dataDir := g.dataDir
	countries := g.countries
	rootDir := g.rootDir

	// 9. Travel, Electrical & Emergency Standards
	emergencyMap, err := parseLibphonenumberEmergency(dataDir)
	if err != nil {
		return err
	}
	travelItems := make([]genTravel, 0, len(countries))
	for _, c := range countries {
		te, hasTE := travelExtras[c.Alpha2]
		em, hasEM := emergencyMap[c.Alpha2]
		if !hasTE && !hasEM {
			continue
		}
		travelItems = append(travelItems, genTravel{
			Country:          c.Alpha2,
			DrivingSide:      te.DrivingSide,
			Voltage:          te.Voltage,
			Frequency:        te.Frequency,
			PlugTypes:        te.PlugTypes,
			EmergencyNumbers: em.Numbers,
			EmergencyPattern: em.Pattern,
		})
	}
	if err := emitTravel(filepath.Join(rootDir, "travel", "data_gen.go"), travelItems); err != nil {
		return err
	}

	return nil
}
