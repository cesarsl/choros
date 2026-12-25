package search

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/namedata"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/locale"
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
	out := make([]labeledEntry[locale.LanguageCode], 0, 8000)
	slab := make([]label, 0, 8000)
	for l := range locale.AllLanguagesSeq() {
		out = append(out, labeledEntry[locale.LanguageCode]{code: l.Code})
		if s := textfold.Words(l.Name); s != "" {
			slab = append(slab, label{s, textfold.RuneMask(s)})
		} else {
			slab = append(slab, label{})
		}
	}
	for i := range out {
		if slab[i].text != "" {
			out[i].labels = slab[i : i+1 : i+1]
		}
	}
	add := func(code locale.LanguageCode, value string) {
		if i, ok := slices.BinarySearchFunc(out, code, func(entry labeledEntry[locale.LanguageCode], key locale.LanguageCode) int {
			return cmp.Compare(entry.code, key)
		}); ok {
			out[i].labels.add(value)
		}
	}
	for _, row := range namedata.NativeLanguages {
		add(row.Key, row.Value)
	}
	for _, loc := range namedata.LanguagesByLocale {
		for _, row := range loc.Rows {
			add(row.Key, row.Value)
		}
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
	q := textfold.Words(raw)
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
	out := make([]labeledEntry[locale.ScriptCode], 0, 240)
	slab := make([]label, 0, 240)
	for sc := range locale.AllScriptsSeq() {
		out = append(out, labeledEntry[locale.ScriptCode]{code: sc.Code})
		if norm := textfold.Words(sc.Name); norm != "" {
			slab = append(slab, label{norm, textfold.RuneMask(norm)})
		} else {
			slab = append(slab, label{})
		}
	}
	for i := range out {
		if slab[i].text != "" {
			out[i].labels = slab[i : i+1 : i+1]
		}
	}
	for _, loc := range namedata.ScriptsByLocale {
		for _, row := range loc.Rows {
			if i, ok := slices.BinarySearchFunc(out, row.Key, func(entry labeledEntry[locale.ScriptCode], key locale.ScriptCode) int {
				return cmp.Compare(entry.code, key)
			}); ok {
				out[i].labels.add(row.Value)
			}
		}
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
	q := textfold.Words(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, scriptsIndex.Get(), cmp.Compare[locale.ScriptCode], locale.ByScript)
}

// Groups returns a fresh, deduplicated slice of geopolitical and economic groups
// matching query. Exact group codes (e.g. "EU", "MERCOSUR") take precedence over
// text. Text matches search codes, English names, categories, and localized names
// (from CLDR for EU, EZ and UN, and reviewed Wikidata labels for other groups),
// ranked by exact, prefix, word prefix, substring, and one-edit typo (for queries
// of at least four letters).
func Groups(query string) []group.Group {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if g, ok := group.ByCode(group.Code(raw)); ok {
		return []group.Group{g}
	}
	q := textfold.Words(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, groupLabels, cmp.Compare[group.Code], group.ByCode)
}
