package search

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/namedata"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
)

type currencyCatalog struct {
	entries       []labeledEntry[currency.Code]
	bySymbol      map[string][]currency.Code
	bySymbolLower map[string][]currency.Code
	// order ranks ties: active currencies first, then by code.
	order func(a, b currency.Code) int
}

var currenciesIndex = lazy.Value[currencyCatalog]{Build: func() currencyCatalog {
	cat := currencyCatalog{
		bySymbol:      make(map[string][]currency.Code),
		bySymbolLower: make(map[string][]currency.Code),
	}
	active := make(map[currency.Code]bool)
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
	idx := make(map[currency.Code]int, 180)
	locCap := len(namedata.SupportedLocales)
	for c := range currency.AllSeq() {
		item := labeledEntry[currency.Code]{
			code:   c.Code,
			labels: make(labelSet, 0, locCap),
		}
		item.labels.add(c.Name)
		idx[c.Code] = len(cat.entries)
		cat.entries = append(cat.entries, item)
		active[c.Code] = len(c.Countries) > 0
		addSymbol(c.Symbol, c.Code)
	}
	for _, loc := range namedata.CurrenciesByLocale {
		for _, row := range loc.Rows {
			if i, ok := idx[row.Key]; ok {
				cat.entries[i].labels.add(row.Value)
			}
		}
	}
	for _, loc := range namedata.CurrencySymbolsByLocale {
		for _, row := range loc.Rows {
			if _, ok := idx[row.Key]; ok {
				addSymbol(row.Value, row.Key)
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
	cat.order = func(a, b currency.Code) int {
		if active[a] != active[b] {
			if active[a] {
				return -1
			}
			return 1
		}
		return cmp.Compare(a, b)
	}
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

	q := textfold.Words(raw)
	if q == "" {
		return nil
	}
	return rankLabeled(q, cat.entries, cat.order, currency.ByCode)
}

type subdivisionCatalog struct {
	all       []labeledEntry[subdivision.Code]
	byCountry map[choros.Alpha2][]labeledEntry[subdivision.Code]
}

var subdivisionsIndex = lazy.Value[subdivisionCatalog]{Build: func() subdivisionCatalog {
	extras := make(map[subdivision.Code][]string)
	for c := range choros.AllSeq() {
		for _, as := range address.Subdivisions(c.Alpha2) {
			if as.Code != "" {
				extras[subdivision.Code(as.Code)] = append(extras[subdivision.Code(as.Code)], as.Name, as.LatinName)
			}
		}
	}
	slab := make([]label, 0, 7000)
	cat := subdivisionCatalog{
		all:       make([]labeledEntry[subdivision.Code], 0, 5100),
		byCountry: make(map[choros.Alpha2][]labeledEntry[subdivision.Code], 210),
	}
	bounds := make(map[choros.Alpha2][2]int, 210)
	var scratch [16]label
	var activeCountry choros.Alpha2
	countryStart := 0
	for sub := range subdivision.AllSeq() {
		temp := labeledEntry[subdivision.Code]{code: sub.Code, labels: labelSet(scratch[:0])}
		add := temp.labels.add
		add(sub.Name)
		if before, rest, ok := strings.Cut(sub.Name, "["); ok {
			add(before)
			if alt, _, ok := strings.Cut(rest, "]"); ok {
				add(alt)
			}
		}
		if before, _, ok := strings.Cut(sub.Name, ","); ok {
			add(before)
		}
		for _, extra := range extras[sub.Code] {
			add(extra)
		}
		start := len(slab)
		slab = append(slab, temp.labels...)
		end := len(slab)
		item := labeledEntry[subdivision.Code]{code: sub.Code, labels: labelSet(slab[start:end:end])}
		if len(cat.all) == 0 {
			activeCountry = sub.Country
		} else if sub.Country != activeCountry {
			bounds[activeCountry] = [2]int{countryStart, len(cat.all)}
			activeCountry = sub.Country
			countryStart = len(cat.all)
		}
		cat.all = append(cat.all, item)
	}
	if len(cat.all) > 0 {
		bounds[activeCountry] = [2]int{countryStart, len(cat.all)}
	}
	for country, b := range bounds {
		cat.byCountry[country] = cat.all[b[0]:b[1]:b[1]]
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
			norm := textfold.CodeOr(c, choros.Alpha2.IsValid)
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

	q := textfold.Words(raw)
	if q == "" {
		return nil
	}

	cat := subdivisionsIndex.Get()
	var pool []labeledEntry[subdivision.Code]
	if len(filter) == 0 {
		pool = cat.all
	} else if len(filter) == 1 {
		pool = cat.byCountry[filter[0]]
	} else {
		for _, c := range filter {
			pool = append(pool, cat.byCountry[c]...)
		}
	}

	return rankLabeled(q, pool, cmp.Compare[subdivision.Code], subdivision.ByCode)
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
	for z := range timezone.AllSeq() {
		item := tzEntry{
			id:        z.ID,
			countries: z.Countries,
		}
		addZoneLabels(&item.labels, string(z.ID))
		for _, alias := range timezone.Aliases(z.ID) {
			addZoneLabels(&item.labels, alias)
		}
		item.labels.add(z.Comment)
		cat.entries = append(cat.entries, item)
	}
	idx := make(map[timezone.ID]int, len(cat.entries))
	for i := range cat.entries {
		idx[cat.entries[i].id] = i
	}
	for _, loc := range namedata.TimezoneCitiesByLocale {
		for _, row := range loc.Rows {
			if i, ok := idx[row.Key]; ok {
				cat.entries[i].labels.add(row.Value)
			}
		}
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

	q := textfold.Words(raw)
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
