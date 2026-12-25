package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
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
	var partial *partialRefreshError
	if *refresh {
		if err := verifyManifest(dataDir); err != nil {
			return err
		}
		err := fetchCalendars(dataDir, client)
		if err != nil && !errors.As(err, &partial) {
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
	// The other calendars are published by now. Still exit with an error.
	if partial != nil {
		return partial
	}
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

	g := &generation{
		rootDir:     rootDir,
		dataDir:     dataDir,
		zones:       zones,
		coords:      coords,
		cldr:        cldr,
		regionNames: regionNames,
	}
	// The order matters: later catalogs read the outputs of earlier ones.
	if err := g.buildCountries(); err != nil {
		return err
	}
	if err := g.emitSites(); err != nil {
		return err
	}
	if err := g.buildSubdivisions(); err != nil {
		return err
	}
	if err := g.buildCurrencies(); err != nil {
		return err
	}
	if err := g.buildLanguagesAndScripts(); err != nil {
		return err
	}
	if err := g.buildHistoric(); err != nil {
		return err
	}
	if err := g.buildTimezones(); err != nil {
		return err
	}
	if err := g.buildNames(); err != nil {
		return err
	}
	if err := g.buildPreferences(); err != nil {
		return err
	}
	if err := g.buildTravel(); err != nil {
		return err
	}
	if err := g.buildGroups(); err != nil {
		return err
	}
	if err := g.buildBorders(); err != nil {
		return err
	}
	if err := g.buildAddresses(); err != nil {
		return err
	}
	if err := g.buildPhones(); err != nil {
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
