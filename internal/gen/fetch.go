package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var upstreamSources = map[string]string{
	"iso_3166-1.json":                 "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_3166-1.json",
	"iso_3166-2.json":                 "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_3166-2.json",
	"iso_3166-3.json":                 "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_3166-3.json",
	"iso_4217.json":                   "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_4217.json",
	"iso_639-2.json":                  "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_639-2.json",
	"iso_639-3.json":                  "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_639-3.json",
	"iso_15924.json":                  "https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/main/data/iso_15924.json",
	"cldr_territory_info.json":        "https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/territoryInfo.json",
	"cldr_currency_data.json":         "https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/currencyData.json",
	"cldr_territory_containment.json": "https://raw.githubusercontent.com/unicode-org/cldr-json/main/cldr-json/cldr-core/supplemental/territoryContainment.json",
	"iana_language_subtags.txt":       "https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry",
}

func fetchUpstreamSnapshots(dataDir string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	for filename, url := range upstreamSources {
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
	return nil
}
