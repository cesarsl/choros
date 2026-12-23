package consistency_test

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/names"
)

var (
	countryCountRE     = regexp.MustCompile(`(\d+) countries`)
	subdivisionCountRE = regexp.MustCompile(`(\d+) subdivisions`)
	localeCountRE      = regexp.MustCompile(`(\d+) (?:CLDR )?locales`)
	countryListRE      = regexp.MustCompile(`countries \(((?:` + "`?" + `[A-Z]{2}` + "`?" + `(?:, )?)+)\)`)
	codeRE             = regexp.MustCompile(`[A-Z]{2}`)
)

// stringCounts returns every integer that precedes the given pattern in text.
func stringCounts(t *testing.T, re *regexp.Regexp, text string) []int {
	t.Helper()
	var out []int
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse count %q: %v", m[1], err)
		}
		out = append(out, n)
	}
	return out
}

// countryCodeList returns the codes in the first "countries (...)" list in text.
func countryCodeList(text string) []string {
	m := countryListRE.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	return codeRE.FindAllString(m[1], -1)
}

// linesContaining returns the lines of text that contain any of the given words.
func linesContaining(text string, words ...string) string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		for _, w := range words {
			if strings.Contains(line, w) {
				out = append(out, line)
				break
			}
		}
	}
	return strings.Join(out, "\n")
}

func joinedDocComment(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if strings.HasPrefix(line, "package ") {
			break
		}
		if after, ok := strings.CutPrefix(line, "//"); ok {
			lines = append(lines, strings.TrimSpace(after))
		}
	}
	return strings.Join(lines, " ")
}

func TestDocumentedCountsMatchData(t *testing.T) {
	const readme = "../../README.md"
	const holidayDoc = "../../holidays/holidays.go"
	wantCountries := len(holidays.SupportedCountries())
	wantSubdivisions := len(holidays.SupportedSubdivisions())
	wantLocales := len(names.SupportedLocales())

	readmeData, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}
	readmeText := string(readmeData)
	docText := joinedDocComment(t, holidayDoc)

	check := func(source, label string, got []int, want int) {
		t.Helper()
		if len(got) == 0 {
			t.Errorf("%s: no %q count found; update this test if the wording changed", source, label)
		}
		for _, n := range got {
			if n != want {
				t.Errorf("%s states %d %s, but the data has %d; update the count in %s to match holidays/names data", source, n, label, want, source)
			}
		}
	}

	// Scope README counts to the lines that describe each catalog.
	holidayLines := linesContaining(readmeText, "holiday", "Holiday")
	check("README.md", "countries", stringCounts(t, countryCountRE, holidayLines), wantCountries)
	check("README.md", "subdivisions", stringCounts(t, subdivisionCountRE, holidayLines), wantSubdivisions)
	check("README.md", "locales", stringCounts(t, localeCountRE, linesContaining(readmeText, "locale", "CLDR")), wantLocales)
	check("holidays/holidays.go", "countries", stringCounts(t, countryCountRE, docText), wantCountries)
	check("holidays/holidays.go", "subdivisions", stringCounts(t, subdivisionCountRE, docText), wantSubdivisions)

	wantCodes := make([]string, 0, wantCountries)
	for _, c := range holidays.SupportedCountries() {
		wantCodes = append(wantCodes, string(c))
	}
	slices.Sort(wantCodes)
	for _, src := range []struct{ name, text string }{{"README.md", readmeText}, {"holidays/holidays.go", docText}} {
		got := countryCodeList(src.text)
		if got == nil {
			t.Errorf("%s: no country code list found after \"countries (\"", src.name)
			continue
		}
		slices.Sort(got)
		if !slices.Equal(got, wantCodes) {
			t.Errorf("%s country code list = %v, want holidays.SupportedCountries() = %v", src.name, got, wantCodes)
		}
	}
}
