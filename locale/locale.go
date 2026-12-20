// Package locale provides ISO 639-1/2/3 languages, ISO 15924 scripts,
// and BCP 47 language tag parsing and formatting linked to countries.
package locale

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
	"github.com/cesarsl/choros/internal/textfold"
)

// ErrInvalidTag indicates that a BCP 47 language tag is syntactically invalid
// or contains an unrecognized script or region subtag.
var ErrInvalidTag = errors.New("locale: invalid BCP 47 tag")

// LanguageCode is an alias for choros.LanguageCode (ISO 639-1/2/3).
type LanguageCode = choros.LanguageCode

// ScriptCode is an alias for choros.ScriptCode (ISO 15924).
type ScriptCode = choros.ScriptCode

// LanguageStatus describes the official status of a language within a country
// according to Unicode CLDR territoryInfo.
type LanguageStatus string

const (
	StatusOfficial         LanguageStatus = "official"
	StatusDeFactoOfficial  LanguageStatus = "de_facto_official"
	StatusOfficialRegional LanguageStatus = "official_regional"
	StatusUnofficial       LanguageStatus = ""
)

// CountryLanguage pairs a language with its estimated speaker share and official
// status in a specific country (from Unicode CLDR territoryInfo).
type CountryLanguage struct {
	Language          LanguageCode   `json:"language"`
	PopulationPercent float64        `json:"population_percent"`
	Status            LanguageStatus `json:"status,omitempty"`
}

// Language represents an ISO 639 language entry.
type Language struct {
	Code      LanguageCode    `json:"code"`
	Alpha2    string          `json:"alpha2,omitempty"`
	Alpha3    string          `json:"alpha3,omitempty"`
	Name      string          `json:"name"`
	Scope     string          `json:"scope,omitempty"`
	Type      string          `json:"type,omitempty"`
	Countries []choros.Alpha2 `json:"countries,omitempty"`
}

// Direction identifies the primary text layout direction of a writing script.
type Direction string

const (
	DirectionLTR Direction = "LTR"
	DirectionRTL Direction = "RTL"
)

// Script represents an ISO 15924 writing script entry.
type Script struct {
	Code      ScriptCode `json:"code"`
	Numeric   string     `json:"numeric"`
	Name      string     `json:"name"`
	Direction Direction  `json:"direction"`
}

// IsRTL reports whether the script is written right-to-left.
func (s Script) IsRTL() bool {
	return s.Direction == DirectionRTL
}

// LikelyScript returns the default ISO 15924 Script for a language code using
// Unicode CLDR likelySubtags (e.g. "ar" -> Arab, "ru" -> Cyrl, "pt" -> Latn).
func LikelyScript(code LanguageCode) (Script, bool) {
	lang, ok := ByLanguage(code)
	if !ok {
		return Script{}, false
	}
	max := Tag{Language: lang.Code}.Maximize()
	if max.Script == "" {
		return Script{}, false
	}
	return ByScript(max.Script)
}

// ScriptDirection returns the writing direction (DirectionLTR or DirectionRTL)
// for t, using its explicit Script if present or its CLDR maximized likely
// script otherwise.
func (t Tag) ScriptDirection() Direction {
	sc := t.Script
	if sc == "" {
		sc = t.Maximize().Script
	}
	if s, ok := ByScript(sc); ok {
		return s.Direction
	}
	return DirectionLTR
}

// IsRTL reports whether t's explicit or CLDR likely script is written right-to-left.
func (t Tag) IsRTL() bool {
	return t.ScriptDirection() == DirectionRTL
}

// Tag represents a parsed BCP 47 language tag (e.g. "pt-Latn-BR").
// It marshals to and from JSON and SQL as its canonical BCP 47 string form.
type Tag struct {
	Language  LanguageCode
	Script    ScriptCode
	Region    choros.Alpha2
	RegionM49 choros.RegionCode
	Variants  []string
}

// String formats Tag in canonical BCP 47 form (e.g. "pt-Latn-BR").
func (t Tag) String() string {
	b, _ := t.AppendText(nil)
	return string(b)
}

// AppendText implements encoding.TextAppender.
func (t Tag) AppendText(b []byte) ([]byte, error) {
	wrote := false
	appendPart := func(s string) {
		if wrote {
			b = append(b, '-')
		}
		b = append(b, s...)
		wrote = true
	}
	if t.Language != "" {
		appendPart(strings.ToLower(string(t.Language)))
	}
	if t.Script != "" {
		s := string(t.Script)
		if len(s) == 4 {
			s = textfold.TitleCaseASCII(s)
		}
		appendPart(s)
	}
	if t.Region != "" {
		appendPart(strings.ToUpper(string(t.Region)))
	} else if t.RegionM49 != "" {
		appendPart(string(t.RegionM49))
	}
	for _, v := range t.Variants {
		if v != "" {
			appendPart(strings.ToLower(v))
		}
	}
	return b, nil
}

// MarshalText implements encoding.TextMarshaler.
func (t Tag) MarshalText() ([]byte, error) {
	b, err := t.AppendText(nil)
	if b == nil {
		return []byte{}, err
	}
	return b, err
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (t *Tag) UnmarshalText(text []byte) error {
	parsed, err := ParseBCP47(string(text))
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

// MarshalJSON implements json.Marshaler.
func (t Tag) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(t.String())
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (t *Tag) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("locale: invalid BCP 47 tag JSON: %w", err)
	}
	return t.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (t Tag) Value() (driver.Value, error) {
	return t.String(), nil
}

// Scan implements sql.Scanner with validation.
func (t *Tag) Scan(src any) error {
	return codec.ScanString(src, "locale.Tag", t.UnmarshalText)
}

func isValidSubtag(s string) bool {
	if len(s) < 1 || len(s) > 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// ParseBCP47 parses and validates a BCP 47 language tag (supporting '-' or '_' separators,
// e.g. "pt-Latn-BR", "en_US", "es-419"). Returned errors wrap ErrInvalidTag.
func ParseBCP47(tag string) (Tag, error) {
	raw := strings.TrimSpace(tag)
	if raw == "" {
		return Tag{}, fmt.Errorf("%w: empty tag", ErrInvalidTag)
	}
	normalized := strings.ReplaceAll(raw, "_", "-")

	var out Tag
	stage := 0 // 0=lang, 1=script/region/variant, 2=region/variant, 3=variant
	for part := range strings.SplitSeq(normalized, "-") {
		if part == "" {
			return Tag{}, fmt.Errorf("%w: empty subtag in %q", ErrInvalidTag, tag)
		}
		switch stage {
		case 0:
			// Primary language subtag: 2 or 3 ASCII letters.
			lang := LanguageCode(strings.ToLower(part))
			if !lang.IsValidFormat() {
				return Tag{}, fmt.Errorf("%w: invalid language subtag %q in %q", ErrInvalidTag, part, tag)
			}
			out.Language = lang
			stage = 1
		case 1, 2:
			if stage == 1 && len(part) == 4 && textfold.IsASCIIAlpha(part) {
				sc := ScriptCode(textfold.TitleCaseASCII(part))
				if !IsValidScript(sc) {
					return Tag{}, fmt.Errorf("%w: unknown script subtag %q in %q", ErrInvalidTag, part, tag)
				}
				out.Script = sc
				stage = 2
				continue
			}
			switch {
			case len(part) == 2 && textfold.IsASCIIAlpha(part):
				a2 := choros.Alpha2(strings.ToUpper(part))
				if !a2.IsValid() {
					return Tag{}, fmt.Errorf("%w: unknown region subtag %q in %q", ErrInvalidTag, part, tag)
				}
				out.Region = a2
			case len(part) == 3 && textfold.IsASCIIDigit(part):
				m49 := choros.RegionCode(part)
				if !m49.IsValid() {
					return Tag{}, fmt.Errorf("%w: unknown UN M.49 region %q in %q", ErrInvalidTag, part, tag)
				}
				out.RegionM49 = m49
			default:
				if !isValidSubtag(part) {
					return Tag{}, fmt.Errorf("%w: invalid subtag %q in %q", ErrInvalidTag, part, tag)
				}
				out.Variants = append(out.Variants, strings.ToLower(part))
			}
			stage = 3
		default:
			if !isValidSubtag(part) {
				return Tag{}, fmt.Errorf("%w: invalid subtag %q in %q", ErrInvalidTag, part, tag)
			}
			out.Variants = append(out.Variants, strings.ToLower(part))
		}
	}

	return out, nil
}

// IsValidLanguage reports whether code is a recognized canonical ISO 639 language code
// in the dataset (case-sensitive; includes ISO 639-2/3 aliases in canonical lowercase).
func IsValidLanguage(code LanguageCode) bool {
	if _, ok := byLanguage[code]; ok {
		return true
	}
	_, ok := langAliases[code]
	return ok
}

// IsValidScript reports whether code is a recognized canonical ISO 15924 script code
// in the dataset (Title Case, e.g. "Latn", "Arab").
func IsValidScript(code ScriptCode) bool {
	_, ok := byScript[code]
	return ok
}

func cloneLanguage(l Language) Language {
	l.Countries = slices.Clone(l.Countries)
	return l
}

// ByLanguage returns the Language matching the given ISO 639-1, 639-2, or 639-3 code in O(1) time.
func ByLanguage(code LanguageCode) (Language, bool) {
	normalized := LanguageCode(strings.ToLower(strings.TrimSpace(string(code))))
	canonical, ok := langAliases[normalized]
	if ok {
		normalized = canonical
	}
	idx, ok := byLanguage[normalized]
	if !ok {
		return Language{}, false
	}
	return cloneLanguage(allLanguages[idx]), true
}

// ByScript returns the Script matching the given ISO 15924 code in O(1) time.
func ByScript(code ScriptCode) (Script, bool) {
	idx, ok := byScript[code]
	if !ok {
		idx, ok = byScript[ScriptCode(textfold.TitleCaseASCII(strings.TrimSpace(string(code))))]
		if !ok {
			return Script{}, false
		}
	}
	return allScripts[idx], true
}

func normCountry(country choros.Alpha2) choros.Alpha2 {
	if _, ok := byCountry[country]; ok {
		return country
	}
	return choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))
}

// ByCountry returns all languages associated with the given country.
func ByCountry(country choros.Alpha2) []Language {
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Language, len(codes))
	for i, c := range codes {
		out[i] = cloneLanguage(allLanguages[byLanguage[c]])
	}
	return out
}

// SpokenIn returns per-language speaker share and official status entries for country
// sorted by descending population share (from Unicode CLDR territoryInfo).
func SpokenIn(country choros.Alpha2) []CountryLanguage {
	if entries, ok := spokenByCountry[country]; ok {
		return slices.Clone(entries)
	}
	return slices.Clone(spokenByCountry[choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))])
}

// OfficialIn returns languages that have official, de facto official, or official regional
// status in country according to Unicode CLDR territoryInfo, ordered by descending speaker share.
func OfficialIn(country choros.Alpha2) []Language {
	entries, ok := spokenByCountry[country]
	if !ok {
		entries = spokenByCountry[choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))]
	}
	if len(entries) == 0 {
		return nil
	}
	var out []Language
	for _, e := range entries {
		if e.Status == StatusUnofficial {
			continue
		}
		if l, ok := ByLanguage(e.Language); ok {
			out = append(out, l)
		}
	}
	return out
}

// AllLanguages returns a deep-copied slice of all ISO 639 languages in the dataset.
func AllLanguages() []Language {
	out := make([]Language, len(allLanguages))
	for i, l := range allLanguages {
		out[i] = cloneLanguage(l)
	}
	return out
}

// AllScripts returns a copy of all ISO 15924 scripts in the dataset.
func AllScripts() []Script {
	return slices.Clone(allScripts)
}

// AllLanguagesSeq returns an iterator over all ISO 639 languages without allocating the full slice.
func AllLanguagesSeq() iter.Seq[Language] {
	return func(yield func(Language) bool) {
		for _, l := range allLanguages {
			if !yield(cloneLanguage(l)) {
				return
			}
		}
	}
}

// AllScriptsSeq returns an iterator over all ISO 15924 scripts.
func AllScriptsSeq() iter.Seq[Script] {
	return func(yield func(Script) bool) {
		for _, s := range allScripts {
			if !yield(s) {
				return
			}
		}
	}
}
