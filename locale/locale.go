// Package locale provides ISO 639-1/2/3 languages, ISO 15924 scripts,
// and BCP 47 language tag parsing and formatting linked to countries.
package locale

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/codec"
)

// LanguageCode is an alias for choros.LanguageCode (ISO 639-1/2/3).
type LanguageCode = choros.LanguageCode

// ScriptCode is an alias for choros.ScriptCode (ISO 15924).
type ScriptCode = choros.ScriptCode

// Language represents an ISO 639 language entry.
type Language struct {
	Code      LanguageCode    `json:"code"`
	Alpha2    string          `json:"alpha2,omitempty"`
	Alpha3    string          `json:"alpha3,omitempty"`
	Name      string          `json:"name"`
	Native    string          `json:"native,omitempty"`
	Scope     string          `json:"scope,omitempty"`
	Type      string          `json:"type,omitempty"`
	Countries []choros.Alpha2 `json:"countries,omitempty"`
}

// Script represents an ISO 15924 writing script entry.
type Script struct {
	Code    ScriptCode `json:"code"`
	Numeric string     `json:"numeric"`
	Name    string     `json:"name"`
}

// Tag represents a parsed BCP 47 language tag (e.g. "pt-Latn-BR").
type Tag struct {
	Language  LanguageCode      `json:"language"`
	Script    ScriptCode        `json:"script,omitempty"`
	Region    choros.Alpha2     `json:"region,omitempty"`
	RegionM49 choros.RegionCode `json:"region_m49,omitempty"`
	Variants  []string          `json:"variants,omitempty"`
}

// String formats Tag in canonical BCP 47 form (e.g. "pt-Latn-BR").
func (t Tag) String() string {
	var parts []string
	if t.Language != "" {
		parts = append(parts, strings.ToLower(string(t.Language)))
	}
	if t.Script != "" {
		s := string(t.Script)
		if len(s) == 4 {
			s = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
		}
		parts = append(parts, s)
	}
	if t.Region != "" {
		parts = append(parts, strings.ToUpper(string(t.Region)))
	} else if t.RegionM49 != "" {
		parts = append(parts, string(t.RegionM49))
	}
	for _, v := range t.Variants {
		if v != "" {
			parts = append(parts, strings.ToLower(v))
		}
	}
	return strings.Join(parts, "-")
}

// MarshalText implements encoding.TextMarshaler.
func (t Tag) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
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

// ParseBCP47 parses and validates a BCP 47 language tag (supporting '-' or '_' separators,
// e.g. "pt-Latn-BR", "en_US", "es-419").
func ParseBCP47(tag string) (Tag, error) {
	raw := strings.TrimSpace(tag)
	if raw == "" {
		return Tag{}, fmt.Errorf("locale: empty BCP 47 tag")
	}
	normalized := strings.ReplaceAll(raw, "_", "-")
	subtags := strings.Split(normalized, "-")
	for _, st := range subtags {
		if st == "" {
			return Tag{}, fmt.Errorf("locale: empty subtag in BCP 47 tag %q", tag)
		}
	}

	var out Tag
	idx := 0

	// Primary language subtag: 2 or 3 ASCII letters.
	langStr := strings.ToLower(subtags[idx])
	lang := LanguageCode(langStr)
	if !lang.IsValidFormat() {
		return Tag{}, fmt.Errorf("locale: invalid language subtag %q in %q", subtags[idx], tag)
	}
	out.Language = lang
	idx++

	// Optional script subtag: 4 ASCII letters.
	if idx < len(subtags) && len(subtags[idx]) == 4 && isAllASCIIAlpha(subtags[idx]) {
		sc := ScriptCode(strings.ToUpper(subtags[idx][:1]) + strings.ToLower(subtags[idx][1:]))
		out.Script = sc
		idx++
	}

	// Optional region subtag: 2 ASCII letters (ISO 3166-1) or 3 digits (UN M.49).
	if idx < len(subtags) {
		part := subtags[idx]
		if len(part) == 2 && isAllASCIIAlpha(part) {
			a2 := choros.Alpha2(strings.ToUpper(part))
			if !a2.IsValid() {
				return Tag{}, fmt.Errorf("locale: unknown region subtag %q in %q", part, tag)
			}
			out.Region = a2
			idx++
		} else if len(part) == 3 && isAllASCIIDigit(part) {
			m49 := choros.RegionCode(part)
			if !m49.IsValid() {
				return Tag{}, fmt.Errorf("locale: unknown UN M.49 region %q in %q", part, tag)
			}
			out.RegionM49 = m49
			idx++
		}
	}

	// Remaining subtags are variants/extensions.
	if idx < len(subtags) {
		out.Variants = make([]string, len(subtags)-idx)
		for i, v := range subtags[idx:] {
			out.Variants[i] = strings.ToLower(v)
		}
	}

	return out, nil
}

func isAllASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return len(s) > 0
}

func isAllASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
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
	l, ok := byLanguage[normalized]
	if !ok {
		return Language{}, false
	}
	return cloneLanguage(l), true
}

// ByScript returns the Script matching the given ISO 15924 code in O(1) time.
func ByScript(code ScriptCode) (Script, bool) {
	s, ok := byScript[code]
	return s, ok
}

// ByCountry returns all languages associated with the given country.
func ByCountry(country choros.Alpha2) []Language {
	codes := byCountry[country]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Language, len(codes))
	for i, c := range codes {
		out[i] = cloneLanguage(byLanguage[c])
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
