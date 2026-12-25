// Package search provides ranked, typo-tolerant lookup across countries,
// subdivisions, currencies, IANA timezones, languages, scripts, and geopolitical
// groups using identifiers, symbols, aliases, native endonyms, and localized
// CLDR names from choros/names.
package search

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/namedata"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Build once on the first text query. Identifier lookups use the root indexes.
var index = lazy.Value[[]labeledEntry[choros.Alpha2]]{Build: func() []labeledEntry[choros.Alpha2] {
	locales := namedata.SupportedLocales
	out := make([]labeledEntry[choros.Alpha2], 0, 260)
	idx := make(map[choros.Alpha2]int, 260)
	for c := range choros.AllSeq() {
		item := labeledEntry[choros.Alpha2]{code: c.Alpha2, labels: make(labelSet, 0, len(locales))}
		add := item.labels.add
		add(c.Name)
		add(c.OfficialName)
		add(c.Demonym)
		for _, alias := range c.Aliases {
			add(alias)
		}
		idx[c.Alpha2] = len(out)
		out = append(out, item)
	}
	addCountry := func(code choros.Alpha2, name, short, variant string) {
		if i, ok := idx[code]; ok {
			out[i].labels.add(name)
			out[i].labels.add(short)
			out[i].labels.add(variant)
		}
	}
	for _, row := range namedata.NativeCountries {
		addCountry(row.Key, row.Value, "", "")
	}
	for _, loc := range namedata.CountriesByLocale {
		for _, row := range loc.Rows {
			alt := row.Value.Alt
			if alt == nil {
				addCountry(row.Key, row.Value.Name, "", "")
			} else {
				addCountry(row.Key, row.Value.Name, alt.Short, alt.Variant)
			}
		}
	}
	return out
}}

func exact(s string) []choros.Country {
	if strings.HasPrefix(s, ".") {
		if c, ok := choros.ByTLD(s); ok {
			return []choros.Country{c}
		}
		return nil
	}
	switch len(s) {
	case 2:
		if c, ok := choros.ByAlpha2(choros.Alpha2(s)); ok {
			return []choros.Country{c}
		}
	case 3:
		if s[0] >= '0' && s[0] <= '9' {
			if c, ok := choros.ByNumeric(choros.Numeric(s)); ok {
				return []choros.Country{c}
			}
			return nil
		}
		var matches []choros.Country
		var extras []choros.Country
		if c, ok := choros.ByAlpha3(choros.Alpha3(s)); ok {
			matches = append(matches, c)
		}
		addExtra := func(c choros.Country, ok bool) {
			if !ok {
				return
			}
			if len(matches) > 0 && matches[0].Alpha2 == c.Alpha2 {
				return
			}
			if slices.ContainsFunc(extras, func(e choros.Country) bool { return e.Alpha2 == c.Alpha2 }) {
				return
			}
			extras = append(extras, c)
		}
		addExtra(choros.ByIOC(s))
		addExtra(choros.ByFIFA(s))
		if len(extras) > 1 {
			slices.SortFunc(extras, func(a, b choros.Country) int { return cmp.Compare(a.Alpha2, b.Alpha2) })
		}
		matches = append(matches, extras...)
		if len(matches) > 0 {
			return matches
		}
	case 8:
		a, n := utf8.DecodeRuneInString(s)
		b, _ := utf8.DecodeRuneInString(s[n:])
		const regionalA = '🇦'
		if a >= regionalA && a < regionalA+26 && b >= regionalA && b < regionalA+26 {
			if c, ok := choros.ByAlpha2(choros.Alpha2(string([]rune{'A' + a - regionalA, 'A' + b - regionalA}))); ok {
				return []choros.Country{c}
			}
		}
	}
	return nil
}

// Countries returns a fresh, deduplicated slice. Exact ISO alpha and numeric
// codes, IOC/FIFA codes, .ccTLDs, flags and +calling codes take precedence over
// text. Text matches rank by exact label, prefix, word prefix, substring and
// finally one edit (including adjacent transpositions) for queries of at least
// four letters. Ties sort by alpha-2 code. Empty or unmatched queries return nil.
func Countries(query string) []choros.Country {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if strings.HasPrefix(raw, "+") {
		matches := choros.ByCallingCode(choros.CallingCode(raw))
		slices.SortFunc(matches, func(a, b choros.Country) int { return cmp.Compare(a.Alpha2, b.Alpha2) })
		return matches
	}
	if matches := exact(raw); len(matches) > 0 {
		return matches
	}
	q := textfold.Words(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, index.Get(), cmp.Compare[choros.Alpha2], choros.ByAlpha2)
}

const noMatch = 5

func rank(q, word, label string, length int) int {
	switch {
	case label == q:
		return 0
	case strings.HasPrefix(label, q):
		return 1
	case length >= 2 && strings.Contains(label, word):
		return 2
	case length >= 3 && strings.Contains(label, q):
		return 3
	case length >= 4 && oneEdit(q, label):
		return 4
	}
	return noMatch
}

// oneEdit compares UTF-8 strings in linear time without a distance matrix.
// Skip the common prefix, try each possible edit and compare the suffix.
func oneEdit(a, b string) bool {
	if len(a) > len(b)+utf8.UTFMax || len(b) > len(a)+utf8.UTFMax {
		return false
	}
	for a != "" && b != "" {
		x, i := utf8.DecodeRuneInString(a)
		y, j := utf8.DecodeRuneInString(b)
		if x != y {
			if a[i:] == b[j:] || a[i:] == b || a == b[j:] {
				return true
			}
			u, k := utf8.DecodeRuneInString(a[i:])
			v, l := utf8.DecodeRuneInString(b[j:])
			return k > 0 && l > 0 && x == v && y == u && a[i+k:] == b[j+l:]
		}
		a, b = a[i:], b[j:]
	}
	return utf8.RuneCountInString(a)+utf8.RuneCountInString(b) == 1
}

type label struct {
	text string
	mask uint64
}

type labelSet []label

func (labels *labelSet) add(raw string) {
	if raw == "" {
		return
	}
	s := textfold.Words(raw)
	if s == "" {
		return
	}
	l := label{s, textfold.RuneMask(s)}
	if !slices.Contains(*labels, l) {
		*labels = append(*labels, l)
	}
}

type matcher struct {
	q, word string
	length  int
	mask    uint64
}

func newMatcher(q string) matcher {
	return matcher{q, " " + q, utf8.RuneCountInString(q), textfold.RuneMask(q)}
}

func (m *matcher) best(labels labelSet) int {
	best := noMatch
	for _, l := range labels {
		missing := m.mask &^ l.mask
		if missing != 0 && (m.length < 4 || missing&(missing-1) != 0) {
			continue
		}
		best = min(best, rank(m.q, m.word, l.text, m.length))
		if best == 0 {
			break
		}
	}
	return best
}
