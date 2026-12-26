package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// parseZone1970 parses internal/gen/data/zone1970.tab into both the full list of IANA
// timezones and the primary ISO 6709 coordinates per ISO 3166-1 alpha-2 country code.
func parseZone1970(dataDir string) ([]genZone, map[string]coordPair, error) {
	f, err := os.Open(filepath.Join(dataDir, "zone1970.tab"))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var zones []genZone
	coords := make(map[string]coordPair)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		ccList := strings.Split(fields[0], ",")
		var countries []string
		for _, cc := range ccList {
			cc = strings.TrimSpace(cc)
			if cc != "" {
				countries = append(countries, cc)
			}
		}
		c, err := parseISO6709(fields[1])
		if err != nil {
			continue
		}
		for _, cc := range countries {
			if _, exists := coords[cc]; !exists {
				coords[cc] = c
			}
		}
		comment := ""
		if len(fields) >= 4 {
			comment = strings.TrimSpace(fields[3])
		}
		zones = append(zones, genZone{
			ID:        strings.TrimSpace(fields[2]),
			Countries: countries,
			Lat:       c.Lat,
			Lon:       c.Lon,
			Comment:   comment,
		})
	}
	return zones, coords, scanner.Err()
}

// parseISO6709 parses ±DDMM±DDDMM or ±DDMMSS±DDDMMSS into decimal degrees.
func parseISO6709(s string) (coordPair, error) {
	if len(s) < 11 {
		return coordPair{}, fmt.Errorf("short iso6709: %q", s)
	}
	// Find second sign (+/-) after index 0.
	splitIdx := -1
	for i := 1; i < len(s); i++ {
		if s[i] == '+' || s[i] == '-' {
			splitIdx = i
			break
		}
	}
	if splitIdx < 0 {
		return coordPair{}, fmt.Errorf("invalid iso6709: %q", s)
	}
	lat, err := parseDMS(s[:splitIdx], true)
	if err != nil {
		return coordPair{}, err
	}
	lon, err := parseDMS(s[splitIdx:], false)
	if err != nil {
		return coordPair{}, err
	}
	return coordPair{Lat: lat, Lon: lon}, nil
}
func parseDMS(s string, isLat bool) (float64, error) {
	if len(s) == 0 {
		return 0, fmt.Errorf("invalid dms %q", s)
	}
	sign := 1.0
	if s[0] == '-' {
		sign = -1.0
	}
	digits := s[1:]
	degLen := 3
	if isLat {
		degLen = 2
	}
	if len(digits) < degLen+2 {
		return 0, fmt.Errorf("invalid dms %q", s)
	}
	deg, err := strconv.Atoi(digits[:degLen])
	if err != nil {
		return 0, err
	}
	min, err := strconv.Atoi(digits[degLen : degLen+2])
	if err != nil {
		return 0, err
	}
	sec := 0
	if len(digits) >= degLen+4 {
		sec, err = strconv.Atoi(digits[degLen+2 : degLen+4])
		if err != nil {
			return 0, err
		}
	}
	val := sign * (float64(deg) + float64(min)/60.0 + float64(sec)/3600.0)
	return math.Round(val*10000) / 10000, nil
}

// parseTZBackward parses IANA tzdb's backward file and returns a map of legacy alias
// names to canonical zone1970.tab zone IDs.
func parseTZBackward(dataDir string, canonicalZones map[string]bool) (map[string]string, error) {
	path := filepath.Join(dataDir, "tz_backward")
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	rawLinks := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "Link" {
			continue
		}
		target, linkName := fields[1], fields[2]
		if target != "" && linkName != "" && target != linkName {
			rawLinks[linkName] = target
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	resolved := make(map[string]string, len(rawLinks))
	for linkName := range rawLinks {
		if canonicalZones[linkName] {
			continue
		}
		cur := linkName
		for range 8 {
			next, ok := rawLinks[cur]
			if !ok {
				break
			}
			cur = next
			if canonicalZones[cur] {
				resolved[linkName] = cur
				break
			}
		}
	}
	return resolved, nil
}

type genWindowsZones struct {
	DefaultToIANA   map[string]string
	TerritoryToIANA map[string]string
	IANAToWindows   map[string]string
}

// parseCLDRWindowsZones parses internal/gen/data/cldr_windows_zones.json and maps
// Windows timezone names to canonical IANA zone IDs (plus Etc/UTC for UTC).
func parseCLDRWindowsZones(dataDir string, canonicalZones map[string]bool, aliases map[string]string) (genWindowsZones, error) {
	path := filepath.Join(dataDir, "cldr_windows_zones.json")
	var raw struct {
		Supplemental struct {
			WindowsZones struct {
				MapTimezones []struct {
					MapZone struct {
						Other     string `json:"_other"`
						Type      string `json:"_type"`
						Territory string `json:"_territory"`
					} `json:"mapZone"`
				} `json:"mapTimezones"`
			} `json:"windowsZones"`
		} `json:"supplemental"`
	}
	if err := readJSONFile(path, &raw); err != nil {
		return genWindowsZones{}, err
	}
	resolve := func(tok string) (string, bool) {
		if canonicalZones[tok] {
			return tok, true
		}
		if mapped, ok := aliases[tok]; ok && canonicalZones[mapped] {
			return mapped, true
		}
		if tok == "Etc/UTC" || tok == "UTC" {
			return "Etc/UTC", true
		}
		return "", false
	}

	out := genWindowsZones{
		DefaultToIANA:   make(map[string]string),
		TerritoryToIANA: make(map[string]string),
		IANAToWindows:   make(map[string]string),
	}
	entries := raw.Supplemental.WindowsZones.MapTimezones
	// First pass: golden "001" mappings establish defaults for both directions.
	for _, entry := range entries {
		mz := entry.MapZone
		if mz.Other == "" || mz.Territory != "001" {
			continue
		}
		for tok := range strings.FieldsSeq(mz.Type) {
			if canon, ok := resolve(tok); ok {
				if _, exists := out.DefaultToIANA[mz.Other]; !exists {
					out.DefaultToIANA[mz.Other] = canon
				}
				if _, exists := out.IANAToWindows[canon]; !exists {
					out.IANAToWindows[canon] = mz.Other
				}
			}
		}
	}
	// Second pass: territory-specific overrides and reverse mappings for secondary zones.
	for _, entry := range entries {
		mz := entry.MapZone
		if mz.Other == "" || mz.Territory == "" || mz.Territory == "001" {
			continue
		}
		for tok := range strings.FieldsSeq(mz.Type) {
			canon, ok := resolve(tok)
			if !ok {
				continue
			}
			if _, exists := out.DefaultToIANA[mz.Other]; !exists {
				out.DefaultToIANA[mz.Other] = canon
			}
			key := mz.Other + "|" + mz.Territory
			if _, exists := out.TerritoryToIANA[key]; !exists && canon != out.DefaultToIANA[mz.Other] {
				out.TerritoryToIANA[key] = canon
			}
			if _, exists := out.IANAToWindows[canon]; !exists {
				out.IANAToWindows[canon] = mz.Other
			}
		}
	}
	return out, nil
}
