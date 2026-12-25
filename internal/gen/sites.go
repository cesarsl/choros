package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

var siteNoSiteReasons = map[string]string{
	"AQ": "governed through the Antarctic Treaty system, with no single government",
	"BW": "official portal certificate fails verification and no other government site was approved",
	"EH": "Non-Self-Governing Territory with unresolved status",
	"ER": "only a ministry site was found",
	"HT": "Prime Minister's site contained injected spam links",
	"KH": "only a ministry site was verified",
	"LA": "only an agency site was verified",
	"LY": "government site was a placeholder",
	"NA": "only an embassy site was verified",
	"NI": "only the official gazette was verified",
	"SY": "only a ministry site was found",
	"TM": "only the state news agency site was verified",
	"TV": "only a ministry site was verified",
	"UG": "State House site contained injected spam links",
}

var siteHTTPExceptions = map[string]bool{
	"KP\x00http://naenara.com.kp/en": true,
	"ZW\x00http://www.zim.gov.zw":    true,
}

type siteRow struct {
	iso2, url, name, wikidataID, reviewedOn, decision, supportingSource, tag string
}

func readSiteCSV(rootDir, name string) ([]siteRow, error) {
	path := filepath.Join(rootDir, "internal", "sites", name)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("read %s: missing header", path)
	}
	indexes := make(map[string]int, len(records[0]))
	for i, field := range records[0] {
		indexes[field] = i
	}
	for _, required := range []string{"iso2"} {
		if _, ok := indexes[required]; !ok {
			return nil, fmt.Errorf("read %s: missing column %q", path, required)
		}
	}
	rows := make([]siteRow, 0, len(records)-1)
	for _, record := range records[1:] {
		value := func(name string) string {
			if i, ok := indexes[name]; ok && i < len(record) {
				return record[i]
			}
			return ""
		}
		rows = append(rows, siteRow{iso2: value("iso2"), url: value("url"), name: value("name"), wikidataID: value("wikidata_id"), reviewedOn: value("reviewed_on"), decision: value("decision"), supportingSource: value("supporting_source"), tag: value("tag")})
	}
	return rows, nil
}

func siteKey(row siteRow) string { return row.iso2 + "\x00" + strings.TrimRight(row.url, "/") }

func validSiteURL(raw string, httpAllowed bool) bool {
	for _, r := range raw {
		if r == '\\' || r < 0x20 || unicode.IsSpace(r) {
			return false
		}
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "https" && !(httpAllowed && u.Scheme == "http") {
		return false
	}
	return u.Hostname() != "" && strings.Contains(u.Hostname(), ".") && u.User == nil
}

var siteLanguageTag = regexp.MustCompile(`^[a-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$`)
var siteWikidataID = regexp.MustCompile(`^Q[1-9][0-9]*$`)

func loadSiteCatalog(rootDir string, validAlpha2 map[string]bool) (map[string]siteRow, map[string][]string, error) {
	decisionsRows, err := readSiteCSV(rootDir, "decisions.csv")
	if err != nil {
		return nil, nil, err
	}
	decisions := make(map[string]string, len(decisionsRows))
	for _, row := range decisionsRows {
		where := row.iso2 + " " + row.url
		if _, err := time.Parse("2006-01-02", row.reviewedOn); err != nil {
			return nil, nil, fmt.Errorf("invalid review date for %s", where)
		}
		if row.decision != "approved" && row.decision != "rejected" && row.decision != "pending" {
			return nil, nil, fmt.Errorf("invalid review decision for %s", where)
		}
		if !validSiteURL(row.supportingSource, false) {
			return nil, nil, fmt.Errorf("invalid supporting source for %s", where)
		}
		key := siteKey(row)
		if _, exists := decisions[key]; exists {
			return nil, nil, fmt.Errorf("duplicate review decision for %s", where)
		}
		decisions[key] = row.decision
	}
	reviewRows, err := readSiteCSV(rootDir, "review.csv")
	if err != nil {
		return nil, nil, err
	}
	logged := make(map[string]bool, len(reviewRows))
	for _, row := range reviewRows {
		key := siteKey(row)
		if logged[key] {
			return nil, nil, fmt.Errorf("review and decision ledgers must list the same URLs once")
		}
		logged[key] = true
	}
	if len(logged) != len(decisions) {
		return nil, nil, fmt.Errorf("review and decision ledgers must list the same URLs once")
	}
	for key := range decisions {
		if !logged[key] {
			return nil, nil, fmt.Errorf("review and decision ledgers must list the same URLs once")
		}
	}

	national, err := readSiteCSV(rootDir, "national.csv")
	if err != nil {
		return nil, nil, err
	}
	territories, err := readSiteCSV(rootDir, "territories.csv")
	if err != nil {
		return nil, nil, err
	}
	sites := make(map[string]siteRow)
	for _, row := range append(national, territories...) {
		code := row.iso2
		if !validAlpha2[code] || sites[code].iso2 != "" || siteNoSiteReasons[code] != "" {
			return nil, nil, fmt.Errorf("unknown, repeated or excluded code %s", code)
		}
		if row.name == "" || !siteWikidataID.MatchString(row.wikidataID) || !validSiteURL(row.url, siteHTTPExceptions[siteKey(row)]) {
			return nil, nil, fmt.Errorf("invalid website for %s", code)
		}
		if decisions[siteKey(row)] != "approved" {
			return nil, nil, fmt.Errorf("website for %s is not approved", code)
		}
		sites[code] = row
	}
	missing := make([]string, 0)
	for code := range validAlpha2 {
		if _, ok := sites[code]; !ok && siteNoSiteReasons[code] == "" {
			missing = append(missing, code)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, nil, fmt.Errorf("select a website or record an exclusion for %v", missing)
	}

	languageRows, err := readSiteCSV(rootDir, "languages.csv")
	if err != nil {
		return nil, nil, err
	}
	languageSets := make(map[string]map[string]bool)
	for _, row := range languageRows {
		if _, ok := sites[row.iso2]; !ok || !siteLanguageTag.MatchString(row.tag) {
			return nil, nil, fmt.Errorf("invalid language tag for %s: %s", row.iso2, row.tag)
		}
		if languageSets[row.iso2] == nil {
			languageSets[row.iso2] = make(map[string]bool)
		}
		languageSets[row.iso2][row.tag] = true
	}
	languages := make(map[string][]string, len(languageSets))
	for code, tags := range languageSets {
		for tag := range tags {
			languages[code] = append(languages[code], tag)
		}
		slices.Sort(languages[code])
	}
	return sites, languages, nil
}

func (g *generation) emitSites() error {
	sites, languages, err := loadSiteCatalog(g.rootDir, g.seenAlpha2)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	emitHeader(&b, "choros", "github.com/tabularium-orbis/choros/internal/table")
	b.WriteString("var countrySites = table.Table[Alpha2, []Website]{\n")
	codes := make([]string, 0, len(sites))
	for code := range sites {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	for _, code := range codes {
		row := sites[code]
		fmt.Fprintf(&b, "\t{Key: %q, Value: []Website{{Name: %q, URL: %q, WikidataID: %q, SecureTransport: %t}}},\n", code, row.name, row.url, row.wikidataID, strings.HasPrefix(row.url, "https:"))
	}
	b.WriteString("}\n\nvar websiteLanguages = table.Table[string, []string]{\n")
	urls := make([]string, 0, len(languages))
	tagsByURL := make(map[string][]string, len(languages))
	for _, code := range codes {
		if tags := languages[code]; len(tags) > 0 {
			url := sites[code].url
			if _, exists := tagsByURL[url]; exists {
				return fmt.Errorf("duplicate website URL %q for language table", url)
			}
			urls = append(urls, url)
			tagsByURL[url] = tags
		}
	}
	slices.Sort(urls)
	for _, url := range urls {
		fmt.Fprintf(&b, "\t{Key: %q, Value: []string{%s}},\n", url, quotedSiteTags(tagsByURL[url]))
	}
	b.WriteString("}\n")
	return writeFormattedGo(filepath.Join(g.rootDir, "sites_gen.go"), b.Bytes())
}

func quotedSiteTags(tags []string) string {
	quoted := make([]string, len(tags))
	for i, tag := range tags {
		quoted[i] = fmt.Sprintf("%q", tag)
	}
	return strings.Join(quoted, ", ")
}
