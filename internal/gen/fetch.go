package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	defaultISOCodesRef       = "main"
	defaultCLDRRef           = "main"
	defaultLibphonenumberRef = "master"
	manifestFilename         = "MANIFEST.json"
)

var supportedNameLocales = []string{
	"ar", "de", "en", "en-GB", "es", "es-419", "fr",
	"he", "hi", "id", "it", "ja",
	"ko", "nl", "pl", "pt", "pt-PT", "ru",
	"sv", "tr", "uk", "vi", "zh", "zh-Hant",
}

var dateFormatLocales = []string{
	"am", "ar", "az", "be", "bg", "bn", "bs", "ca", "cs", "da",
	"de", "de-AT", "de-CH", "el", "en", "en-001", "en-AU", "en-CA", "en-GB", "en-IE", "en-IN", "en-NZ", "en-PH", "en-SG", "en-ZA",
	"es", "es-419", "es-AR", "es-CL", "es-CO", "es-MX", "es-PE", "es-PR", "es-US",
	"et", "fa", "fi", "fil", "fr", "fr-BE", "fr-CA", "fr-CH",
	"ga", "gu", "he", "hi", "hr", "hu", "hy", "id", "is", "it", "it-CH",
	"ja", "ka", "kk", "km", "kn", "ko", "ky", "lo", "lt", "lv",
	"mk", "ml", "mn", "mr", "ms", "my", "nb", "ne", "nl", "nl-BE", "no",
	"pa", "pl", "pt", "pt-PT", "ro", "ru", "si", "sk", "sl", "sq", "sr", "sv", "sw",
	"ta", "te", "th", "tk", "tr", "uk", "ur", "uz", "vi",
	"zh", "zh-Hans-SG", "zh-Hant", "zh-Hant-HK", "zh-Hant-TW",
}

type manifestFile struct {
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type snapshotManifest struct {
	ISOCodesRef       string                  `json:"iso_codes_ref"`
	CLDRRef           string                  `json:"cldr_ref"`
	LibphonenumberRef string                  `json:"libphonenumber_ref,omitempty"`
	Files             map[string]manifestFile `json:"files"`
}

func buildUpstreamSources(isoCodesRef, cldrRef, libphonenumberRef string) map[string]string {
	isoBase := fmt.Sprintf("https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/%s/data", isoCodesRef)
	cldrCoreBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-core/supplemental", cldrRef)
	cldrNamesBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	sources := map[string]string{
		"iso_3166-1.json":                  isoBase + "/iso_3166-1.json",
		"iso_3166-2.json":                  isoBase + "/iso_3166-2.json",
		"iso_3166-3.json":                  isoBase + "/iso_3166-3.json",
		"iso_4217.json":                    isoBase + "/iso_4217.json",
		"iso_639-2.json":                   isoBase + "/iso_639-2.json",
		"iso_639-3.json":                   isoBase + "/iso_639-3.json",
		"iso_15924.json":                   isoBase + "/iso_15924.json",
		"cldr_territory_info.json":         cldrCoreBase + "/territoryInfo.json",
		"cldr_currency_data.json":          cldrCoreBase + "/currencyData.json",
		"cldr_territory_containment.json":  cldrCoreBase + "/territoryContainment.json",
		"cldr_parent_locales.json":         cldrCoreBase + "/parentLocales.json",
		"cldr_likely_subtags.json":         cldrCoreBase + "/likelySubtags.json",
		"cldr_measurement_data.json":       cldrCoreBase + "/measurementData.json",
		"cldr_week_data.json":              cldrCoreBase + "/weekData.json",
		"cldr_time_data.json":              cldrCoreBase + "/timeData.json",
		"cldr_postal_codes.xml":            "https://raw.githubusercontent.com/unicode-org/cldr/release-26/common/supplemental/postalCodeData.xml",
		"libphonenumber_short_numbers.xml": fmt.Sprintf("https://raw.githubusercontent.com/google/libphonenumber/%s/resources/ShortNumberMetadata.xml", libphonenumberRef),
		"iana_language_subtags.txt":        "https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry",
		"tz_backward":                      "https://raw.githubusercontent.com/eggert/tz/main/backward",
	}
	for _, loc := range supportedNameLocales {
		sources[fmt.Sprintf("cldr_territories_%s.json", loc)] = fmt.Sprintf("%s/%s/territories.json", cldrNamesBase, loc)
	}
	return sources
}

func fetchUpstreamSnapshots(dataDir, isoCodesRef, cldrRef, libphonenumberRef string) error {
	sources := buildUpstreamSources(isoCodesRef, cldrRef, libphonenumberRef)
	names := make([]string, 0, len(sources))
	for name := range sources {
		names = append(names, name)
	}
	slices.Sort(names)

	client := &http.Client{Timeout: 30 * time.Second}
	for _, filename := range names {
		url := sources[filename]
		dest := filepath.Join(dataDir, filename)
		fmt.Printf("fetching %s -> %s\n", url, dest)
		resp, err := client.Get(url)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", url, err)
		}
		func() {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				err = fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
				return
			}
			f, createErr := os.Create(dest)
			if createErr != nil {
				err = createErr
				return
			}
			defer f.Close()
			_, err = io.Copy(f, resp.Body)
		}()
		if err != nil {
			return err
		}
	}
	if err := fetchDateFormats(dataDir, cldrRef, client); err != nil {
		return err
	}
	if err := fetchNumberFormats(dataDir, cldrRef, client); err != nil {
		return err
	}
	return writeManifest(dataDir, isoCodesRef, cldrRef, libphonenumberRef, sources)
}

type numberSymbols struct {
	Decimal string `json:"decimal"`
	Group   string `json:"group"`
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
					DefaultSystem string        `json:"defaultNumberingSystem"`
					LatnSymbols   numberSymbols `json:"symbols-numberSystem-latn"`
				} `json:"numbers"`
			} `json:"main"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return fmt.Errorf("parse %s: %w", url, err)
		}
		if entry, ok := raw.Main[loc]; ok {
			sym := entry.Numbers.LatnSymbols
			if sym.Decimal != "" || sym.Group != "" {
				formats[loc] = sym
			}
		}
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
		if entry, ok := raw.Main[loc]; ok && entry.Dates.Calendars.Gregorian.DateFormats.Short != "" {
			formats[loc] = entry.Dates.Calendars.Gregorian.DateFormats.Short
		}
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

func writeManifest(dataDir, isoCodesRef, cldrRef, libphonenumberRef string, sources map[string]string) error {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	m := snapshotManifest{
		ISOCodesRef:       isoCodesRef,
		CLDRRef:           cldrRef,
		LibphonenumberRef: libphonenumberRef,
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
		m.Files[e.Name()] = manifestFile{
			URL:    sources[e.Name()],
			SHA256: sum,
			Size:   size,
		}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(filepath.Join(dataDir, manifestFilename), b, 0o644)
}

func verifyManifest(dataDir string) error {
	b, err := os.ReadFile(filepath.Join(dataDir, manifestFilename))
	if err != nil {
		return fmt.Errorf("read %s: %w", manifestFilename, err)
	}
	var m snapshotManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return fmt.Errorf("parse %s: %w", manifestFilename, err)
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
