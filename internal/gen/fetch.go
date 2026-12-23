package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

func buildUpstreamSources(isoCodesRef, cldrRef, libphonenumberRef, tzRef string) map[string]string {
	isoBase := fmt.Sprintf("https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/%s/data", isoCodesRef)
	cldrCoreBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-core/supplemental", cldrRef)
	cldrNamesBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	sources := map[string]string{
		"iso_3166-1.json":                   isoBase + "/iso_3166-1.json",
		"iso_3166-2.json":                   isoBase + "/iso_3166-2.json",
		"iso_3166-3.json":                   isoBase + "/iso_3166-3.json",
		"iso_4217.json":                     isoBase + "/iso_4217.json",
		"iso_639-2.json":                    isoBase + "/iso_639-2.json",
		"iso_639-3.json":                    isoBase + "/iso_639-3.json",
		"iso_15924.json":                    isoBase + "/iso_15924.json",
		"cldr_territory_info.json":          cldrCoreBase + "/territoryInfo.json",
		"cldr_currency_data.json":           cldrCoreBase + "/currencyData.json",
		"cldr_territory_containment.json":   cldrCoreBase + "/territoryContainment.json",
		"cldr_parent_locales.json":          cldrCoreBase + "/parentLocales.json",
		"cldr_likely_subtags.json":          cldrCoreBase + "/likelySubtags.json",
		"cldr_calendar_preference.json":     cldrCoreBase + "/calendarPreferenceData.json",
		"cldr_measurement_data.json":        cldrCoreBase + "/measurementData.json",
		"cldr_week_data.json":               cldrCoreBase + "/weekData.json",
		"cldr_time_data.json":               cldrCoreBase + "/timeData.json",
		"cldr_windows_zones.json":           cldrCoreBase + "/windowsZones.json",
		"libphonenumber_short_numbers.xml":  fmt.Sprintf("https://raw.githubusercontent.com/google/libphonenumber/%s/resources/ShortNumberMetadata.xml", libphonenumberRef),
		"libphonenumber_phone_metadata.xml": fmt.Sprintf("https://raw.githubusercontent.com/google/libphonenumber/%s/resources/PhoneNumberMetadata.xml", libphonenumberRef),
		"iana_language_subtags.txt":         "https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry",
		"tz_backward":                       fmt.Sprintf("https://raw.githubusercontent.com/eggert/tz/%s/backward", tzRef),
		"zone1970.tab":                      fmt.Sprintf("https://raw.githubusercontent.com/eggert/tz/%s/zone1970.tab", tzRef),
		"libaddressinput.json":              addressBase,
		"cldr_number_formats.json":          fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-numbers-full/main", cldrRef),
		"cldr_currency_names.json":          fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-numbers-full/main", cldrRef),
		"cldr_currency_symbols.json":        fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-numbers-full/main", cldrRef),
		"cldr_date_formats.json":            fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-dates-full/main", cldrRef),
		"cldr_timezone_cities.json":         fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-dates-full/main", cldrRef),
		"cldr_language_names.json":          fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-localenames-full/main", cldrRef),
		"cldr_script_names.json":            fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-localenames-full/main", cldrRef),
		"cldr_endonyms.json":                fmt.Sprintf("https://github.com/unicode-org/cldr-json/tree/%s/cldr-json/cldr-localenames-full/main", cldrRef),
	}
	for _, loc := range supportedNameLocales {
		sources[fmt.Sprintf("cldr_territories_%s.json", loc)] = fmt.Sprintf("%s/%s/territories.json", cldrNamesBase, loc)
	}
	return sources
}

func isFetchedSeparately(name string) bool {
	switch name {
	case "libaddressinput.json", "cldr_number_formats.json", "cldr_currency_names.json",
		"cldr_currency_symbols.json", "cldr_date_formats.json", "cldr_timezone_cities.json",
		"cldr_language_names.json", "cldr_script_names.json", "cldr_endonyms.json":
		return true
	default:
		return false
	}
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
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("resolve git ref %q: %w", ref, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "choros-data-fetcher")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve git ref %q: %w", ref, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("resolve git ref %q: unexpected status %s", ref, resp.Status)
	}
	var result struct {
		SHA string `json:"sha"`
		ID  string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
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

// Stage each download beside its destination so a failed transfer leaves
// the previous snapshot intact.
func downloadSnapshot(client *http.Client, url, dest string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".snapshot-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, err := io.Copy(f, resp.Body)
	if err == nil && n == 0 {
		err = fmt.Errorf("empty snapshot")
	}
	if err == nil {
		err = f.Chmod(0644)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), dest)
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
	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-numbers-full/main", cldrRef)
	formats := make(map[string]numberSymbols, len(dateFormatLocales))
	for _, loc := range dateFormatLocales {
		url := fmt.Sprintf("%s/%s/numbers.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		var body []byte
		status := resp.StatusCode
		if status == http.StatusOK {
			body, err = io.ReadAll(resp.Body)
		}
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("read %s: %w", url, err)
		}
		if status == http.StatusNotFound {
			continue
		}
		if status != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				Numbers struct {
					CurrencyFormats struct {
						Standard string `json:"standard"`
					} `json:"currencyFormats-numberSystem-latn"`
					DefaultSystem string        `json:"defaultNumberingSystem"`
					LatnSymbols   numberSymbols `json:"symbols-numberSystem-latn"`
				} `json:"numbers"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		numbers := raw.Main[loc].Numbers
		sym := numbers.LatnSymbols
		sym.System = numbers.DefaultSystem
		sym.CurrencyPattern = numbers.CurrencyFormats.Standard
		if sym.Decimal == "" && sym.Group == "" && sym.System == "" {
			return fmt.Errorf("parse %s: missing number format for %s", url, loc)
		}
		formats[loc] = sym
	}
	if len(formats) == 0 {
		return fmt.Errorf("no CLDR number formats found")
	}
	b, err := json.MarshalIndent(formats, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_number_formats.json")
	fmt.Printf("wrote %d CLDR number formats -> %s\n", len(formats), dest)
	return os.WriteFile(dest, b, 0o644)
}

func fetchDateFormats(dataDir, cldrRef string, client *http.Client) error {
	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-dates-full/main", cldrRef)
	formats := make(map[string]string, len(dateFormatLocales))
	for _, loc := range dateFormatLocales {
		url := fmt.Sprintf("%s/%s/ca-gregorian.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		var body []byte
		status := resp.StatusCode
		if status == http.StatusOK {
			body, err = io.ReadAll(resp.Body)
		}
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("read %s: %w", url, err)
		}
		if status == http.StatusNotFound {
			continue
		}
		if status != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				Dates struct {
					Calendars struct {
						Gregorian struct {
							DateFormats struct {
								Short string `json:"short"`
							} `json:"dateFormats"`
						} `json:"gregorian"`
					} `json:"calendars"`
				} `json:"dates"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		short := raw.Main[loc].Dates.Calendars.Gregorian.DateFormats.Short
		if short == "" {
			return fmt.Errorf("parse %s: missing short date format for %s", url, loc)
		}
		formats[loc] = short
	}
	if len(formats) == 0 {
		return fmt.Errorf("no CLDR date formats found")
	}
	b, err := json.MarshalIndent(formats, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_date_formats.json")
	fmt.Printf("wrote %d CLDR date formats -> %s\n", len(formats), dest)
	return os.WriteFile(dest, b, 0o644)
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

	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-numbers-full/main", cldrRef)
	out := make(map[string]map[string]string, len(supportedNameLocales))
	symbols := make(map[string]map[string]string, len(supportedNameLocales))
	for _, loc := range supportedNameLocales {
		url := fmt.Sprintf("%s/%s/currencies.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s: %w", url, readErr)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				Numbers struct {
					Currencies map[string]struct {
						DisplayName string `json:"displayName"`
						Symbol      string `json:"symbol"`
					} `json:"currencies"`
				} `json:"numbers"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		entry, ok := raw.Main[loc]
		if !ok {
			return fmt.Errorf("parse %s: missing main.%s", url, loc)
		}
		perLoc := make(map[string]string, len(valid))
		perSym := make(map[string]string)
		for code, cur := range entry.Numbers.Currencies {
			if !valid[code] {
				continue
			}
			if cur.DisplayName != "" {
				perLoc[code] = cur.DisplayName
			}
			if cur.Symbol != "" && cur.Symbol != code {
				perSym[code] = cur.Symbol
			}
		}
		if len(perLoc) == 0 {
			return fmt.Errorf("parse %s: no matching currency names for %s", url, loc)
		}
		out[loc] = perLoc
		if len(perSym) == 0 {
			return fmt.Errorf("parse %s: no matching currency symbols for %s", url, loc)
		}
		symbols[loc] = perSym
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_currency_names.json")
	fmt.Printf("wrote %d CLDR currency name locales -> %s\n", len(out), dest)
	if err := os.WriteFile(dest, b, 0o644); err != nil {
		return err
	}
	sb, err := json.MarshalIndent(symbols, "", "  ")
	if err != nil {
		return err
	}
	sb = append(sb, '\n')
	symDest := filepath.Join(dataDir, "cldr_currency_symbols.json")
	fmt.Printf("wrote %d CLDR currency symbol locales -> %s\n", len(symbols), symDest)
	return os.WriteFile(symDest, sb, 0o644)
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

	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	out := make(map[string]map[string]string, len(supportedNameLocales))
	for _, loc := range supportedNameLocales {
		url := fmt.Sprintf("%s/%s/languages.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s: %w", url, readErr)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				LocaleDisplayNames struct {
					Languages map[string]string `json:"languages"`
				} `json:"localeDisplayNames"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		entry, ok := raw.Main[loc]
		if !ok {
			return fmt.Errorf("parse %s: missing main.%s", url, loc)
		}
		perLoc := make(map[string]string)
		for code, name := range entry.LocaleDisplayNames.Languages {
			if valid[code] && name != "" {
				perLoc[code] = name
			}
		}
		if len(perLoc) == 0 {
			return fmt.Errorf("parse %s: no matching language names for %s", url, loc)
		}
		out[loc] = perLoc
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_language_names.json")
	fmt.Printf("wrote %d CLDR language name locales -> %s\n", len(out), dest)
	return os.WriteFile(dest, b, 0o644)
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

	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	out := make(map[string]map[string]string, len(supportedNameLocales))
	for _, loc := range supportedNameLocales {
		url := fmt.Sprintf("%s/%s/scripts.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s: %w", url, readErr)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				LocaleDisplayNames struct {
					Scripts map[string]string `json:"scripts"`
				} `json:"localeDisplayNames"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		entry, ok := raw.Main[loc]
		if !ok {
			return fmt.Errorf("parse %s: missing main.%s", url, loc)
		}
		perLoc := make(map[string]string)
		for code, name := range entry.LocaleDisplayNames.Scripts {
			if valid[code] && name != "" {
				perLoc[code] = name
			}
		}
		if len(perLoc) == 0 {
			return fmt.Errorf("parse %s: no matching script names for %s", url, loc)
		}
		out[loc] = perLoc
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_script_names.json")
	fmt.Printf("wrote %d CLDR script name locales -> %s\n", len(out), dest)
	return os.WriteFile(dest, b, 0o644)
}

type rawEndonyms struct {
	Countries map[string]string `json:"countries"`
	Languages map[string]string `json:"languages"`
}

// CLDR publishes only a subset of the ISO language catalog. Missing
// optional locales can fall back to English, but failed downloads cannot.
func fetchEndonymNames(client *http.Client, base, loc, kind string) (map[string]string, error) {
	url := fmt.Sprintf("%s/%s/%s.json", base, loc, kind)
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound && !slices.Contains(supportedNameLocales, loc) {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", url, err)
	}
	var raw struct {
		Main map[string]struct {
			Names map[string]map[string]string `json:"localeDisplayNames"`
		} `json:"main"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", url, err)
	}
	names := raw.Main[loc].Names[kind]
	if len(names) == 0 {
		return nil, fmt.Errorf("parse %s: missing main.%s.localeDisplayNames.%s", url, loc, kind)
	}
	return names, nil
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
	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	territoriesByLoc := make(map[string]map[string]string)
	languagesByLoc := make(map[string]map[string]string)

	var mu sync.Mutex
	var firstErr error
	sem := make(chan struct{}, 12)
	var wg sync.WaitGroup

	for loc := range neededLocales {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			territories, err := fetchEndonymNames(client, base, loc, "territories")
			var languages map[string]string
			if err == nil {
				languages, err = fetchEndonymNames(client, base, loc, "languages")
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			territoriesByLoc[loc] = territories
			languagesByLoc[loc] = languages
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}

	out := rawEndonyms{
		Countries: make(map[string]string, len(allCountries)),
		Languages: make(map[string]string, len(langCandidates)),
	}
	for _, a2 := range allCountries {
		loc := countryToLocale[a2]
		if t := territoriesByLoc[loc]; t != nil {
			if name := t[a2]; name != "" && name != a2 {
				out.Countries[a2] = name
				continue
			}
		}
		if t := territoriesByLoc["en"]; t != nil {
			if name := t[a2]; name != "" {
				out.Countries[a2] = name
			}
		}
	}
	for code := range langCandidates {
		if l := languagesByLoc[code]; l != nil {
			if name := l[code]; name != "" && name != code {
				out.Languages[code] = name
			}
		}
	}

	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_endonyms.json")
	fmt.Printf("wrote CLDR endonyms (%d countries, %d languages) -> %s\n", len(out.Countries), len(out.Languages), dest)
	return os.WriteFile(dest, b, 0o644)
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

	base := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-dates-full/main", cldrRef)
	out := make(map[string]map[string]string, len(supportedNameLocales))
	for _, loc := range supportedNameLocales {
		url := fmt.Sprintf("%s/%s/timeZoneNames.json", base, loc)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s: %w", url, readErr)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
		}
		var raw struct {
			Main map[string]struct {
				Dates struct {
					TimeZoneNames struct {
						Zone map[string]any `json:"zone"`
					} `json:"timeZoneNames"`
				} `json:"dates"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		entry, ok := raw.Main[loc]
		if !ok {
			return fmt.Errorf("parse %s: missing main.%s", url, loc)
		}
		perLoc := make(map[string]string, len(validZones))
		extractExemplarCities(entry.Dates.TimeZoneNames.Zone, "", validZones, aliases, perLoc)
		if len(perLoc) == 0 {
			return fmt.Errorf("parse %s: no matching timezone cities for %s", url, loc)
		}
		out[loc] = perLoc
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dest := filepath.Join(dataDir, "cldr_timezone_cities.json")
	fmt.Printf("wrote %d CLDR timezone city locales -> %s\n", len(out), dest)
	return os.WriteFile(dest, b, 0o644)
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

func fetchAddressEntry(client *http.Client, url string) (rawAddressEntry, error) {
	var entry rawAddressEntry
	resp, err := client.Get(url)
	if err != nil {
		return entry, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return entry, fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return entry, fmt.Errorf("read %s: %w", url, err)
	}
	if err := json.Unmarshal(body, &entry); err != nil {
		return entry, fmt.Errorf("parse %s: %w", url, err)
	}
	return entry, nil
}

func fetchAddressFormats(dataDir string, client *http.Client) error {
	const base = addressBase
	resp, err := client.Get(base)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", base, err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("read %s: %w", base, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch %s: unexpected status %s", base, resp.Status)
	}
	var root struct {
		Countries string `json:"countries"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return fmt.Errorf("parse %s: %w", base, err)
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

	results := make(map[string]rawAddressEntry, len(keys))
	var mu sync.Mutex
	var firstErr error
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for cc := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			entry, err := fetchAddressEntry(client, base+"/"+cc)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			results[cc] = entry
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}

	out, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	dest := filepath.Join(dataDir, "libaddressinput.json")
	fmt.Printf("wrote %d libaddressinput entries -> %s\n", len(results), dest)
	return os.WriteFile(dest, out, 0o644)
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
		for _, name := range []string{
			"cldr_currency_names.json", "cldr_currency_symbols.json", "cldr_language_names.json",
			"cldr_script_names.json", "cldr_endonyms.json", "cldr_timezone_cities.json",
		} {
			sources[name] = names[name]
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
	for _, id := range []string{"MGI", "BOE-2027", "OPM", "DINUM", "GOV.UK", "CAO-JP", "MOM-2027"} {
		source := calendarSources[id]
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
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(filepath.Join(dataDir, manifestFilename), b, 0o644)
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
