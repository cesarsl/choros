package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestRoundTripAndTamperDetection(t *testing.T) {
	if err := verifyManifest("data"); err != nil {
		t.Fatalf("verifyManifest(data): %v", err)
	}

	dir := t.TempDir()
	sample := filepath.Join(dir, "libaddressinput.json")
	if err := os.WriteFile(sample, []byte("hello choros"), 0o600); err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{"libaddressinput.json": "https://example.com/address/data"}
	fetchedAt := "2026-12-20T12:34:56Z"
	if err := writeManifest(dir, "v1", "v2", "v3", "v4", sources, fetchedAt); err != nil {
		t.Fatalf("writeManifest: %v", err)
	}
	if err := verifyManifest(dir); err != nil {
		t.Fatalf("verifyManifest(temp): %v", err)
	}
	if err := updateManifest(dir, "", ""); err != nil {
		t.Fatalf("rewrite manifest without fetching address data: %v", err)
	}
	manifestBytes, err := os.ReadFile(filepath.Join(dir, manifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	var manifest snapshotManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.ISOCodesRef != "v1" || manifest.CLDRRef != "v2" || manifest.LibphonenumberRef != "v3" || manifest.TZRef != "v4" {
		t.Fatalf("changed revisions: %+v", manifest)
	}
	if got := manifest.Files["libaddressinput.json"].FetchedAt; got != fetchedAt {
		t.Fatalf("address fetched_at = %q, want preserved %q", got, fetchedAt)
	}
	if got := manifest.Files["libaddressinput.json"].URL; got != sources["libaddressinput.json"] {
		t.Fatalf("address URL = %q, want preserved %q", got, sources["libaddressinput.json"])
	}

	// Extra files must fail verification so new generator inputs cannot bypass the manifest.
	extra := filepath.Join(dir, "unlisted.txt")
	if err := os.WriteFile(extra, []byte("unlisted"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(dir); err == nil {
		t.Fatal("expected verifyManifest to reject an unlisted file")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}

	// Tampering with file contents must fail verification.
	if err := os.WriteFile(sample, []byte("hello tamper"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(dir); err == nil {
		t.Fatal("expected verifyManifest to reject tampered file")
	}

	// Missing file must fail verification.
	if err := os.Remove(sample); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(dir); err == nil {
		t.Fatal("expected verifyManifest to reject missing file")
	}
}

func TestWriteManifestPreservesAndClearsSourceReleases(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "snapshot.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{"snapshot.json": "https://example.com/snapshot.json"}
	refs := []string{"iso-ref", "cldr-ref", "phone-ref", "tz-ref"}
	if err := writeManifest(dir, refs[0], refs[1], refs[2], refs[3], sources, ""); err != nil {
		t.Fatal(err)
	}
	manifest, err := readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	manifest.SourceReleases = map[string]string{
		"iso-codes": "4.20.1", "cldr-json": "49.0.0",
		"libphonenumber": "9.0.46", "tzdb": "2026f",
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(dir, manifestFilename), data, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := updateManifest(dir, "", ""); err != nil {
		t.Fatal(err)
	}
	manifest, err = readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.SourceReleases) != 4 || manifest.SourceReleases["iso-codes"] != "4.20.1" || manifest.SourceReleases["cldr-json"] != "49.0.0" || manifest.SourceReleases["libphonenumber"] != "9.0.46" || manifest.SourceReleases["tzdb"] != "2026f" {
		t.Fatalf("partial refresh changed release anchors: %v", manifest.SourceReleases)
	}

	if err := writeManifest(dir, "iso-ref-next", refs[1], refs[2], "tz-ref-next", sources, ""); err != nil {
		t.Fatal(err)
	}
	manifest, err = readManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := manifest.SourceReleases["iso-codes"]; ok {
		t.Errorf("retained ISO release after its ref changed: %v", manifest.SourceReleases)
	}
	if _, ok := manifest.SourceReleases["tzdb"]; ok {
		t.Errorf("retained tzdb release after its ref changed: %v", manifest.SourceReleases)
	}
	if manifest.SourceReleases["cldr-json"] != "49.0.0" || manifest.SourceReleases["libphonenumber"] != "9.0.46" {
		t.Errorf("cleared unchanged release anchors: %v", manifest.SourceReleases)
	}
}

func TestBuildUpstreamSources(t *testing.T) {
	got := buildUpstreamSources("iso-tag", "cldr-tag", "phone-tag", "tz-tag")
	checks := map[string]string{
		"iso_3166-1.json":                   "iso-tag",
		"cldr_territory_info.json":          "cldr-tag",
		"libphonenumber_phone_metadata.xml": "phone-tag",
		"cldr_territories_pt-PT.json":       "cldr-tag",
		"tz_backward":                       "tz-tag",
		"zone1970.tab":                      "tz-tag",
		"libaddressinput.json":              "chromium-i18n.appspot.com/ssl-address/data",
		"cldr_date_formats.json":            "cldr-dates-full/main",
		"cldr_currency_names.json":          "cldr-numbers-full/main",
		"cldr_currency_symbols.json":        "cldr-numbers-full/main",
		"cldr_number_formats.json":          "cldr-numbers-full/main",
		"cldr_language_names.json":          "cldr-localenames-full/main",
		"cldr_script_names.json":            "cldr-localenames-full/main",
		"cldr_endonyms.json":                "cldr-localenames-full/main",
		"cldr_timezone_cities.json":         "cldr-dates-full/main",
	}
	for file, substr := range checks {
		u, ok := got[file]
		if !ok || !bytes.Contains([]byte(u), []byte(substr)) {
			t.Errorf("buildUpstreamSources[%q] = (%q, %v), want substring %q", file, u, ok, substr)
		}
	}
	if len(got) != 31+len(supportedNameLocales) {
		t.Errorf("buildUpstreamSources count = %d, want %d", len(got), 31+len(supportedNameLocales))
	}
	for _, file := range []string{
		"libaddressinput.json", "cldr_currency_names.json", "cldr_currency_symbols.json",
		"cldr_date_formats.json", "cldr_endonyms.json", "cldr_language_names.json",
		"cldr_number_formats.json", "cldr_script_names.json", "cldr_timezone_cities.json",
	} {
		if !isFetchedSeparately(file) {
			t.Errorf("isFetchedSeparately(%q) = false, want true", file)
		}
	}
	if isFetchedSeparately("zone1970.tab") {
		t.Error("isFetchedSeparately(zone1970.tab) = true, want false")
	}
}

func TestExtractExemplarCities(t *testing.T) {
	node := map[string]any{
		"America": map[string]any{
			"Sao_Paulo": map[string]any{"exemplarCity": "São Paulo"},
		},
		"Asia": map[string]any{
			"Calcutta": map[string]any{"exemplarCity": "Calcutta"},
			"Kolkata":  map[string]any{"exemplarCity": "Kolkata"},
			"Unknown":  map[string]any{"exemplarCity": "Ignored"},
		},
		"Africa": map[string]any{
			"Lome":    map[string]any{"exemplarCity": "Lomé"},
			"Bamako":  map[string]any{"exemplarCity": "Bamako"},
			"Conakry": map[string]any{"exemplarCity": "Conakry"},
		},
	}
	valid := map[string]bool{"America/Sao_Paulo": true, "Asia/Kolkata": true, "Africa/Abidjan": true}
	aliases := map[string]string{
		"Asia/Calcutta":  "Asia/Kolkata",
		"Africa/Lome":    "Africa/Abidjan",
		"Africa/Bamako":  "Africa/Abidjan",
		"Africa/Conakry": "Africa/Abidjan",
	}
	dst := make(map[string]string)
	extractExemplarCities(node, "", valid, aliases, dst)

	if len(dst) != 3 || dst["America/Sao_Paulo"] != "São Paulo" || dst["Asia/Kolkata"] != "Kolkata" || dst["Africa/Abidjan"] != "Bamako" {
		t.Fatalf("unexpected exemplar cities: %v", dst)
	}
}

func TestRunGeneratorMatchesCheckedInOutput(t *testing.T) {
	outRoot, dir := snapshotRoot(t)
	// Force publication of both an updated manifest and an existing output.
	if err := os.WriteFile(filepath.Join(outRoot, "codes_gen.go"), []byte("stale"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifestFilename), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	pkgs := []string{
		"address", "currency", "geo", "group", "historic", "holidays",
		"locale", "names", "internal/namedata", "phone", "preferences", "search", "subdivision", "timezone", "travel",
	}
	for _, pkg := range pkgs {
		if err := os.MkdirAll(filepath.Join(outRoot, pkg), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := runCLI(flag.NewFlagSet("gen", flag.ContinueOnError), []string{"-root", outRoot, "-write-manifest", "-verify"}, nil); err != nil {
		t.Fatalf("runGenerator: %v", err)
	}

	if err := verifyManifest(dir); err != nil {
		t.Fatal(err)
	}
	checkRefreshCleanup(t, outRoot)
	files := []string{
		"data_gen.go",
		"codes_gen.go",
		"address/data_gen.go",
		"currency/data_gen.go",
		"currency/codes_gen.go",
		"geo/data_gen.go",
		"group/data_gen.go",
		"group/codes_gen.go",
		"historic/data_gen.go",
		"holidays/data_gen.go",
		"locale/data_gen.go",
		"locale/codes_gen.go",
		"internal/namedata/data_gen.go",
		"phone/data_gen.go",
		"preferences/data_gen.go",
		"search/data_gen.go",
		"sites_gen.go",
		"subdivision/data_gen.go",
		"timezone/data_gen.go",
		"travel/data_gen.go",
	}
	repoRoot := filepath.Join("..", "..")
	checkGeneratedMatch(t, outRoot, repoRoot, files)
}

func TestInvalidRegionAncestry(t *testing.T) {
	for _, regions := range [][]regionDef{
		{{Code: "001", Parent: "999"}},
		{{Code: "001", Parent: "002"}, {Code: "002", Parent: "001"}},
	} {
		if err := emitCountries(filepath.Join(t.TempDir(), "data_gen.go"), nil, regions, nil); err == nil {
			t.Errorf("accepted invalid regions: %+v", regions)
		}
	}
}
