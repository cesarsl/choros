package search

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
)

type labeledEntry[K ~string] struct {
	code   K
	labels labelSet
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
	matcher := newMatcher(q)
	for _, item := range entries {
		best := matcher.best(item.labels)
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

var languagesIndex = lazy.Value[[]labeledEntry[locale.LanguageCode]]{Build: func() []labeledEntry[locale.LanguageCode] {
	locales := names.SupportedLocales()
	var out []labeledEntry[locale.LanguageCode]
	for l := range locale.AllLanguagesSeq() {
		item := labeledEntry[locale.LanguageCode]{code: l.Code}
		item.labels.add(l.Name)
		if native, ok := names.NativeLanguage(l.Code); ok {
			item.labels.add(native)
		}
		for _, loc := range locales {
			if localized, ok := names.Language(l.Code, loc); ok {
				item.labels.add(localized)
			}
		}
		out = append(out, item)
	}
	return out
}}

// Languages returns a fresh, deduplicated slice of ISO 639 languages matching
// query. Exact ISO 639-1/2/3 codes take precedence over text. Text matches
// search English names, native endonyms, and all 26 CLDR locales, ranked by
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
	return rankLabeled(q, languagesIndex.Get(), func(a, b locale.LanguageCode) int {
		if c := cmp.Compare(len(a), len(b)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	}, locale.ByLanguage)
}

var scriptsIndex = lazy.Value[[]labeledEntry[locale.ScriptCode]]{Build: func() []labeledEntry[locale.ScriptCode] {
	locales := names.SupportedLocales()
	var out []labeledEntry[locale.ScriptCode]
	for s := range locale.AllScriptsSeq() {
		item := labeledEntry[locale.ScriptCode]{code: s.Code}
		item.labels.add(s.Name)
		for _, loc := range locales {
			if localized, ok := names.Script(s.Code, loc); ok {
				item.labels.add(localized)
			}
		}
		out = append(out, item)
	}
	return out
}}

// Scripts returns a fresh, deduplicated slice of ISO 15924 scripts matching
// query. Exact 4-letter script codes take precedence over text. Text matches
// search English names and all 26 CLDR locales, ranked by exact, prefix, word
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
	return rankLabeled(q, scriptsIndex.Get(), cmp.Compare[locale.ScriptCode], locale.ByScript)
}

var groupsIndex = lazy.Value[[]labeledEntry[group.Code]]{Build: func() []labeledEntry[group.Code] {
	locales := names.SupportedLocales()
	var out []labeledEntry[group.Code]
	for g := range group.AllSeq() {
		item := labeledEntry[group.Code]{code: g.Code}
		item.labels.add(string(g.Code))
		item.labels.add(g.Name)
		item.labels.add(string(g.Category))
		for _, loc := range locales {
			if localized, ok := names.Group(g.Code, loc); ok && localized != g.Name {
				item.labels.add(localized)
			}
		}
		out = append(out, item)
	}
	return out
}}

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
	return rankLabeled(q, groupsIndex.Get(), cmp.Compare[group.Code], group.ByCode)
}
