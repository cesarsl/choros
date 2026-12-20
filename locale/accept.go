package locale

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/textfold"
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
	} else if canon, ok := langAliases[LanguageCode(lookupLang)]; ok {
		lookupLang = string(canon)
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

// ParseAcceptLanguage parses an HTTP Accept-Language header (RFC 9110) into
// weighted entries sorted by descending quality, preserving header order on ties.
// Malformed tags or out-of-range q-values are skipped.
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
		valid := true
		if semi := strings.IndexByte(item, ';'); semi >= 0 {
			tagPart = strings.TrimSpace(item[:semi])
			params := item[semi+1:]
			for param := range strings.SplitSeq(params, ";") {
				param = strings.TrimSpace(param)
				if k, v, ok := strings.Cut(param, "="); ok && strings.EqualFold(strings.TrimSpace(k), "q") {
					parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
					if err != nil || !(parsed >= 0 && parsed <= 1) {
						valid = false
						break
					}
					q = parsed
				}
			}
		}
		if !valid || tagPart == "" {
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

// MatchAcceptLanguage negotiates the best matching Tag from supported against an
// HTTP Accept-Language header using BCP 47 + CLDR likely-subtags matching:
// exact tag -> maximized (language+script+region) -> language+script -> language -> wildcard.
// Entries with q=0 explicitly exclude matching tags.
func MatchAcceptLanguage(header string, supported []Tag) (Tag, bool) {
	if len(supported) == 0 {
		return Tag{}, false
	}
	prefs := ParseAcceptLanguage(header)
	if len(prefs) == 0 {
		return Tag{}, false
	}

	type supEntry struct {
		raw   Tag
		canon string
		max   Tag
	}
	sups := make([]supEntry, len(supported))
	for i, s := range supported {
		sups[i] = supEntry{
			raw:   s,
			canon: s.String(),
			max:   s.Maximize(),
		}
	}

	isExcluded := func(s supEntry) bool {
		for _, p := range prefs {
			if p.Quality > 0 {
				continue
			}
			if p.Wildcard {
				return true
			}
			if p.Tag.String() == s.canon || p.Tag.Maximize().sameCore(s.max) {
				return true
			}
			if p.Tag.Script == "" && p.Tag.Region == "" && p.Tag.RegionM49 == "" && p.Tag.Language == s.max.Language {
				return true
			}
		}
		return false
	}

	for _, p := range prefs {
		if p.Quality <= 0 {
			continue
		}
		if p.Wildcard {
			for _, s := range sups {
				if !isExcluded(s) {
					return s.raw, true
				}
			}
			continue
		}

		pCanon := p.Tag.String()
		pMax := p.Tag.Maximize()

		// 1. Exact canonical match.
		for _, s := range sups {
			if !isExcluded(s) && s.canon == pCanon {
				return s.raw, true
			}
		}
		// 2. Maximized core match (e.g. zh-TW <-> zh-Hant-TW, pt <-> pt-BR).
		for _, s := range sups {
			if !isExcluded(s) && s.max.sameCore(pMax) {
				return s.raw, true
			}
		}
		// 3. Language + Script match (e.g. es-CO -> es-ES, en-AU -> en-US, avoiding zh-Hans <-> zh-Hant mismatch).
		for _, s := range sups {
			if !isExcluded(s) && s.max.Language == pMax.Language && s.max.Script == pMax.Script {
				return s.raw, true
			}
		}
		// 4. Language-only fallback.
		for _, s := range sups {
			if !isExcluded(s) && s.max.Language == pMax.Language {
				return s.raw, true
			}
		}
	}
	return Tag{}, false
}
