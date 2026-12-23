package search

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
)

type currencyEntry struct {
	code   currency.Code
	active bool
	labels labelSet
}

type currencyCatalog struct {
	entries       []currencyEntry
	bySymbol      map[string][]currency.Code
	bySymbolLower map[string][]currency.Code
}

var currenciesIndex = lazy.Value[currencyCatalog]{Build: func() currencyCatalog {
	locales := names.SupportedLocales()
	cat := currencyCatalog{
		bySymbol:      make(map[string][]currency.Code),
		bySymbolLower: make(map[string][]currency.Code),
	}
	addSymbol := func(sym string, code currency.Code) {
		if sym == "" {
			return
		}
		if !slices.Contains(cat.bySymbol[sym], code) {
			cat.bySymbol[sym] = append(cat.bySymbol[sym], code)
		}
		lower := strings.ToLower(sym)
		if !slices.Contains(cat.bySymbolLower[lower], code) {
			cat.bySymbolLower[lower] = append(cat.bySymbolLower[lower], code)
		}
	}
	for c := range currency.AllSeq() {
		item := currencyEntry{
			code:   c.Code,
			labels: make(labelSet, 0, len(locales)),
			active: len(c.Countries) > 0,
		}
		add := item.labels.add
		add(c.Name)
		for _, lang := range locales {
			if localized, ok := names.Currency(c.Code, lang); ok {
				add(localized)
			}
		}
		cat.entries = append(cat.entries, item)
		addSymbol(c.Symbol, c.Code)
		for _, lang := range locales {
			if sym, ok := names.CurrencySymbol(c.Code, lang); ok {
				addSymbol(sym, c.Code)
			}
		}
	}
	sortCodes := func(m map[string][]currency.Code) {
		for sym, codes := range m {
			slices.SortFunc(codes, func(a, b currency.Code) int {
				aCount := len(currency.CountriesFor(a))
				bCount := len(currency.CountriesFor(b))
				if aCount != bCount {
					return cmp.Compare(bCount, aCount)
				}
				return cmp.Compare(a, b)
			})
			m[sym] = codes
		}
	}
	sortCodes(cat.bySymbol)
	sortCodes(cat.bySymbolLower)
	return cat
}}

// Currencies returns a fresh, deduplicated slice of ISO 4217 currencies matching
// query. Exact 3-letter alpha codes, 3-digit numeric codes, and currency symbols
// (exact case first, then case-insensitive, ordered by country adoption count
// descending then code) take precedence over text. Text matches search English
// ISO 4217 names and all 26 CLDR locales, ranked by exact, prefix, word prefix,
// substring, and one-edit typo (for queries of at least four letters). Ties
// prefer active currencies, then sort by currency code.
func Currencies(query string) []currency.Currency {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if len(raw) == 3 {
		if raw[0] >= '0' && raw[0] <= '9' {
			if c, ok := currency.ByNumeric(raw); ok {
				return []currency.Currency{c}
			}
		} else if c, ok := currency.ByCode(currency.Code(raw)); ok {
			return []currency.Currency{c}
		}
	}
	cat := currenciesIndex.Get()
	codes := cat.bySymbol[raw]
	if len(codes) == 0 {
		codes = cat.bySymbolLower[strings.ToLower(raw)]
	}
	if len(codes) > 0 {
		out := make([]currency.Currency, 0, len(codes))
		for _, code := range codes {
			if c, ok := currency.ByCode(code); ok {
				out = append(out, c)
			}
		}
		return out
	}

	q := normalize(raw)
	if q == "" {
		return nil
	}
	type hit struct {
		code   currency.Code
		active bool
		rank   int
	}
	var hits []hit
	matcher := newMatcher(q)
	for _, item := range cat.entries {
		best := matcher.best(item.labels)
		if best != noMatch {
			hits = append(hits, hit{item.code, item.active, best})
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.SortFunc(hits, func(a, b hit) int {
		if c := cmp.Compare(a.rank, b.rank); c != 0 {
			return c
		}
		if a.active != b.active {
			if a.active {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.code, b.code)
	})
	out := make([]currency.Currency, 0, len(hits))
	for _, h := range hits {
		c, _ := currency.ByCode(h.code)
		out = append(out, c)
	}
	return out
}

type subdivisionEntry struct {
	code   subdivision.Code
	labels labelSet
}

type subdivisionCatalog struct {
	all       []subdivisionEntry
	byCountry map[choros.Alpha2][]subdivisionEntry
}

var subdivisionsIndex = lazy.Value[subdivisionCatalog]{Build: func() subdivisionCatalog {
	cat := subdivisionCatalog{
		byCountry: make(map[choros.Alpha2][]subdivisionEntry),
	}
	byCodeIdx := make(map[subdivision.Code]int)
	for s := range subdivision.AllSeq() {
		item := subdivisionEntry{code: s.Code}
		add := item.labels.add
		add(s.Name)
		// Split bracketed alternate names such as "Catalunya [Cataluña]".
		if before, rest, ok := strings.Cut(s.Name, "["); ok {
			add(before)
			if alt, _, ok := strings.Cut(rest, "]"); ok {
				add(alt)
			}
		}
		// Add leading name before comma qualifiers such as "Madrid, Comunidad de".
		if before, _, ok := strings.Cut(s.Name, ","); ok {
			add(before)
		}
		byCodeIdx[s.Code] = len(cat.all)
		cat.all = append(cat.all, item)
		cat.byCountry[s.Country] = append(cat.byCountry[s.Country], item)
	}
	// Enrich with libaddressinput local and Latin subdivision names (e.g. JP-13 -> "Tokyo", "東京都").
	for c := range choros.AllSeq() {
		subs := address.Subdivisions(c.Alpha2)
		if len(subs) == 0 {
			continue
		}
		for _, as := range subs {
			if as.Code == "" {
				continue
			}
			idx, ok := byCodeIdx[as.Code]
			if !ok {
				continue
			}
			add := cat.all[idx].labels.add
			add(as.Name)
			add(as.LatinName)
		}
	}
	// Sync per-country slices with enriched label lists.
	for _, entries := range cat.byCountry {
		for i := range entries {
			entries[i] = cat.all[byCodeIdx[entries[i].code]]
		}
	}
	return cat
}}

// Subdivisions returns a fresh, deduplicated slice of ISO 3166-2 subdivisions
// matching query. When countries are provided, results are restricted to those
// countries and local subdivision suffixes (such as "CA" with choros.US or "SP"
// with choros.BR) match directly. Exact ISO 3166-2 codes take precedence over
// text. Text matches rank by exact label, prefix, word prefix, substring, and
// one-edit typo (for queries of at least four letters). Ties sort by code.
func Subdivisions(query string, countries ...choros.Alpha2) []subdivision.Subdivision {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}

	var filter []choros.Alpha2
	if len(countries) > 0 {
		for _, c := range countries {
			norm := c
			if !norm.IsValid() {
				norm = choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(c))))
			}
			if norm.IsValid() && !slices.Contains(filter, norm) {
				filter = append(filter, norm)
			}
		}
		if len(filter) == 0 {
			return nil
		}
	}

	if s, ok := subdivision.ByCode(subdivision.Code(raw)); ok {
		if len(filter) == 0 || slices.Contains(filter, s.Country) {
			return []subdivision.Subdivision{s}
		}
		return nil
	}

	if len(filter) > 0 && !strings.Contains(raw, "-") {
		upper := textfold.UpperASCII(raw)
		var exactSuffix []subdivision.Subdivision
		for _, c := range filter {
			if s, ok := subdivision.ByCode(subdivision.Code(string(c) + "-" + upper)); ok {
				exactSuffix = append(exactSuffix, s)
			}
		}
		if len(exactSuffix) > 0 {
			slices.SortFunc(exactSuffix, func(a, b subdivision.Subdivision) int {
				return cmp.Compare(a.Code, b.Code)
			})
			return exactSuffix
		}
	}

	q := normalize(raw)
	if q == "" {
		return nil
	}

	cat := subdivisionsIndex.Get()
	var pool []subdivisionEntry
	if len(filter) == 0 {
		pool = cat.all
	} else if len(filter) == 1 {
		pool = cat.byCountry[filter[0]]
	} else {
		for _, c := range filter {
			pool = append(pool, cat.byCountry[c]...)
		}
	}

	type hit struct {
		code subdivision.Code
		rank int
	}
	var hits []hit
	matcher := newMatcher(q)
	for _, item := range pool {
		best := matcher.best(item.labels)
		if best != noMatch {
			hits = append(hits, hit{item.code, best})
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.code, b.code))
	})
	out := make([]subdivision.Subdivision, 0, len(hits))
	for _, h := range hits {
		s, _ := subdivision.ByCode(h.code)
		out = append(out, s)
	}
	return out
}

type tzEntry struct {
	id        timezone.ID
	countries []choros.Alpha2
	labels    labelSet
}

type tzCatalog struct {
	entries       []tzEntry
	countryLabels map[choros.Alpha2]labelSet
}

func addZoneLabels(dst *labelSet, id string) {
	add := func(label string) {
		dst.add(strings.ReplaceAll(label, "_", " "))
	}
	add(id)
	parts := strings.Split(id, "/")
	if len(parts) >= 2 {
		add(parts[len(parts)-1])
	}
	if len(parts) >= 3 {
		add(parts[len(parts)-2] + " " + parts[len(parts)-1])
	}
}

var timezonesIndex = lazy.Value[tzCatalog]{Build: func() tzCatalog {
	countryIdx := index.Get()
	cLabels := make(map[choros.Alpha2]labelSet, len(countryIdx))
	for _, item := range countryIdx {
		cLabels[item.code] = item.labels
	}

	cat := tzCatalog{
		countryLabels: cLabels,
	}
	locales := names.SupportedLocales()
	for z := range timezone.AllSeq() {
		item := tzEntry{
			id:        z.ID,
			countries: z.Countries,
		}
		addZoneLabels(&item.labels, string(z.ID))
		for _, alias := range timezone.Aliases(z.ID) {
			addZoneLabels(&item.labels, alias)
		}
		// Cities derived from the ID repeat a label added above. Skip them
		// before normalization.
		derived := string(z.ID[strings.LastIndexByte(string(z.ID), '/')+1:])
		derived = strings.ReplaceAll(derived, "_", " ")
		for _, lang := range locales {
			if city, ok := names.TimezoneCity(z.ID, lang); ok && city != derived {
				item.labels.add(city)
			}
		}
		item.labels.add(z.Comment)
		cat.entries = append(cat.entries, item)
	}
	return cat
}}

// Timezones returns a fresh, deduplicated slice of canonical IANA timezones
// matching query. Exact canonical IDs and legacy IANA backward aliases (such as
// "Asia/Calcutta" or "US/Eastern", case-insensitive) take precedence over text.
// Text matches search zone cities, full IDs, legacy aliases, zone comments, and
// (at secondary priority) localized country names across all 26 CLDR locales.
// Ties sort by canonical timezone ID.
func Timezones(query string) []timezone.Zone {
	raw := strings.TrimSpace(query)
	if raw == "" {
		return nil
	}
	if z, ok := timezone.Resolve(raw); ok {
		return []timezone.Zone{z}
	}
	cat := timezonesIndex.Get()

	q := normalize(raw)
	if q == "" {
		return nil
	}
	type hit struct {
		id   timezone.ID
		rank int
	}
	var hits []hit
	matcher := newMatcher(q)
	const secondaryOffset = noMatch
	for _, item := range cat.entries {
		best := matcher.best(item.labels)
		if best == noMatch {
			secondary := noMatch
			for _, c := range item.countries {
				secondary = min(secondary, matcher.best(cat.countryLabels[c]))
				if secondary == 0 {
					break
				}
			}
			best = secondaryOffset + secondary
		}
		if best < noMatch*2 {
			hits = append(hits, hit{item.id, best})
		}
	}
	if len(hits) == 0 {
		return nil
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.id, b.id))
	})
	out := make([]timezone.Zone, 0, len(hits))
	for _, h := range hits {
		z, _ := timezone.ByID(h.id)
		out = append(out, z)
	}
	return out
}
