package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddEnglishGroupNames(t *testing.T) {
	byLocale := map[string]map[string]string{
		"en": {"EU": "CLDR name"},
		"pt": {"EU": "União Europeia"},
	}
	addEnglishGroupNames(byLocale)
	if got := byLocale["en"]["EU"]; got != "CLDR name" {
		t.Errorf("EU = %q, want the CLDR name to take precedence", got)
	}
	for _, g := range curatedGroups {
		if byLocale["en"][g.Code] == "" {
			t.Errorf("%s: missing English name", g.Code)
		}
	}
	if len(byLocale["pt"]) != 1 {
		t.Errorf("pt gained English names: %v", byLocale["pt"])
	}
}

func writeWikidataSnapshot(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, wikidataGroupNamesFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestAddWikidataGroupNames(t *testing.T) {
	dir := writeWikidataSnapshot(t, `{"groups": {
		"EU": {"labels": {"pt": "União Europeia (Wikidata)"}},
		"G7": {"labels": {"pt": "G7", "pt-PT": "G7"}},
		"NATO": {"labels": {"de": "Nordatlantikvertragsorganisation"}}
	}}`)
	byLocale := map[string]map[string]string{
		"pt": {"EU": "União Europeia"},
	}
	if err := addWikidataGroupNames(dir, []string{"de", "pt", "pt-PT"}, byLocale); err != nil {
		t.Fatal(err)
	}
	if got := byLocale["pt"]["EU"]; got != "União Europeia" {
		t.Errorf("pt EU = %q, want the CLDR name to take precedence", got)
	}
	for _, c := range []struct{ loc, code, want string }{
		{"pt", "G7", "G7"},
		{"pt-PT", "G7", "G7"},
		{"de", "NATO", "Nordatlantikvertragsorganisation"},
	} {
		if got := byLocale[c.loc][c.code]; got != c.want {
			t.Errorf("%s %s = %q, want %q", c.loc, c.code, got, c.want)
		}
	}
}

func TestAddWikidataGroupNamesErrors(t *testing.T) {
	for name, body := range map[string]string{
		"unknown group":      `{"groups": {"XX": {"labels": {"de": "Foo"}}}}`,
		"unsupported locale": `{"groups": {"G7": {"labels": {"xx": "Foo"}}}}`,
		"empty label":        `{"groups": {"G7": {"labels": {"de": ""}}}}`,
		"leading space":      `{"groups": {"G7": {"labels": {"de": " G7"}}}}`,
		"trailing space":     `{"groups": {"G7": {"labels": {"de": "G7 "}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeWikidataSnapshot(t, body)
			if err := addWikidataGroupNames(dir, []string{"de"}, map[string]map[string]string{}); err == nil {
				t.Fatal("want error, got nil")
			}
		})
	}
	t.Run("missing file", func(t *testing.T) {
		if err := addWikidataGroupNames(t.TempDir(), []string{"de"}, map[string]map[string]string{}); err == nil {
			t.Fatal("want error, got nil")
		}
	})
}

func TestWikidataGroupNamesSnapshot(t *testing.T) {
	byLocale := make(map[string]map[string]string)
	if err := addWikidataGroupNames("data", supportedNameLocales, byLocale); err != nil {
		t.Fatal(err)
	}
	total := 0
	covered := make(map[string]bool)
	for _, labels := range byLocale {
		total += len(labels)
		for code := range labels {
			covered[code] = true
		}
	}
	if total != 399 {
		t.Errorf("snapshot has %d labels, want 399", total)
	}
	for _, g := range curatedGroups {
		if g.Code == "EU" || g.Code == "EZ" || g.Code == "UN" {
			continue
		}
		if !covered[g.Code] {
			t.Errorf("%s: no Wikidata label in the snapshot", g.Code)
		}
	}
}
