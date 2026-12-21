package locale

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

func (t Tag) regionStr() string {
	if t.Region != "" {
		return strings.ToUpper(string(t.Region))
	}
	if t.RegionM49 != "" {
		return string(t.RegionM49)
	}
	return ""
}

func (t Tag) sameCore(other Tag) bool {
	return t.Language == other.Language &&
		t.Script == other.Script &&
		t.Region == other.Region &&
		t.RegionM49 == other.RegionM49
}

func parseLikelyTarget(s string) (lang LanguageCode, script ScriptCode, region choros.Alpha2, m49 choros.RegionCode) {
	for part := range strings.SplitSeq(s, "-") {
		switch {
		case lang == "":
			lang = LanguageCode(strings.ToLower(part))
		case script == "" && len(part) == 4 && textfold.IsASCIIAlpha(part):
			script = ScriptCode(textfold.TitleCaseASCII(part))
		case region == "" && len(part) == 2 && textfold.IsASCIIAlpha(part):
			region = choros.Alpha2(strings.ToUpper(part))
		case m49 == "" && len(part) == 3 && textfold.IsASCIIDigit(part):
			m49 = choros.RegionCode(part)
		}
	}
	return
}

// Maximize adds likely script and region subtags to t according to UTS #35
// (Add Likely Subtags) using Unicode CLDR likelySubtags data
// (e.g. "pt" -> "pt-Latn-BR", "zh-TW" -> "zh-Hant-TW", "sr-ME" -> "sr-Latn-ME").
func (t Tag) Maximize() Tag {
	lang := strings.ToLower(string(t.Language))
	script := string(t.Script)
	if len(script) == 4 {
		script = strings.ToUpper(script[:1]) + strings.ToLower(script[1:])
	}
	region := t.regionStr()

	lookupLang := lang
	if lookupLang == "" {
		lookupLang = "und"
	} else {
		lookupLang = string(canonicalLanguage(LanguageCode(lookupLang)))
	}

	var matched string
	tryKey := func(k string) bool {
		if v, ok := likelySubtags[k]; ok {
			matched = v
			return true
		}
		return false
	}

	found := false
	if script != "" && region != "" {
		found = tryKey(lookupLang + "-" + script + "-" + region)
	}
	if !found && script != "" {
		found = tryKey(lookupLang + "-" + script)
	}
	if !found && region != "" {
		found = tryKey(lookupLang + "-" + region)
	}
	if !found {
		found = tryKey(lookupLang)
	}
	if !found && script != "" {
		found = tryKey("und-" + script)
	}
	if !found && region != "" {
		found = tryKey("und-" + region)
	}
	if !found {
		tryKey("und")
	}

	out := Tag{
		Language:  LanguageCode(lang),
		Script:    ScriptCode(script),
		Region:    choros.Alpha2(strings.ToUpper(string(t.Region))),
		RegionM49: t.RegionM49,
		Variants:  slices.Clone(t.Variants),
	}
	if matched == "" {
		return out
	}

	mLang, mScript, mRegion, mM49 := parseLikelyTarget(matched)
	if out.Language == "" || out.Language == "und" {
		out.Language = mLang
	}
	if out.Script == "" {
		out.Script = mScript
	}
	if out.Region == "" && out.RegionM49 == "" {
		out.Region = mRegion
		out.RegionM49 = mM49
	}
	return out
}

// Minimize removes redundant likely script and region subtags from t according
// to UTS #35 (Remove Likely Subtags)
// (e.g. "pt-Latn-BR" -> "pt", "zh-Hant-TW" -> "zh-TW", "sr-Latn-RS" -> "sr-Latn").
func (t Tag) Minimize() Tag {
	max := t.Maximize()
	variants := slices.Clone(t.Variants)

	candidates := []Tag{
		{Language: max.Language},
		{Language: max.Language, Region: max.Region, RegionM49: max.RegionM49},
		{Language: max.Language, Script: max.Script},
	}
	for _, cand := range candidates {
		if cand.Maximize().sameCore(max) {
			cand.Variants = variants
			return cand
		}
	}
	max.Variants = variants
	return max
}

// WeightedTag represents a single entry in an HTTP Accept-Language header.
type WeightedTag struct {
	Tag      Tag     `json:"tag,omitzero"`
	Quality  float64 `json:"quality"`
	Wildcard bool    `json:"wildcard,omitempty"`
}

// HTTP weights are 0 or 1 with up to three fractional digits. ParseFloat
// alone would also accept signs, exponents and hexadecimal notation.
func parseWeight(param string) (float64, bool) {
	key, raw, ok := strings.Cut(strings.TrimSpace(param), "=")
	if !ok || !strings.EqualFold(key, "q") {
		return 0, false
	}
	whole, fraction, _ := strings.Cut(raw, ".")
	if (whole != "0" && whole != "1") || len(fraction) > 3 {
		return 0, false
	}
	for _, digit := range fraction {
		if digit < '0' || digit > '9' || (whole == "1" && digit != '0') {
			return 0, false
		}
	}
	q, err := strconv.ParseFloat(raw, 64)
	return q, err == nil
}

// ParseAcceptLanguage parses an HTTP Accept-Language header (RFC 9110) into
// weighted entries sorted by descending quality, preserving header order on ties.
// Entries with malformed tags or weights are skipped.
func ParseAcceptLanguage(header string) []WeightedTag {
	if strings.TrimSpace(header) == "" {
		return nil
	}
	var out []WeightedTag
	for item := range strings.SplitSeq(header, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		tagPart := item
		q := 1.0
		if semi := strings.IndexByte(item, ';'); semi >= 0 {
			tagPart = strings.TrimSpace(item[:semi])
			var ok bool
			q, ok = parseWeight(item[semi+1:])
			if !ok {
				continue
			}
		}
		if tagPart == "" {
			continue
		}
		if tagPart == "*" {
			out = append(out, WeightedTag{Quality: q, Wildcard: true})
			continue
		}
		parsed, err := ParseBCP47(tagPart)
		if err != nil {
			continue
		}
		out = append(out, WeightedTag{Tag: parsed, Quality: q})
	}
	slices.SortStableFunc(out, func(a, b WeightedTag) int {
		return cmp.Compare(b.Quality, a.Quality)
	})
	return out
}

// rangeSpecificity counts explicit subtags that constrain a supported tag.
// A wildcard has specificity zero. A negative result means no match.
func rangeSpecificity(p WeightedTag, supported Tag) int {
	if p.Wildcard {
		return 0
	}
	t := p.Tag
	if t.Language != supported.Language ||
		(t.Script != "" && t.Script != supported.Script) ||
		(t.Region != "" && t.Region != supported.Region) ||
		(t.RegionM49 != "" && t.RegionM49 != supported.RegionM49) ||
		len(t.Variants) > len(supported.Variants) ||
		!slices.Equal(t.Variants, supported.Variants[:len(t.Variants)]) {
		return -1
	}
	n := 1 + len(t.Variants)
	if t.Script != "" {
		n++
	}
	if t.Region != "" || t.RegionM49 != "" {
		n++
	}
	return n
}

// MatchAcceptLanguage negotiates the best matching Tag from supported against an
// HTTP Accept-Language header using BCP 47 + CLDR likely-subtags matching:
// exact tag -> maximized (language+script+region) -> language+script -> language -> wildcard.
// Language aliases compare equally. The returned tag retains its supported spelling.
// A q=0 range excludes a tag unless a more specific positive range matches it.
func MatchAcceptLanguage(header string, supported []Tag) (Tag, bool) {
	if len(supported) == 0 {
		return Tag{}, false
	}
	prefs := ParseAcceptLanguage(header)
	if len(prefs) == 0 {
		return Tag{}, false
	}

	for i := range prefs {
		prefs[i].Tag.Language = canonicalLanguage(prefs[i].Tag.Language)
	}

	type supEntry struct {
		raw   Tag
		canon string
		max   Tag
	}
	sups := make([]supEntry, 0, len(supported))
	hasExclusions := prefs[len(prefs)-1].Quality == 0
	for _, s := range supported {
		normalized := s
		normalized.Language = canonicalLanguage(LanguageCode(strings.ToLower(string(s.Language))))
		maximized := normalized.Maximize()
		if hasExclusions {
			// Maximize may replace "und" with a likely language. Keep the
			// explicit language when deciding which ranges apply.
			match := maximized
			if normalized.Language == "und" {
				match.Language = normalized.Language
			}
			allow, deny := -1, -1
			for _, p := range prefs {
				specificity := rangeSpecificity(p, match)
				if p.Quality == 0 {
					deny = max(deny, specificity)
				} else {
					allow = max(allow, specificity)
				}
			}
			if deny >= 0 && deny >= allow {
				continue
			}
		}
		sups = append(sups, supEntry{raw: s, canon: normalized.String(), max: maximized})
	}
	if len(sups) == 0 {
		return Tag{}, false
	}

	for _, p := range prefs {
		if p.Quality <= 0 {
			continue
		}
		if p.Wildcard {
			return sups[0].raw, true
		}

		pCanon := p.Tag.String()
		pMax := p.Tag.Maximize()

		// 1. Exact canonical match.
		for _, s := range sups {
			if s.canon == pCanon {
				return s.raw, true
			}
		}
		// 2. Maximized core match (e.g. zh-TW <-> zh-Hant-TW, pt <-> pt-BR).
		for _, s := range sups {
			if s.max.sameCore(pMax) {
				return s.raw, true
			}
		}
		// 3. Language + Script match (e.g. es-CO -> es-ES, en-AU -> en-US, avoiding zh-Hans <-> zh-Hant mismatch).
		for _, s := range sups {
			if s.max.Language == pMax.Language && s.max.Script == pMax.Script {
				return s.raw, true
			}
		}
		// 4. Language-only fallback.
		for _, s := range sups {
			if s.max.Language == pMax.Language {
				return s.raw, true
			}
		}
	}
	return Tag{}, false
}
