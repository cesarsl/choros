package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	addressBase              = "https://chromium-i18n.appspot.com/ssl-address/data"
	defaultISOCodesRef       = "0fa2d0bfa4a5e7e35c10dc26a892f359f42f22a4"
	defaultCLDRRef           = "7d2b9cb11cec08f4d333ad73209deb3df0711c3b"
	defaultLibphonenumberRef = "48eba20d8b96f304d59d0a0f268949cb68b1103f"
	defaultTZRef             = "8ddc342da873577625dd56cc5769dc168fc03907"
	manifestFilename         = "MANIFEST.json"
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

type manifestFile struct {
	URL       string `json:"url,omitempty"`
	FetchedAt string `json:"fetched_at,omitempty"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
}

type snapshotManifest struct {
	ISOCodesRef       string                  `json:"iso_codes_ref"`
	CLDRRef           string                  `json:"cldr_ref"`
	LibphonenumberRef string                  `json:"libphonenumber_ref,omitempty"`
	TZRef             string                  `json:"tz_ref,omitempty"`
	SourceReleases    map[string]string       `json:"source_releases,omitempty"`
	Files             map[string]manifestFile `json:"files"`
}

type upstreamSourceSpec struct {
	name                string
	separate, namesOnly bool
	url                 func(isoCodesRef, cldrRef, libphonenumberRef, tzRef string) string
}

var upstreamSourceSpecs = buildUpstreamSourceSpecs()

func buildUpstreamSourceSpecs() []upstreamSourceSpec {
	var specs []upstreamSourceSpec
	add := func(name string, separate, namesOnly bool, url func(string, string, string, string) string) {
		specs = append(specs, upstreamSourceSpec{name: name, separate: separate, namesOnly: namesOnly, url: url})
	}
	iso := func(file string) func(string, string, string, string) string {
		return func(iso, _, _, _ string) string {
			return fmt.Sprintf("https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/%s/data/%s", iso, file)
		}
	}
	core := func(file string) func(string, string, string, string) string {
		return func(_, cldr, _, _ string) string {
			return fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-core/supplemental/%s", cldr, file)
		}
	}
	for _, entry := range []struct{ name, file string }{{"iso_3166-1.json", "iso_3166-1.json"}, {"iso_3166-2.json", "iso_3166-2.json"}, {"iso_3166-3.json", "iso_3166-3.json"}, {"iso_4217.json", "iso_4217.json"}, {"iso_639-2.json", "iso_639-2.json"}, {"iso_639-3.json", "iso_639-3.json"}, {"iso_15924.json", "iso_15924.json"}} {
		add(entry.name, false, false, iso(entry.file))
	}
	for _, entry := range []struct{ name, file string }{{"cldr_territory_info.json", "territoryInfo.json"}, {"cldr_currency_data.json", "currencyData.json"}, {"cldr_territory_containment.json", "territoryContainment.json"}, {"cldr_parent_locales.json", "parentLocales.json"}, {"cldr_likely_subtags.json", "likelySubtags.json"}, {"cldr_calendar_preference.json", "calendarPreferenceData.json"}, {"cldr_measurement_data.json", "measurementData.json"}, {"cldr_week_data.json", "weekData.json"}, {"cldr_time_data.json", "timeData.json"}, {"cldr_windows_zones.json", "windowsZones.json"}} {
		add(entry.name, false, false, core(entry.file))
	}
	add("libphonenumber_short_numbers.xml", false, false, func(_, _, lib, _ string) string {
		return fmt.Sprintf("https://raw.githubusercontent.com/google/libphonenumber/%s/resources/ShortNumberMetadata.xml", lib)
	})
	add("libphonenumber_phone_metadata.xml", false, false, func(_, _, lib, _ string) string {
		return fmt.Sprintf("https://raw.githubusercontent.com/google/libphonenumber/%s/resources/PhoneNumberMetadata.xml", lib)
	})
	add("iana_language_subtags.txt", false, false, func(string, string, string, string) string {
		return "https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry"
	})
	add("tz_backward", false, false, func(_, _, _, tz string) string {
		return fmt.Sprintf("https://raw.githubusercontent.com/eggert/tz/%s/backward", tz)
	})
	add("zone1970.tab", false, false, func(_, _, _, tz string) string {
		return fmt.Sprintf("https://raw.githubusercontent.com/eggert/tz/%s/zone1970.tab", tz)
	})
	add("libaddressinput.json", true, false, func(string, string, string, string) string { return addressBase })
	cldrTree := func(pkg string) func(string, string, string, string) string {
		return func(_, cldr, _, _ string) string {
			return fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/%s", cldr, pkg)
		}
	}
	add("cldr_number_formats.json", true, false, cldrTree("cldr-numbers-full/main"))
	add("cldr_currency_names.json", true, true, cldrTree("cldr-numbers-full/main"))
	add("cldr_currency_symbols.json", true, true, cldrTree("cldr-numbers-full/main"))
	add("cldr_date_formats.json", true, false, cldrTree("cldr-dates-full/main"))
	add("cldr_timezone_cities.json", true, true, cldrTree("cldr-dates-full/main"))
	add("cldr_language_names.json", true, true, cldrTree("cldr-localenames-full/main"))
	add("cldr_script_names.json", true, true, cldrTree("cldr-localenames-full/main"))
	add("cldr_endonyms.json", true, true, cldrTree("cldr-localenames-full/main"))
	for _, locale := range supportedNameLocales {
		loc := locale
		add("cldr_territories_"+loc+".json", false, false, func(_, cldr, _, _ string) string {
			return fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main/%s/territories.json", cldr, loc)
		})
	}
	return specs
}

func buildUpstreamSources(isoCodesRef, cldrRef, libphonenumberRef, tzRef string) map[string]string {
	sources := make(map[string]string, len(upstreamSourceSpecs))
	for _, spec := range upstreamSourceSpecs {
		sources[spec.name] = spec.url(isoCodesRef, cldrRef, libphonenumberRef, tzRef)
	}
	return sources
}

func isFetchedSeparately(name string) bool {
	for _, spec := range upstreamSourceSpecs {
		if spec.name == name {
			return spec.separate
		}
	}
	return false
}

func isCommitSHA(ref string) bool {
	if len(ref) != 40 {
		return false
	}
	for _, c := range ref {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func resolveGitRef(client *http.Client, apiBase, ref, shaField string) (string, error) {
	if isCommitSHA(ref) {
		return strings.ToLower(ref), nil
	}
	if strings.TrimSpace(ref) == "" {
		return "", fmt.Errorf("resolve empty git ref")
	}
	if shaField != "sha" && shaField != "id" {
		return "", fmt.Errorf("resolve %q: unsupported commit field %q", ref, shaField)
	}
	endpoint := strings.TrimSuffix(apiBase, "/") + "/" + url.PathEscape(ref)
	data, err := fetchPage(client, pageRequest{url: endpoint, header: http.Header{
		"Accept":     {"application/json"},
		"User-Agent": {"choros-data-fetcher"},
	}})
	if err != nil {
		return "", fmt.Errorf("resolve git ref %q: %w", ref, err)
	}
	var result struct {
		SHA string `json:"sha"`
		ID  string `json:"id"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("decode git ref %q: %w", ref, err)
	}
	sha := result.SHA
	if shaField == "id" {
		sha = result.ID
	}
	if !isCommitSHA(sha) {
		return "", fmt.Errorf("resolve git ref %q: response has invalid %s %q", ref, shaField, sha)
	}
	return strings.ToLower(sha), nil
}

func resolveCLDRRef(client *http.Client, ref string) (string, error) {
	return resolveGitRef(client,
		"https://api.github.com/repos/unicode-org/cldr-json/commits", ref, "sha")
}

func resolveUpstreamRefs(client *http.Client, isoCodesRef, cldrRef, libphonenumberRef, tzRef string) (string, string, string, string, error) {
	var err error
	isoCodesRef, err = resolveGitRef(client,
		"https://salsa.debian.org/api/v4/projects/iso-codes-team%2Fiso-codes/repository/commits",
		isoCodesRef, "id")
	if err != nil {
		return "", "", "", "", fmt.Errorf("resolve ISO codes ref: %w", err)
	}
	cldrRef, err = resolveCLDRRef(client, cldrRef)
	if err != nil {
		return "", "", "", "", fmt.Errorf("resolve CLDR ref: %w", err)
	}
	libphonenumberRef, err = resolveGitRef(client,
		"https://api.github.com/repos/google/libphonenumber/commits", libphonenumberRef, "sha")
	if err != nil {
		return "", "", "", "", fmt.Errorf("resolve libphonenumber ref: %w", err)
	}
	tzRef, err = resolveGitRef(client,
		"https://api.github.com/repos/eggert/tz/commits", tzRef, "sha")
	if err != nil {
		return "", "", "", "", fmt.Errorf("resolve tz ref: %w", err)
	}
	return isoCodesRef, cldrRef, libphonenumberRef, tzRef, nil
}

// downloadSnapshot writes only complete, nonempty responses, so a failed
// transfer leaves the previous snapshot intact.
func downloadSnapshot(client *http.Client, url, dest string) error {
	data, err := fetchPage(client, pageRequest{url: url})
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("empty snapshot")
	}
	return os.WriteFile(dest, data, 0o644)
}

// writeJSON writes v to dest in the indented form used by the snapshots.
func writeJSON(dest string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dest, append(b, '\n'), 0o644)
}

func fetchJSON(client *http.Client, url string, target any) error {
	data, err := fetchPage(client, pageRequest{url: url})
	if err != nil {
		return fmt.Errorf("fetch %s: %w", url, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("parse %s: %w", url, err)
	}
	return nil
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

// fetchEach calls fetch for every key, at most limit at a time. After a failure
// it starts no further calls and returns the first error.
func fetchEach[V any](keys []string, limit int, fetch func(key string) (V, error)) (map[string]V, error) {
	out := make(map[string]V, len(keys))
	var mu sync.Mutex
	var firstErr error
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, key := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			mu.Lock()
			failed := firstErr != nil
			mu.Unlock()
			if failed {
				return
			}
			v, err := fetch(key)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				out[key] = v
			} else if firstErr == nil {
				firstErr = err
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

func fetchUpstreamSnapshots(dataDir, isoCodesRef, cldrRef, libphonenumberRef, tzRef string, client *http.Client) error {
	sources := buildUpstreamSources(isoCodesRef, cldrRef, libphonenumberRef, tzRef)
	names := make([]string, 0, len(sources))
	for name := range sources {
		if isFetchedSeparately(name) {
			continue
		}
		names = append(names, name)
	}
	slices.Sort(names)

	for _, filename := range names {
		url := sources[filename]
		dest := filepath.Join(dataDir, filename)
		fmt.Printf("fetching %s -> %s\n", url, dest)
		if err := downloadSnapshot(client, url, dest); err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
	}
	if err := fetchDateFormats(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchNumberFormats(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchAddressFormats(dataDir, client); err != nil {
		return err
	}
	addressFetchedAt := time.Now().UTC().Format(time.RFC3339)
	if err := fetchCurrencyNames(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchLanguageNames(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchScriptNames(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchEndonyms(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchTimezoneCities(dataDir, cldrRef, client); err != nil {
		return err
	}
	return writeManifest(dataDir, isoCodesRef, cldrRef, libphonenumberRef, tzRef, sources, addressFetchedAt)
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

type rawAddressEntry struct {
	Format              string `json:"fmt,omitempty"`
	LocalFormat         string `json:"lfmt,omitempty"`
	Require             string `json:"require,omitempty"`
	Upper               string `json:"upper,omitempty"`
	Zip                 string `json:"zip,omitempty"`
	ZipEx               string `json:"zipex,omitempty"`
	ZipNameType         string `json:"zip_name_type,omitempty"`
	StateNameType       string `json:"state_name_type,omitempty"`
	LocalityNameType    string `json:"locality_name_type,omitempty"`
	SublocalityNameType string `json:"sublocality_name_type,omitempty"`
	SubKeys             string `json:"sub_keys,omitempty"`
	SubNames            string `json:"sub_names,omitempty"`
	SubLNames           string `json:"sub_lnames,omitempty"`
	SubISOIDs           string `json:"sub_isoids,omitempty"`
	SubZips             string `json:"sub_zips,omitempty"`
	SubZipExs           string `json:"sub_zipexs,omitempty"`
}

func fetchAddressFormats(dataDir string, client *http.Client) error {
	var root struct {
		Countries string `json:"countries"`
	}
	if err := fetchJSON(client, addressBase, &root); err != nil {
		return err
	}
	keys := map[string]bool{"ZZ": true}
	for cc := range strings.SplitSeq(root.Countries, "~") {
		cc = strings.TrimSpace(cc)
		if len(cc) != 2 {
			return fmt.Errorf("invalid address country code %q", cc)
		}
		keys[cc] = true
	}
	if len(keys) == 1 {
		return fmt.Errorf("empty address country list")
	}

	entries, err := fetchEach(sortedMapKeys(keys), 16, func(cc string) (entry rawAddressEntry, err error) {
		err = fetchJSON(client, addressBase+"/"+cc, &entry)
		return entry, err
	})
	if err != nil {
		return err
	}
	dest := filepath.Join(dataDir, "libaddressinput.json")
	fmt.Printf("wrote %d libaddressinput entries -> %s\n", len(entries), dest)
	return writeJSON(dest, entries)
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Partial refreshes keep the last full fetch's revisions. A names-only
// refresh may use a different CLDR commit, recorded in its file URLs.
func updateManifest(dataDir, namesRef, addressFetchedAt string) error {
	m, err := readManifest(dataDir)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		m = snapshotManifest{ISOCodesRef: defaultISOCodesRef, CLDRRef: defaultCLDRRef, LibphonenumberRef: defaultLibphonenumberRef, TZRef: defaultTZRef}
	}
	sources := buildUpstreamSources(m.ISOCodesRef, m.CLDRRef, m.LibphonenumberRef, m.TZRef)
	for name, file := range m.Files {
		if file.URL != "" {
			sources[name] = file.URL
		}
	}
	if namesRef != "" {
		names := buildUpstreamSources("", namesRef, "", "")
		for _, spec := range upstreamSourceSpecs {
			if spec.namesOnly {
				sources[spec.name] = names[spec.name]
			}
		}
	}
	if addressFetchedAt == "" {
		addressFetchedAt = m.Files["libaddressinput.json"].FetchedAt
	} else {
		sources["libaddressinput.json"] = addressBase
	}
	return writeManifest(dataDir, m.ISOCodesRef, m.CLDRRef, m.LibphonenumberRef, m.TZRef, sources, addressFetchedAt)
}

func writeManifest(dataDir, isoCodesRef, cldrRef, libphonenumberRef, tzRef string, sources map[string]string, addressFetchedAt string) error {
	releases, err := preservedSourceReleases(dataDir, isoCodesRef, cldrRef, libphonenumberRef, tzRef)
	if err != nil {
		return err
	}
	for _, spec := range feedCalendars {
		source := calendarSources[spec.manifestSource]
		sources[calendarFile(source.country)] = source.url
	}
	sources[wikidataGroupNamesFile] = wikidataGroupNamesURL
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	m := snapshotManifest{
		ISOCodesRef:       isoCodesRef,
		CLDRRef:           cldrRef,
		LibphonenumberRef: libphonenumberRef,
		TZRef:             tzRef,
		SourceReleases:    releases,
		Files:             make(map[string]manifestFile),
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() == manifestFilename {
			continue
		}
		sum, size, err := hashFile(filepath.Join(dataDir, e.Name()))
		if err != nil {
			return err
		}
		file := manifestFile{
			URL:    sources[e.Name()],
			SHA256: sum,
			Size:   size,
		}
		if e.Name() == "libaddressinput.json" {
			file.FetchedAt = addressFetchedAt
		}
		m.Files[e.Name()] = file
	}
	return writeJSON(filepath.Join(dataDir, manifestFilename), m)
}

// Release anchors describe the last full-refresh commits. Preserve an anchor
// only while its corresponding commit is unchanged; the commit SHA remains exact.
func preservedSourceReleases(dataDir, isoCodesRef, cldrRef, libphonenumberRef, tzRef string) (map[string]string, error) {
	previous, err := readManifest(dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	releases := make(map[string]string, len(previous.SourceReleases))
	maps.Copy(releases, previous.SourceReleases)
	for name, matches := range map[string]bool{
		"iso-codes":      previous.ISOCodesRef == isoCodesRef,
		"cldr-json":      previous.CLDRRef == cldrRef,
		"libphonenumber": previous.LibphonenumberRef == libphonenumberRef,
		"tzdb":           previous.TZRef == tzRef,
	} {
		if !matches {
			delete(releases, name)
		}
	}
	if len(releases) == 0 {
		return nil, nil
	}
	return releases, nil
}

func readManifest(dataDir string) (snapshotManifest, error) {
	var m snapshotManifest
	b, err := os.ReadFile(filepath.Join(dataDir, manifestFilename))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("parse %s: %w", manifestFilename, err)
	}
	return m, nil
}

func verifyManifest(dataDir string) error {
	m, err := readManifest(dataDir)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == manifestFilename {
			continue
		}
		if _, ok := m.Files[entry.Name()]; !ok {
			return fmt.Errorf("verify %s: file is not listed in manifest", entry.Name())
		}
	}
	names := make([]string, 0, len(m.Files))
	for name := range m.Files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		want := m.Files[name]
		gotSum, gotSize, err := hashFile(filepath.Join(dataDir, name))
		if err != nil {
			return fmt.Errorf("verify %s: %w", name, err)
		}
		if gotSum != want.SHA256 || gotSize != want.Size {
			return fmt.Errorf("verify %s: mismatch (got sha256=%s size=%d, want sha256=%s size=%d)",
				name, gotSum, gotSize, want.SHA256, want.Size)
		}
	}
	return nil
}
