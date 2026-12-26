package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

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
