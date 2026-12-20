package search

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/names"
)

type labeledEntry[K ~string] struct {
	code   K
	labels []string
}

func addLabel(labels *[]string, label string) {
	if s := normalize(label); s != "" && !slices.Contains(*labels, s) {
		*labels = append(*labels, s)
	}
}

func rankLabeled[K ~string, T any](
	q string,
	entries []labeledEntry[K],
	less func(a, b K) int,
	fetch func(K) (T, bool),
) []T {
	type hit struct {
		code K
		rank int
	}
	var hits []hit
	length := utf8.RuneCountInString(q)
	word := " " + q
	for _, item := range entries {
		best := noMatch
		for _, label := range item.labels {
			best = min(best, rank(q, word, label, length))
			if best == 0 {
				break
			}
		}
		if best != noMatch {
			hits = append(hits, hit{item.code, best})
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.SortFunc(hits, func(a, b hit) int {
		if c := cmp.Compare(a.rank, b.rank); c != 0 {
			return c
		}
		return less(a.code, b.code)
	})
	out := make([]T, 0, len(hits))
	for _, h := range hits {
		if v, ok := fetch(h.code); ok {
			out = append(out, v)
		}
	}
	return out
}

var languagesIndex = sync.OnceValue(func() []labeledEntry[locale.LanguageCode] {
	locales := names.SupportedLocales()
	var out []labeledEntry[locale.LanguageCode]
	for l := range locale.AllLanguagesSeq() {
		item := labeledEntry[locale.LanguageCode]{code: l.Code}
		addLabel(&item.labels, l.Name)
		if native, ok := names.NativeLanguage(l.Code); ok {
			addLabel(&item.labels, native)
		}
		for _, loc := range locales {
			if localized, ok := names.Language(l.Code, loc); ok {
				addLabel(&item.labels, localized)
			}
		}
		out = append(out, item)
	}
	return out
})

// Languages returns a fresh, deduplicated slice of ISO 639 languages matching
// query. Exact ISO 639-1/2/3 codes take precedence over text. Text matches
// search English names, native endonyms, and all 24 CLDR locales, ranked by
// exact, prefix, word prefix, substring, and one-edit typo (for queries of at
// least four letters). Ties prefer shorter canonical codes, then sort by code.
func Languages(query string) []locale.Language {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if len(raw) == 2 || len(raw) == 3 {
		if l, ok := locale.ByLanguage(locale.LanguageCode(raw)); ok {
			return []locale.Language{l}
		}
	}
	q := normalize(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, languagesIndex(), func(a, b locale.LanguageCode) int {
		if c := cmp.Compare(len(a), len(b)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	}, locale.ByLanguage)
}

var scriptsIndex = sync.OnceValue(func() []labeledEntry[locale.ScriptCode] {
	locales := names.SupportedLocales()
	var out []labeledEntry[locale.ScriptCode]
	for s := range locale.AllScriptsSeq() {
		item := labeledEntry[locale.ScriptCode]{code: s.Code}
		addLabel(&item.labels, s.Name)
		for _, loc := range locales {
			if localized, ok := names.Script(s.Code, loc); ok {
				addLabel(&item.labels, localized)
			}
		}
		out = append(out, item)
	}
	return out
})

// Scripts returns a fresh, deduplicated slice of ISO 15924 scripts matching
// query. Exact 4-letter script codes take precedence over text. Text matches
// search English names and all 24 CLDR locales, ranked by exact, prefix, word
// prefix, substring, and one-edit typo (for queries of at least four letters).
func Scripts(query string) []locale.Script {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if len(raw) == 4 {
		if s, ok := locale.ByScript(locale.ScriptCode(raw)); ok {
			return []locale.Script{s}
		}
	}
	q := normalize(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, scriptsIndex(), cmp.Compare[locale.ScriptCode], locale.ByScript)
}

var groupsIndex = sync.OnceValue(func() []labeledEntry[group.Code] {
	locales := names.SupportedLocales()
	var out []labeledEntry[group.Code]
	for g := range group.AllSeq() {
		item := labeledEntry[group.Code]{code: g.Code}
		addLabel(&item.labels, string(g.Code))
		addLabel(&item.labels, g.Name)
		addLabel(&item.labels, string(g.Category))
		for _, loc := range locales {
			if localized, ok := names.Group(g.Code, loc); ok {
				addLabel(&item.labels, localized)
			}
		}
		out = append(out, item)
	}
	return out
})

// Groups returns a fresh, deduplicated slice of geopolitical and economic groups
// matching query. Exact group codes (e.g. "EU", "MERCOSUR") take precedence over
// text. Text matches search codes, English names, categories, and CLDR localized
// names (for EU, EZ, UN), ranked by exact, prefix, word prefix, substring, and
// one-edit typo (for queries of at least four letters).
func Groups(query string) []group.Group {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if g, ok := group.ByCode(group.Code(raw)); ok {
		return []group.Group{g}
	}
	q := normalize(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, groupsIndex(), cmp.Compare[group.Code], group.ByCode)
}
