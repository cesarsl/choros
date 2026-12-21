// Package search provides ranked, typo-tolerant lookup across countries,
// subdivisions, currencies, IANA timezones, languages, scripts, and geopolitical
// groups using identifiers, symbols, aliases, native endonyms, and localized
// CLDR names from choros/names.
package search

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/names"
)

type countryNames struct {
	code   choros.Alpha2
	labels labelSet
}

func normalize(text string) string {
	return strings.Join(strings.FieldsFunc(textfold.Fold(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

// Build once on the first text query. Identifier lookups use the root indexes.
var index = lazy.Value[[]countryNames]{Build: func() []countryNames {
	locales := names.SupportedLocales()
	var out []countryNames
	for c := range choros.AllSeq() {
		item := countryNames{code: c.Alpha2, labels: make(labelSet, 0, len(locales))}
		add := item.labels.add
		add(c.Name)
		add(c.OfficialName)
		add(c.Demonym)
		for _, alias := range c.Aliases {
			add(alias)
		}
		for _, lang := range locales {
			if entry, ok := names.CountryEntry(c.Alpha2, lang); ok {
				add(entry.Name)
				add(entry.Short)
				add(entry.Variant)
			}
		}
		if native, ok := names.NativeCountry(c.Alpha2); ok {
			add(native)
		}
		out = append(out, item)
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
	q := normalize(raw)
	if q == "" {
		return nil
	}
	type hit struct {
		code choros.Alpha2
		rank int
	}
	var hits []hit
	matcher := newMatcher(q)
	for _, item := range index.Get() {
		best := matcher.best(item.labels)
		if best != noMatch {
			hits = append(hits, hit{item.code, best})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
	})
	if len(hits) == 0 {
		return nil
	}
	out := make([]choros.Country, 0, len(hits))
	for _, h := range hits {
		c, _ := choros.ByAlpha2(h.code)
		out = append(out, c)
	}
	return out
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

// A missing rune rules out a substring match. A single edit can remove at
// most one distinct query rune. Collisions only cause extra rank checks.
func runeMask(s string) uint64 {
	var mask uint64
	for _, r := range s {
		mask |= 1 << (r & 63)
	}
	return mask
}

type label struct {
	text string
	mask uint64
}

type labelSet []label

func (labels *labelSet) add(raw string) {
	s := normalize(raw)
	if s == "" {
		return
	}
	l := label{s, runeMask(s)}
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
	return matcher{q, " " + q, utf8.RuneCountInString(q), runeMask(q)}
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
