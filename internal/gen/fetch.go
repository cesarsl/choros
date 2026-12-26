package main

import (
	"encoding/json"
	"errors"
	"fmt"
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
