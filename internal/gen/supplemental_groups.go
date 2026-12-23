package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

type groupDef struct {
	Code     string
	Name     string
	Category string
	Members  []string // Empty for CLDR-sourced groups (EU, EZ, UN)
}

// curatedGroups defines widely used geopolitical, economic, customs, and regional groupings.
// EU, EZ, and UN membership lists are populated directly from CLDR territoryContainment.json.
//
// Nothing refreshes the other lists. They were last compared with Wikidata and
// news of accessions and withdrawals on 2026-12-23. Update that date after each
// review.
var curatedGroups = []groupDef{
	{Code: "EU", Name: "European Union", Category: "economic"},
	{Code: "EZ", Name: "Eurozone", Category: "economic"},
	{Code: "UN", Name: "United Nations", Category: "political"},
	{
		Code: "EEA", Name: "European Economic Area", Category: "economic",
		Members: []string{
			"AT", "BE", "BG", "CY", "CZ", "DE", "DK", "EE", "ES", "FI",
			"FR", "GR", "HR", "HU", "IE", "IS", "IT", "LI", "LT", "LU",
			"LV", "MT", "NL", "NO", "PL", "PT", "RO", "SE", "SI", "SK",
		},
	},
	{
		Code: "EFTA", Name: "European Free Trade Association", Category: "economic",
		Members: []string{"CH", "IS", "LI", "NO"},
	},
	{
		Code: "SCHENGEN", Name: "Schengen Area", Category: "customs",
		Members: []string{
			"AT", "BE", "BG", "CH", "CZ", "DE", "DK", "EE", "ES", "FI",
			"FR", "GR", "HR", "HU", "IS", "IT", "LI", "LT", "LU", "LV",
			"MT", "NL", "NO", "PL", "PT", "RO", "SE", "SI", "SK",
		},
	},
	{
		Code: "SEPA", Name: "Single Euro Payments Area", Category: "economic",
		Members: []string{
			"AD", "AL", "AT", "BE", "BG", "CH", "CY", "CZ", "DE", "DK",
			"EE", "ES", "FI", "FR", "GB", "GR", "HR", "HU", "IE", "IS",
			"IT", "LI", "LT", "LU", "LV", "MC", "MD", "ME", "MK", "MT",
			"NL", "NO", "PL", "PT", "RO", "RS", "SE", "SI", "SK", "SM", "VA",
		},
	},
	{
		Code: "MERCOSUR", Name: "Southern Common Market (Mercosur)", Category: "economic",
		Members: []string{"AR", "BO", "BR", "PY", "UY"},
	},
	{
		Code: "USMCA", Name: "United States–Mexico–Canada Agreement", Category: "economic",
		Members: []string{"CA", "MX", "US"},
	},
	{
		Code: "ASEAN", Name: "Association of Southeast Asian Nations", Category: "regional",
		Members: []string{"BN", "ID", "KH", "LA", "MM", "MY", "PH", "SG", "TH", "TL", "VN"},
	},
	{
		Code: "G7", Name: "Group of Seven", Category: "economic",
		Members: []string{"CA", "DE", "FR", "GB", "IT", "JP", "US"},
	},
	{
		Code: "G20", Name: "Group of Twenty", Category: "economic",
		Members: []string{
			"AR", "AU", "BR", "CA", "CN", "DE", "FR", "GB", "ID", "IN",
			"IT", "JP", "KR", "MX", "RU", "SA", "TR", "US", "ZA",
		},
	},
	{
		Code: "OECD", Name: "Organisation for Economic Co-operation and Development", Category: "economic",
		Members: []string{
			"AT", "AU", "BE", "CA", "CH", "CL", "CO", "CR", "CZ", "DE",
			"DK", "EE", "ES", "FI", "FR", "GB", "GR", "HU", "IE", "IL",
			"IS", "IT", "JP", "KR", "LT", "LU", "LV", "MX", "NL", "NO",
			"NZ", "PL", "PT", "SE", "SI", "SK", "TR", "US",
		},
	},
	{
		Code: "NATO", Name: "North Atlantic Treaty Organization", Category: "military",
		Members: []string{
			"AL", "BE", "BG", "CA", "CZ", "DE", "DK", "EE", "ES", "FI",
			"FR", "GB", "GR", "HR", "HU", "IS", "IT", "LT", "LU", "LV",
			"ME", "MK", "NL", "NO", "PL", "PT", "RO", "SE", "SI", "SK",
			"TR", "US",
		},
	},
	{
		Code: "BRICS", Name: "BRICS", Category: "economic",
		Members: []string{"AE", "BR", "CN", "EG", "ET", "ID", "IN", "IR", "RU", "ZA"},
	},
	{
		Code: "GCC", Name: "Gulf Cooperation Council", Category: "regional",
		Members: []string{"AE", "BH", "KW", "OM", "QA", "SA"},
	},
	{
		Code: "OPEC", Name: "Organization of the Petroleum Exporting Countries", Category: "economic",
		Members: []string{"CG", "DZ", "GA", "GQ", "IQ", "IR", "KW", "LY", "NG", "SA", "VE"},
	},
	{
		Code: "APEC", Name: "Asia-Pacific Economic Cooperation", Category: "economic",
		Members: []string{
			"AU", "BN", "CA", "CL", "CN", "HK", "ID", "JP", "KR", "MX",
			"MY", "NZ", "PE", "PG", "PH", "RU", "SG", "TH", "TW", "US", "VN",
		},
	},
	{
		Code: "NORDIC", Name: "Nordic Council", Category: "regional",
		Members: []string{"AX", "DK", "FI", "FO", "GL", "IS", "NO", "SE"},
	},
	{
		Code: "BENELUX", Name: "Benelux Union", Category: "regional",
		Members: []string{"BE", "LU", "NL"},
	},
	{
		Code: "V4", Name: "Visegrád Group", Category: "regional",
		Members: []string{"CZ", "HU", "PL", "SK"},
	},
	{
		Code: "CARICOM", Name: "Caribbean Community", Category: "regional",
		Members: []string{
			"AG", "BB", "BS", "BZ", "DM", "GD", "GY", "HT", "JM", "KN",
			"LC", "MS", "SR", "TT", "VC",
		},
	},
	{
		Code: "COMMONWEALTH", Name: "Commonwealth of Nations", Category: "political",
		Members: []string{
			"AG", "AU", "BB", "BD", "BN", "BS", "BW", "BZ", "CA", "CM",
			"CY", "DM", "FJ", "GA", "GB", "GD", "GH", "GM", "GY", "IN",
			"JM", "KE", "KI", "KN", "LC", "LK", "LS", "MT", "MU", "MV",
			"MW", "MY", "MZ", "NA", "NG", "NR", "NZ", "PG", "PK", "RW",
			"SB", "SC", "SG", "SL", "SZ", "TG", "TO", "TT", "TV", "TZ",
			"UG", "VC", "VU", "WS", "ZA", "ZM",
		},
	},
	{
		Code: "AU", Name: "African Union", Category: "regional",
		Members: []string{
			"AO", "BF", "BI", "BJ", "BW", "CD", "CF", "CG", "CI", "CM",
			"CV", "DJ", "DZ", "EG", "EH", "ER", "ET", "GA", "GH", "GM",
			"GN", "GQ", "GW", "KE", "KM", "LR", "LS", "LY", "MA", "MG",
			"ML", "MR", "MU", "MW", "MZ", "NA", "NE", "NG", "RW", "SC",
			"SD", "SL", "SN", "SO", "SS", "ST", "SZ", "TD", "TG", "TN",
			"TZ", "UG", "ZA", "ZM", "ZW",
		},
	},
}

// addEnglishGroupNames fills in curated names for groups without an English
// CLDR name. Existing CLDR names take precedence.
func addEnglishGroupNames(byLocale map[string]map[string]string) {
	en := byLocale["en"]
	for _, g := range curatedGroups {
		if en[g.Code] == "" {
			en[g.Code] = g.Name
		}
	}
}

const (
	wikidataGroupNamesFile = "wikidata_group_names.json"
	wikidataGroupNamesURL  = "https://www.wikidata.org/w/api.php?action=wbgetentities"
)

// addWikidataGroupNames fills in reviewed Wikidata labels (CC0-1.0) for groups
// without a CLDR name. Existing CLDR names take precedence. The snapshot leaves
// out labels rejected in review, so it is not refreshed by -fetch.
func addWikidataGroupNames(dataDir string, locales []string, byLocale map[string]map[string]string) error {
	var snapshot struct {
		Groups map[string]struct {
			Labels map[string]string `json:"labels"`
		} `json:"groups"`
	}
	if err := readJSONFile(filepath.Join(dataDir, wikidataGroupNamesFile), &snapshot); err != nil {
		return err
	}
	for code, g := range snapshot.Groups {
		if !slices.ContainsFunc(curatedGroups, func(def groupDef) bool { return def.Code == code }) {
			return fmt.Errorf("%s: unknown group %q", wikidataGroupNamesFile, code)
		}
		for loc, label := range g.Labels {
			if !slices.Contains(locales, loc) {
				return fmt.Errorf("%s: %s: unsupported locale %q", wikidataGroupNamesFile, code, loc)
			}
			if label == "" || strings.TrimSpace(label) != label {
				return fmt.Errorf("%s: %s: invalid %s label %q", wikidataGroupNamesFile, code, loc, label)
			}
			if byLocale[loc] == nil {
				byLocale[loc] = make(map[string]string)
			}
			if byLocale[loc][code] == "" {
				byLocale[loc][code] = label
			}
		}
	}
	return nil
}
