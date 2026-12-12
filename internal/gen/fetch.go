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
	defaultISOCodesRef = "main"
	defaultCLDRRef     = "main"
	manifestFilename   = "MANIFEST.json"
)

var supportedNameLocales = []string{
	"ar", "de", "en", "en-GB", "es", "es-419", "fr",
	"he", "hi", "id", "it", "ja",
	"ko", "nl", "pl", "pt", "pt-PT", "ru",
	"sv", "tr", "uk", "vi", "zh", "zh-Hant",
}

type manifestFile struct {
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type snapshotManifest struct {
	ISOCodesRef string                  `json:"iso_codes_ref"`
	CLDRRef     string                  `json:"cldr_ref"`
	Files       map[string]manifestFile `json:"files"`
}

func buildUpstreamSources(isoCodesRef, cldrRef string) map[string]string {
	isoBase := fmt.Sprintf("https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/%s/data", isoCodesRef)
	cldrCoreBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-core/supplemental", cldrRef)
	cldrNamesBase := fmt.Sprintf("https://raw.githubusercontent.com/unicode-org/cldr-json/%s/cldr-json/cldr-localenames-full/main", cldrRef)
	sources := map[string]string{
		"iso_3166-1.json":                 isoBase + "/iso_3166-1.json",
		"iso_3166-2.json":                 isoBase + "/iso_3166-2.json",
		"iso_3166-3.json":                 isoBase + "/iso_3166-3.json",
		"iso_4217.json":                   isoBase + "/iso_4217.json",
		"iso_639-2.json":                  isoBase + "/iso_639-2.json",
		"iso_639-3.json":                  isoBase + "/iso_639-3.json",
		"iso_15924.json":                  isoBase + "/iso_15924.json",
		"cldr_territory_info.json":        cldrCoreBase + "/territoryInfo.json",
		"cldr_currency_data.json":         cldrCoreBase + "/currencyData.json",
		"cldr_territory_containment.json": cldrCoreBase + "/territoryContainment.json",
		"cldr_parent_locales.json":        cldrCoreBase + "/parentLocales.json",
		"cldr_measurement_data.json":      cldrCoreBase + "/measurementData.json",
		"cldr_week_data.json":             cldrCoreBase + "/weekData.json",
		"cldr_time_data.json":             cldrCoreBase + "/timeData.json",
		"iana_language_subtags.txt":       "https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry",
	}
	for _, loc := range supportedNameLocales {
		sources[fmt.Sprintf("cldr_territories_%s.json", loc)] = fmt.Sprintf("%s/%s/territories.json", cldrNamesBase, loc)
	}
	return sources
}

func fetchUpstreamSnapshots(dataDir, isoCodesRef, cldrRef string) error {
	sources := buildUpstreamSources(isoCodesRef, cldrRef)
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
	return writeManifest(dataDir, isoCodesRef, cldrRef, sources)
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

func writeManifest(dataDir, isoCodesRef, cldrRef string, sources map[string]string) error {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	m := snapshotManifest{
		ISOCodesRef: isoCodesRef,
		CLDRRef:     cldrRef,
		Files:       make(map[string]manifestFile),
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
