package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func main() {
	if err := runCLI(flag.CommandLine, os.Args[1:], &http.Client{Timeout: 30 * time.Second}); err != nil {
		log.Fatal(err)
	}
}

func runCLI(flags *flag.FlagSet, args []string, client *http.Client) error {
	notices := flags.Bool("check-holiday-notices", false, "report new official holiday schedules without modifying snapshots")
	refresh := flags.Bool("fetch-holidays", false, "refresh BR, ES, FR, GB, JP, SG and US holiday snapshots")
	fetch := flags.Bool("fetch", false, "download fresh upstream ISO, CLDR, and IANA snapshots into internal/gen/data")
	fetchNames := flags.Bool("fetch-names", false, "download CLDR localized currency, language, script, timezone city, and endonym snapshots into internal/gen/data")
	fetchAddress := flags.Bool("fetch-address", false, "download Google libaddressinput snapshot (including lfmt and subdivision zip prefixes) into internal/gen/data")
	verify := flags.Bool("verify", false, "verify internal/gen/data snapshots against MANIFEST.json before generating")
	writeMan := flags.Bool("write-manifest", false, "regenerate internal/gen/data/MANIFEST.json from current local snapshots")
	isoCodesRef := flags.String("iso-codes-ref", defaultISOCodesRef, "git tag or ref for salsa.debian.org/iso-codes-team/iso-codes")
	cldrRef := flags.String("cldr-ref", defaultCLDRRef, "git tag or ref for github.com/unicode-org/cldr-json")
	libphoneRef := flags.String("libphonenumber-ref", defaultLibphonenumberRef, "git tag or ref for github.com/google/libphonenumber")
	tzRef := flags.String("tz-ref", defaultTZRef, "git tag or ref for github.com/eggert/tz")
	rootDir := flags.String("root", ".", "repository root directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := recoverRefresh(*rootDir); err != nil {
		return fmt.Errorf("recover interrupted refresh: %w", err)
	}
	if *notices {
		return checkHolidayNotices(client, time.Now().UTC().Year(), os.Stdout)
	}

	outputRoot := *rootDir
	if *fetch || *fetchNames || *fetchAddress || *refresh || *writeMan {
		staged, err := stageRefresh(*rootDir)
		if err != nil {
			return fmt.Errorf("stage refresh: %w", err)
		}
		defer os.RemoveAll(staged)
		outputRoot = staged
	}
	dataDir := snapshotDir(outputRoot)

	if *fetch {
		var err error
		*isoCodesRef, *cldrRef, *libphoneRef, *tzRef, err = resolveUpstreamRefs(
			client, *isoCodesRef, *cldrRef, *libphoneRef, *tzRef)
		if err != nil {
			return fmt.Errorf("resolve upstream refs failed: %w", err)
		}
	} else if *fetchNames {
		resolved, err := resolveCLDRRef(client, *cldrRef)
		if err != nil {
			return fmt.Errorf("resolve CLDR ref failed: %w", err)
		}
		*cldrRef = resolved
	}
	addressFetchedAt := ""
	if *refresh {
		if err := verifyManifest(dataDir); err != nil {
			return err
		}
		if err := fetchCalendars(dataDir, client); err != nil {
			return err
		}
		*writeMan = true
	}
	if *fetch {
		if err := fetchUpstreamSnapshots(dataDir, *isoCodesRef, *cldrRef, *libphoneRef, *tzRef, client); err != nil {
			return fmt.Errorf("fetch failed: %w", err)
		}
	}
	if *fetchNames && !*fetch {
		if err := fetchCurrencyNames(dataDir, *cldrRef, client); err != nil {
			return fmt.Errorf("fetch-names currencies failed: %w", err)
		}
		if err := fetchLanguageNames(dataDir, *cldrRef, client); err != nil {
			return fmt.Errorf("fetch-names languages failed: %w", err)
		}
		if err := fetchScriptNames(dataDir, *cldrRef, client); err != nil {
			return fmt.Errorf("fetch-names scripts failed: %w", err)
		}
		if err := fetchEndonyms(dataDir, *cldrRef, client); err != nil {
			return fmt.Errorf("fetch-names endonyms failed: %w", err)
		}
		if err := fetchTimezoneCities(dataDir, *cldrRef, client); err != nil {
			return fmt.Errorf("fetch-names timezone cities failed: %w", err)
		}
		*writeMan = true
	}
	if *fetchAddress && !*fetch {
		if err := fetchAddressFormats(dataDir, client); err != nil {
			return fmt.Errorf("fetch-address failed: %w", err)
		}
		addressFetchedAt = time.Now().UTC().Format(time.RFC3339)
		*writeMan = true
	}
	if *writeMan && !*fetch {
		namesRef := ""
		if *fetchNames {
			namesRef = *cldrRef
		}
		if err := updateManifest(dataDir, namesRef, addressFetchedAt); err != nil {
			return fmt.Errorf("write-manifest failed: %w", err)
		}
	}
	if *verify {
		if err := verifyManifest(dataDir); err != nil {
			return fmt.Errorf("verify failed: %w", err)
		}
	}

	if err := runGenerator(outputRoot, dataDir); err != nil {
		return fmt.Errorf("generate failed: %w", err)
	}
	if outputRoot != *rootDir {
		if err := publishRefresh(*rootDir, outputRoot); err != nil {
			return fmt.Errorf("publish refresh: %w", err)
		}
	}
	fmt.Println("choros: code generation complete")
	return nil
}

func runGenerator(rootDir, dataDir string) error {
	zones, coords, err := parseZone1970(dataDir)
	if err != nil {
		return err
	}
	// Supplements run after parseZone1970 derives country coordinates from zone order.
	if err := applyZoneCountrySupplements(zones); err != nil {
		return err
	}
	cldr, err := parseCLDR(dataDir)
	if err != nil {
		return err
	}

	regionNames := make(map[string]string, len(m49Regions))
	for _, r := range m49Regions {
		regionNames[r.Code] = r.Name
	}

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
	if err := emitCurrencies(filepath.Join(rootDir, "currency", "data_gen.go"), currencies, histCur); err != nil {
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
	addEnglishGroupNames(locNames.Groups)
	parentLocales, err := parseCLDRParentLocales(dataDir, supportedNameLocales)
	if err != nil {
		return err
	}
	if err := emitNames(filepath.Join(rootDir, "names", "data_gen.go"), supportedNameLocales, locNames, parentLocales, aliases); err != nil {
		return err
	}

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

	// 12. Structured Postal Address Metadata (Google libaddressinput)
	validSubCodes := make(map[string]bool, len(subs))
	for _, s := range subs {
		validSubCodes[s.Code] = true
	}
	splitTilde := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, "~")
	}
	at := func(list []string, idx int) string {
		if idx < len(list) {
			return list[idx]
		}
		return ""
	}
	zz := rawAddresses["ZZ"]
	if zz.Format == "" {
		zz.Format = "%N%n%O%n%A%n%C"
	}
	if zz.Require == "" {
		zz.Require = "AC"
	}
	if zz.Upper == "" {
		zz.Upper = "C"
	}
	if zz.ZipNameType == "" {
		zz.ZipNameType = "postal"
	}
	if zz.StateNameType == "" {
		zz.StateNameType = "province"
	}
	if zz.LocalityNameType == "" {
		zz.LocalityNameType = "city"
	}
	if zz.SublocalityNameType == "" {
		zz.SublocalityNameType = "suburb"
	}
	splitFields := func(s string) []string {
		if s == "" {
			return nil
		}
		out := make([]string, 0, len(s))
		for i := 0; i < len(s); i++ {
			out = append(out, s[i:i+1])
		}
		return out
	}
	addrItems := make([]genAddress, 0, len(countries))
	for _, c := range countries {
		raw := rawAddresses[c.Alpha2]
		tmpl := raw.Format
		if tmpl == "" {
			tmpl = zz.Format
		}
		req := raw.Require
		if req == "" {
			req = zz.Require
		}
		up := raw.Upper
		if up == "" {
			up = zz.Upper
		}
		zipType := raw.ZipNameType
		if zipType == "" && raw.Zip != "" {
			zipType = zz.ZipNameType
		}
		stateType := raw.StateNameType
		if stateType == "" && strings.Contains(tmpl, "%S") {
			stateType = zz.StateNameType
		}
		locType := raw.LocalityNameType
		if locType == "" && strings.Contains(tmpl, "%C") {
			locType = zz.LocalityNameType
		}
		sublocType := raw.SublocalityNameType
		if sublocType == "" && strings.Contains(tmpl, "%D") {
			sublocType = zz.SublocalityNameType
		}
		zipEx := raw.ZipEx
		if first, _, ok := strings.Cut(zipEx, ","); ok {
			zipEx = first
		}
		latinTmpl := raw.LocalFormat
		if latinTmpl == tmpl {
			latinTmpl = ""
		}
		var addrSubs []genAddressSubdivision
		if raw.SubKeys != "" {
			subKeys := splitTilde(raw.SubKeys)
			subNames := splitTilde(raw.SubNames)
			subLNames := splitTilde(raw.SubLNames)
			subISOIDs := splitTilde(raw.SubISOIDs)
			subZips := splitTilde(raw.SubZips)
			subZipExs := splitTilde(raw.SubZipExs)
			addrSubs = make([]genAddressSubdivision, 0, len(subKeys))
			for i, key := range subKeys {
				code := ""
				if isoID := at(subISOIDs, i); isoID != "" {
					if cand := c.Alpha2 + "-" + isoID; validSubCodes[cand] {
						code = cand
					}
				}
				if code == "" {
					if cand := c.Alpha2 + "-" + key; validSubCodes[cand] {
						code = cand
					}
				}
				subZipEx := at(subZipExs, i)
				if first, _, ok := strings.Cut(subZipEx, ","); ok {
					subZipEx = first
				}
				addrSubs = append(addrSubs, genAddressSubdivision{
					Key:               key,
					Code:              code,
					Name:              at(subNames, i),
					LatinName:         at(subLNames, i),
					PostalCodePattern: at(subZips, i),
					PostalCodeExample: subZipEx,
				})
			}
		}
		addrItems = append(addrItems, genAddress{
			Country:           c.Alpha2,
			Template:          tmpl,
			LatinTemplate:     latinTmpl,
			Required:          splitFields(req),
			Uppercase:         splitFields(up),
			PostalCodePattern: raw.Zip,
			PostalCodeExample: zipEx,
			PostalCodeType:    zipType,
			StateType:         stateType,
			LocalityType:      locType,
			SublocalityType:   sublocType,
			Subdivisions:      addrSubs,
		})
	}
	if err := emitAddress(filepath.Join(rootDir, "address", "data_gen.go"), addrItems); err != nil {
		return err
	}

	// 13. Phone Dialing & E.164 Metadata (Google libphonenumber)
	phoneItems, err := parseLibphonenumberMetadata(dataDir, seenAlpha2)
	if err != nil {
		return err
	}
	if err := emitPhone(filepath.Join(rootDir, "phone", "data_gen.go"), phoneItems); err != nil {
		return err
	}

	return emitHolidays(rootDir, dataDir)
}

func resolveByLocale[V any](prefLang, alpha2 string, table map[string]V, rawParents map[string]string, fallbackKey string) V {
	if prefLang == "" {
		return table[fallbackKey]
	}
	tag := prefLang + "-" + alpha2
	if v, ok := table[tag]; ok {
		return v
	}
	cur := rawParents[tag]
	for steps := 0; steps < 5 && cur != "" && cur != "und" && cur != "root"; steps++ {
		if v, ok := table[cur]; ok {
			return v
		}
		cur = rawParents[cur]
	}
	if prefLang == "zh" && (alpha2 == "TW" || alpha2 == "HK" || alpha2 == "MO") {
		if v, ok := table["zh-Hant-"+alpha2]; ok {
			return v
		}
		if v, ok := table["zh-Hant"]; ok {
			return v
		}
	}
	if v, ok := table[prefLang]; ok {
		return v
	}
	return table[fallbackKey]
}

func cldrFallback(m map[string]string, alpha2, def string) string {
	if v, ok := m[alpha2]; ok && v != "" {
		return v
	}
	if v, ok := m["001"]; ok && v != "" {
		return v
	}
	return def
}

func cldrWeekday(s string) string {
	switch strings.ToLower(s) {
	case "sun":
		return "time.Sunday"
	case "mon":
		return "time.Monday"
	case "tue":
		return "time.Tuesday"
	case "wed":
		return "time.Wednesday"
	case "thu":
		return "time.Thursday"
	case "fri":
		return "time.Friday"
	case "sat":
		return "time.Saturday"
	default:
		return "time.Monday"
	}
}
