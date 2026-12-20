package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestRoundTripAndTamperDetection(t *testing.T) {
	if err := verifyManifest("data"); err != nil {
		t.Fatalf("verifyManifest(data): %v", err)
	}

	dir := t.TempDir()
	sample := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(sample, []byte("hello choros"), 0o600); err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{"sample.txt": "https://example.com/sample.txt"}
	if err := writeManifest(dir, "v1", "v2", "v3", "v4", sources); err != nil {
		t.Fatalf("writeManifest: %v", err)
	}
	if err := verifyManifest(dir); err != nil {
		t.Fatalf("verifyManifest(temp): %v", err)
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

func TestBuildUpstreamSources(t *testing.T) {
	got := buildUpstreamSources("iso-tag", "cldr-tag", "phone-tag", "tz-tag")
	checks := map[string]string{
		"iso_3166-1.json":                   "iso-tag",
		"cldr_territory_info.json":          "cldr-tag",
		"libphonenumber_phone_metadata.xml": "phone-tag",
		"cldr_territories_pt-PT.json":       "cldr-tag",
		"tz_backward":                       "tz-tag",
	}
	for file, substr := range checks {
		u, ok := got[file]
		if !ok || !bytes.Contains([]byte(u), []byte(substr)) {
			t.Errorf("buildUpstreamSources[%q] = (%q, %v), want substring %q", file, u, ok, substr)
		}
	}
	if len(got) != 21+len(supportedNameLocales) {
		t.Errorf("buildUpstreamSources count = %d, want %d", len(got), 21+len(supportedNameLocales))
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
	outRoot := t.TempDir()
	pkgs := []string{
		"address", "currency", "geo", "group", "historic", "holidays",
		"locale", "names", "phone", "preferences", "subdivision", "timezone", "travel",
	}
	for _, pkg := range pkgs {
		if err := os.MkdirAll(filepath.Join(outRoot, pkg), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := runGenerator(outRoot, "data"); err != nil {
		t.Fatalf("runGenerator: %v", err)
	}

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
		"names/data_gen.go",
		"phone/data_gen.go",
		"preferences/data_gen.go",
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
