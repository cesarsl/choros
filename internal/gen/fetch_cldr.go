package main

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
)

var supportedNameLocales = []string{
	"ar", "de", "en", "en-GB", "es", "es-419", "fr",
	"he", "hi", "id", "it", "ja",
	"ko", "ms", "nl", "pl", "pt", "pt-PT", "ru",
	"sv", "ta", "tr", "uk", "vi", "zh", "zh-Hant",
}
var dateFormatLocales = []string{
	"am", "ar", "ar-AE", "ar-DZ", "ar-EG", "ar-IQ", "ar-LB", "ar-MA", "ar-SA", "ar-TN",
	"az", "be", "bg", "bn", "bs", "ca", "cs", "da",
	"de", "de-AT", "de-CH", "el", "en", "en-001", "en-AU", "en-CA", "en-GB", "en-IE", "en-IN", "en-NZ", "en-PH", "en-SG", "en-ZA",
	"es", "es-419", "es-AR", "es-CL", "es-CO", "es-MX", "es-PE", "es-PR", "es-US",
	"et", "fa", "fa-AF", "fi", "fil", "fr", "fr-BE", "fr-CA", "fr-CH",
	"ga", "gu", "he", "hi", "hr", "hu", "hy", "id", "is", "it", "it-CH",
	"ja", "ka", "kk", "km", "kn", "ko", "ky", "lo", "lt", "lv",
	"mk", "ml", "mn", "mr", "ms", "my", "nb", "ne", "nl", "nl-BE", "no",
	"pa", "pl", "ps", "pt", "pt-PT", "ro", "ru", "si", "sk", "sl", "sq", "sr", "sv", "sw",
	"ta", "te", "th", "tk", "tr", "uk", "ur", "uz", "vi",
	"zh", "zh-Hans-SG", "zh-Hant", "zh-Hant-HK", "zh-Hant-TW",
}

func cldrURL(ref, pkg, loc, file string) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/%s/main/%s/%s.json", ref, pkg, loc, file)
}

// fetchCLDR returns what pick extracts from the main.<loc> object of a CLDR file.
func fetchCLDR[T, V any](client *http.Client, url, loc string, pick func(T) (V, error)) (V, error) {
	var raw struct {
		Main map[string]T `json:"main"`
	}
	var none V
	if err := fetchJSON(client, url, &raw); err != nil {
		return none, err
	}
	entry, ok := raw.Main[loc]
	if !ok {
		return none, fmt.Errorf("parse %s: missing main.%s", url, loc)
	}
	v, err := pick(entry)
	if err != nil {
		return none, fmt.Errorf("parse %s: %w", url, err)
	}
	return v, nil
}

// localeWorkers limits simultaneous CLDR downloads.
const localeWorkers = 12

// fetchNameLocales runs fetchCLDR for every supported name locale.
func fetchNameLocales[T, V any](client *http.Client, ref, pkg, file string, pick func(T) (V, error)) (map[string]V, error) {
	return fetchEach(supportedNameLocales, localeWorkers, func(loc string) (V, error) {
		return fetchCLDR(client, cldrURL(ref, pkg, loc, file), loc, pick)
	})
}

// fetchFormatLocales runs fetchCLDR for every format locale and leaves out the
// locales that CLDR does not publish.
func fetchFormatLocales[T, V any](client *http.Client, ref, pkg, file string, pick func(T) (V, error)) (map[string]V, error) {
	found, err := fetchEach(dateFormatLocales, localeWorkers, func(loc string) (*V, error) {
		v, err := fetchCLDR(client, cldrURL(ref, pkg, loc, file), loc, pick)
		if isNotFound(err) {
			return nil, nil
		}
		return &v, err
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]V, len(found))
	for loc, v := range found {
		if v != nil {
			out[loc] = *v
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no CLDR %s files found", file)
	}
	return out, nil
}

type numberSymbols struct {
	Decimal         string `json:"decimal"`
	Group           string `json:"group"`
	System          string `json:"system,omitempty"`
	CurrencyPattern string `json:"currencyPattern"`
}

func fetchNumberFormats(dataDir, cldrRef string, client *http.Client) error {
	type entry struct {
		Numbers struct {
			CurrencyFormats struct {
				Standard string `json:"standard"`
			} `json:"currencyFormats-numberSystem-latn"`
			DefaultSystem string        `json:"defaultNumberingSystem"`
			LatnSymbols   numberSymbols `json:"symbols-numberSystem-latn"`
		} `json:"numbers"`
	}
	formats, err := fetchFormatLocales(client, cldrRef, "cldr-numbers-full", "numbers", func(e entry) (numberSymbols, error) {
		sym := e.Numbers.LatnSymbols
		sym.System = e.Numbers.DefaultSystem
		sym.CurrencyPattern = e.Numbers.CurrencyFormats.Standard
		if sym.Decimal == "" && sym.Group == "" && sym.System == "" {
			return sym, errors.New("missing number format")
		}
		return sym, nil
	})
	if err != nil {
		return err
	}
	dest := filepath.Join(dataDir, "cldr_number_formats.json")
	fmt.Printf("wrote %d CLDR number formats -> %s\n", len(formats), dest)
	return writeJSON(dest, formats)
}
func fetchDateFormats(dataDir, cldrRef string, client *http.Client) error {
	type entry struct {
		Dates struct {
			Calendars struct {
				Gregorian struct {
					DateFormats struct {
						Short string `json:"short"`
					} `json:"dateFormats"`
				} `json:"gregorian"`
			} `json:"calendars"`
		} `json:"dates"`
	}
	formats, err := fetchFormatLocales(client, cldrRef, "cldr-dates-full", "ca-gregorian", func(e entry) (string, error) {
		short := e.Dates.Calendars.Gregorian.DateFormats.Short
		if short == "" {
			return "", errors.New("missing short date format")
		}
		return short, nil
	})
	if err != nil {
		return err
	}
	dest := filepath.Join(dataDir, "cldr_date_formats.json")
	fmt.Printf("wrote %d CLDR date formats -> %s\n", len(formats), dest)
	return writeJSON(dest, formats)
}
func fetchCurrencyNames(dataDir, cldrRef string, client *http.Client) error {
	var rawCurs rawISO4217
	if err := readJSONFile(filepath.Join(dataDir, "iso_4217.json"), &rawCurs); err != nil {
		return err
	}
	valid := make(map[string]bool, len(rawCurs.Items))
	for _, c := range rawCurs.Items {
		valid[c.Alpha3] = true
	}

	type entry struct {
		Numbers struct {
			Currencies map[string]struct {
				DisplayName string `json:"displayName"`
				Symbol      string `json:"symbol"`
			} `json:"currencies"`
		} `json:"numbers"`
	}
	type labels struct{ names, symbols map[string]string }
	byLocale, err := fetchNameLocales(client, cldrRef, "cldr-numbers-full", "currencies", func(e entry) (labels, error) {
		l := labels{make(map[string]string, len(valid)), make(map[string]string)}
		for code, cur := range e.Numbers.Currencies {
			if !valid[code] {
				continue
			}
			if cur.DisplayName != "" {
				l.names[code] = cur.DisplayName
			}
			if cur.Symbol != "" && cur.Symbol != code {
				l.symbols[code] = cur.Symbol
			}
		}
		if len(l.names) == 0 {
			return l, errors.New("no matching currency names")
		}
		if len(l.symbols) == 0 {
			return l, errors.New("no matching currency symbols")
		}
		return l, nil
	})
	if err != nil {
		return err
	}
	names := make(map[string]map[string]string, len(byLocale))
	symbols := make(map[string]map[string]string, len(byLocale))
	for loc, l := range byLocale {
		names[loc], symbols[loc] = l.names, l.symbols
	}
	dest := filepath.Join(dataDir, "cldr_currency_names.json")
	fmt.Printf("wrote %d CLDR currency name locales -> %s\n", len(names), dest)
	if err := writeJSON(dest, names); err != nil {
		return err
	}
	dest = filepath.Join(dataDir, "cldr_currency_symbols.json")
	fmt.Printf("wrote %d CLDR currency symbol locales -> %s\n", len(symbols), dest)
	return writeJSON(dest, symbols)
}

// fetchDisplayNames writes the localeDisplayNames of one kind, such as
// "languages", for the codes in valid.
func fetchDisplayNames(dataDir, cldrRef, kind, filename string, valid map[string]bool, client *http.Client) error {
	names, err := fetchNameLocales(client, cldrRef, "cldr-localenames-full", kind, func(e displayNames) (map[string]string, error) {
		perLoc := make(map[string]string)
		for code, name := range e.Names[kind] {
			if valid[code] && name != "" {
				perLoc[code] = name
			}
		}
		if len(perLoc) == 0 {
			return nil, fmt.Errorf("no matching %s", kind)
		}
		return perLoc, nil
	})
	if err != nil {
		return err
	}
	dest := filepath.Join(dataDir, filename)
	fmt.Printf("wrote CLDR %s for %d locales -> %s\n", kind, len(names), dest)
	return writeJSON(dest, names)
}
func fetchLanguageNames(dataDir, cldrRef string, client *http.Client) error {
	var rawLangs2 rawISO639_2
	if err := readJSONFile(filepath.Join(dataDir, "iso_639-2.json"), &rawLangs2); err != nil {
		return err
	}
	var rawLangs3 rawISO639_3
	if err := readJSONFile(filepath.Join(dataDir, "iso_639-3.json"), &rawLangs3); err != nil {
		return err
	}
	valid := make(map[string]bool, len(rawLangs2.Items)+len(rawLangs3.Items))
	for _, l := range rawLangs2.Items {
		if l.Alpha2 != "" {
			valid[l.Alpha2] = true
		} else {
			valid[l.Alpha3] = true
		}
	}
	for _, l := range rawLangs3.Items {
		if l.Alpha2 != "" {
			valid[l.Alpha2] = true
		} else {
			valid[l.Alpha3] = true
		}
	}

	return fetchDisplayNames(dataDir, cldrRef, "languages", "cldr_language_names.json", valid, client)
}
func fetchScriptNames(dataDir, cldrRef string, client *http.Client) error {
	var rawScripts rawISO15924
	if err := readJSONFile(filepath.Join(dataDir, "iso_15924.json"), &rawScripts); err != nil {
		return err
	}
	valid := make(map[string]bool, len(rawScripts.Items))
	for _, s := range rawScripts.Items {
		valid[s.Alpha4] = true
	}

	return fetchDisplayNames(dataDir, cldrRef, "scripts", "cldr_script_names.json", valid, client)
}

type rawEndonyms struct {
	Countries map[string]string `json:"countries"`
	Languages map[string]string `json:"languages"`
}

// displayNames maps a kind, such as "territories", to its localized names.
type displayNames struct {
	Names map[string]map[string]string `json:"localeDisplayNames"`
}

// CLDR publishes only a subset of the ISO language catalog. Missing
// optional locales can fall back to English, but failed downloads cannot.
func fetchEndonymNames(client *http.Client, cldrRef, loc, kind string) (map[string]string, error) {
	url := cldrURL(cldrRef, "cldr-localenames-full", loc, kind)
	names, err := fetchCLDR(client, url, loc, func(e displayNames) (map[string]string, error) {
		if len(e.Names[kind]) == 0 {
			return nil, fmt.Errorf("missing main.%s.localeDisplayNames.%s", loc, kind)
		}
		return e.Names[kind], nil
	})
	if isNotFound(err) && !slices.Contains(supportedNameLocales, loc) {
		return nil, nil
	}
	return names, err
}
func fetchEndonyms(dataDir, cldrRef string, client *http.Client) error {
	cldr, err := parseCLDR(dataDir)
	if err != nil {
		return err
	}
	var rawCountries rawISO3166_1
	if err := readJSONFile(filepath.Join(dataDir, "iso_3166-1.json"), &rawCountries); err != nil {
		return err
	}
	var rawLangs2 rawISO639_2
	if err := readJSONFile(filepath.Join(dataDir, "iso_639-2.json"), &rawLangs2); err != nil {
		return err
	}

	// Map each country to the CLDR locale used for its native endonym.
	countryToLocale := make(map[string]string, len(rawCountries.Items)+len(userAssignedCountries))
	allCountries := make([]string, 0, len(rawCountries.Items)+len(userAssignedCountries))
	for _, rc := range rawCountries.Items {
		allCountries = append(allCountries, rc.Alpha2)
	}
	for _, ua := range userAssignedCountries {
		allCountries = append(allCountries, ua.Alpha2)
	}
	neededLocales := map[string]bool{}
	for _, a2 := range allCountries {
		pref := cldr.PreferredLanguage[a2]
		if pref == "" && len(cldr.CountryLanguages[a2]) > 0 {
			pref = cldr.CountryLanguages[a2][0]
		}
		if pref == "" && len(countryExtras[a2].Languages) > 0 {
			pref = countryExtras[a2].Languages[0]
		}
		if pref == "" {
			pref = "en"
		}
		loc := pref
		if pref == "zh" && (a2 == "TW" || a2 == "HK" || a2 == "MO") {
			loc = "zh-Hant"
		} else if pref == "pt" && a2 == "PT" {
			loc = "pt-PT"
		}
		countryToLocale[a2] = loc
		neededLocales[loc] = true
	}

	// Also fetch self-names for all ISO 639-1 languages and supported locales.
	langCandidates := map[string]bool{}
	for _, l := range rawLangs2.Items {
		if l.Alpha2 != "" {
			langCandidates[l.Alpha2] = true
			neededLocales[l.Alpha2] = true
		}
	}
	for _, loc := range supportedNameLocales {
		neededLocales[loc] = true
	}
	for loc := range neededLocales {
		if !strings.Contains(loc, "-") {
			langCandidates[loc] = true
		}
	}

	// Fetch territories.json and languages.json concurrently for each needed locale.
	type localeNames struct{ territories, languages map[string]string }
	byLoc, err := fetchEach(sortedMapKeys(neededLocales), localeWorkers, func(loc string) (names localeNames, err error) {
		if names.territories, err = fetchEndonymNames(client, cldrRef, loc, "territories"); err != nil {
			return names, err
		}
		names.languages, err = fetchEndonymNames(client, cldrRef, loc, "languages")
		return names, err
	})
	if err != nil {
		return err
	}

	out := rawEndonyms{
		Countries: make(map[string]string, len(allCountries)),
		Languages: make(map[string]string, len(langCandidates)),
	}
	for _, a2 := range allCountries {
		loc := countryToLocale[a2]
		if name := byLoc[loc].territories[a2]; name != "" && name != a2 {
			out.Countries[a2] = name
		} else if name := byLoc["en"].territories[a2]; name != "" {
			out.Countries[a2] = name
		}
	}
	for code := range langCandidates {
		if name := byLoc[code].languages[code]; name != "" && name != code {
			out.Languages[code] = name
		}
	}

	dest := filepath.Join(dataDir, "cldr_endonyms.json")
	fmt.Printf("wrote CLDR endonyms (%d countries, %d languages) -> %s\n", len(out.Countries), len(out.Languages), dest)
	return writeJSON(dest, out)
}
func extractExemplarCities(node map[string]any, prefix string, validZones map[string]bool, aliases map[string]string, dst map[string]string) {
	keys := make([]string, 0, len(node))
	for key := range node {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		val := node[key]
		child, ok := val.(map[string]any)
		if !ok {
			continue
		}
		full := key
		if prefix != "" {
			full = prefix + "/" + key
		}
		if cityRaw, hasCity := child["exemplarCity"]; hasCity {
			if city, ok := cityRaw.(string); ok && city != "" {
				canon := full
				if !validZones[canon] {
					if mapped, ok := aliases[canon]; ok && validZones[mapped] {
						canon = mapped
					} else {
						continue
					}
				}
				// Prefer the canonical ID's own exemplarCity over a legacy alias entry.
				if _, exists := dst[canon]; !exists || full == canon {
					dst[canon] = city
				}
			}
			continue
		}
		extractExemplarCities(child, full, validZones, aliases, dst)
	}
}
func fetchTimezoneCities(dataDir, cldrRef string, client *http.Client) error {
	zones, _, err := parseZone1970(dataDir)
	if err != nil {
		return err
	}
	validZones := make(map[string]bool, len(zones))
	for _, z := range zones {
		validZones[z.ID] = true
	}
	aliases, err := parseTZBackward(dataDir, validZones)
	if err != nil {
		return err
	}

	type entry struct {
		Dates struct {
			TimeZoneNames struct {
				Zone map[string]any `json:"zone"`
			} `json:"timeZoneNames"`
		} `json:"dates"`
	}
	cities, err := fetchNameLocales(client, cldrRef, "cldr-dates-full", "timeZoneNames", func(e entry) (map[string]string, error) {
		perLoc := make(map[string]string, len(validZones))
		extractExemplarCities(e.Dates.TimeZoneNames.Zone, "", validZones, aliases, perLoc)
		if len(perLoc) == 0 {
			return nil, errors.New("no matching timezone cities")
		}
		return perLoc, nil
	})
	if err != nil {
		return err
	}
	dest := filepath.Join(dataDir, "cldr_timezone_cities.json")
	fmt.Printf("wrote %d CLDR timezone city locales -> %s\n", len(cities), dest)
	return writeJSON(dest, cities)
}
