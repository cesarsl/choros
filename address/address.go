// Package address provides structured postal address metadata per country
// sourced from Google libaddressinput: address format templates, required fields,
// uppercase fields, postal code regexes & examples, administrative field labels
// (ZIP/CEP/Postcode, State/Province/Prefecture), and address line formatting.
package address

import (
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/regcache"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/subdivision"
)

// Field identifies a structured address component using libaddressinput field tokens.
type Field string

const (
	FieldName              Field = "N"
	FieldOrganization      Field = "O"
	FieldStreet            Field = "A"
	FieldDependentLocality Field = "D"
	FieldCity              Field = "C"
	FieldState             Field = "S"
	FieldPostalCode        Field = "Z"
	FieldSortingCode       Field = "X"
)

// Format holds country-level postal address rules and field metadata from libaddressinput.
type Format struct {
	Country           choros.Alpha2 `json:"country"`
	Template          string        `json:"template"`
	LatinTemplate     string        `json:"latin_template,omitempty"`
	Required          []Field       `json:"required,omitempty"`
	Uppercase         []Field       `json:"uppercase,omitempty"`
	PostalCodePattern string        `json:"postal_code_pattern,omitempty"`
	PostalCodeExample string        `json:"postal_code_example,omitempty"`
	PostalCodeType    string        `json:"postal_code_type,omitempty"`
	StateType         string        `json:"state_type,omitempty"`
	LocalityType      string        `json:"locality_type,omitempty"`
	SublocalityType   string        `json:"sublocality_type,omitempty"`
}

// SubdivisionFormat holds subdivision-level postal metadata from Google libaddressinput,
// linking administrative keys and localized/Latin names to ISO 3166-2 codes (when available)
// and postal-code prefix patterns.
type SubdivisionFormat struct {
	Country           choros.Alpha2    `json:"country"`
	Key               string           `json:"key"`
	Code              subdivision.Code `json:"code,omitempty"`
	Name              string           `json:"name,omitempty"`
	LatinName         string           `json:"latin_name,omitempty"`
	PostalCodePattern string           `json:"postal_code_pattern,omitempty"`
	PostalCodeExample string           `json:"postal_code_example,omitempty"`
}

// Input provides structured address fields for Render and Validate.
type Input struct {
	Name              string   `json:"name,omitempty"`
	Organization      string   `json:"organization,omitempty"`
	StreetLines       []string `json:"street_lines,omitempty"`
	DependentLocality string   `json:"dependent_locality,omitempty"`
	City              string   `json:"city,omitempty"`
	State             string   `json:"state,omitempty"`
	PostalCode        string   `json:"postal_code,omitempty"`
	SortingCode       string   `json:"sorting_code,omitempty"`
}

func (in Input) fieldValue(field Field) string {
	switch field {
	case FieldName:
		return in.Name
	case FieldOrganization:
		return in.Organization
	case FieldDependentLocality:
		return in.DependentLocality
	case FieldCity:
		return in.City
	case FieldState:
		return in.State
	case FieldPostalCode:
		return in.PostalCode
	case FieldSortingCode:
		return in.SortingCode
	default:
		return ""
	}
}

func cloneFormat(f Format) Format {
	f.Required = slices.Clone(f.Required)
	f.Uppercase = slices.Clone(f.Uppercase)
	return f
}

func lookupFormat(country choros.Alpha2) (Format, bool) {
	idx, ok := byCountry[country]
	if !ok {
		idx, ok = byCountry[choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))]
		if !ok {
			return Format{}, false
		}
	}
	return allFormats[idx], true
}

// ByCountry returns the libaddressinput postal address format for country in O(1) time.
func ByCountry(country choros.Alpha2) (Format, bool) {
	f, ok := lookupFormat(country)
	if !ok {
		return Format{}, false
	}
	return cloneFormat(f), true
}

// All returns a deep-copied slice of all country address formats sorted by Country code.
func All() []Format {
	out := make([]Format, len(allFormats))
	for i, f := range allFormats {
		out[i] = cloneFormat(f)
	}
	return out
}

// AllSeq returns an iterator over all country address formats sorted by Country code.
func AllSeq() iter.Seq[Format] {
	return func(yield func(Format) bool) {
		for _, f := range allFormats {
			if !yield(cloneFormat(f)) {
				return
			}
		}
	}
}

// RequiresField reports whether field is marked required for country.
func RequiresField(country choros.Alpha2, field Field) bool {
	f, ok := lookupFormat(country)
	if !ok {
		return false
	}
	return slices.Contains(f.Required, field)
}

var (
	postalRegexpCache    regcache.Cache[choros.Alpha2]
	subPostalRegexpCache regcache.Cache[string]
)

// Subdivisions returns a copy of the subdivision-level postal metadata for country
// from Google libaddressinput, or nil when no subdivision list is defined.
func Subdivisions(country choros.Alpha2) []SubdivisionFormat {
	f, ok := lookupFormat(country)
	if !ok {
		return nil
	}
	return slices.Clone(subdivisionsByCountry[f.Country])
}

// BySubdivision returns the Google libaddressinput subdivision postal metadata
// matching the given ISO 3166-2 subdivision code, if present.
func BySubdivision(code subdivision.Code) (SubdivisionFormat, bool) {
	norm := code
	if !norm.IsValid() {
		norm = subdivision.Code(textfold.UpperASCII(strings.TrimSpace(string(code))))
		if !norm.IsValid() {
			return SubdivisionFormat{}, false
		}
	}
	for _, s := range subdivisionsByCountry[norm.Country()] {
		if s.Code == norm {
			return s, true
		}
	}
	return SubdivisionFormat{}, false
}

func lookupSubdivision(country choros.Alpha2, state string) (SubdivisionFormat, bool) {
	list := subdivisionsByCountry[country]
	if len(list) == 0 {
		return SubdivisionFormat{}, false
	}
	trimmed := strings.TrimSpace(state)
	if trimmed == "" {
		return SubdivisionFormat{}, false
	}
	upper := strings.ToUpper(trimmed)
	for _, s := range list {
		if s.Key == trimmed || strings.ToUpper(s.Key) == upper {
			return s, true
		}
		if s.Code != "" {
			codeStr := string(s.Code)
			if codeStr == upper {
				return s, true
			}
			if _, suffix, ok := strings.Cut(codeStr, "-"); ok && suffix == upper {
				return s, true
			}
		}
	}
	folded := textfold.Fold(trimmed)
	if folded == "" {
		return SubdivisionFormat{}, false
	}
	for _, s := range list {
		if s.Name != "" && textfold.Fold(s.Name) == folded {
			return s, true
		}
		if s.LatinName != "" && textfold.Fold(s.LatinName) == folded {
			return s, true
		}
	}
	return SubdivisionFormat{}, false
}

// ValidatePostalCode validates code against country's libaddressinput postal code regex.
func ValidatePostalCode(country choros.Alpha2, code string) bool {
	f, ok := lookupFormat(country)
	if !ok || f.PostalCodePattern == "" {
		return false
	}
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return false
	}
	return postalRegexpCache.MatchFull(f.Country, f.PostalCodePattern, trimmed)
}

// ValidateSubdivisionPostalCode reports whether code satisfies both country's
// full postal code regex and the subdivision's libaddressinput postal-code prefix
// pattern when state matches a subdivision that defines one.
func ValidateSubdivisionPostalCode(country choros.Alpha2, state, code string) bool {
	f, ok := lookupFormat(country)
	if !ok || f.PostalCodePattern == "" {
		return false
	}
	trimmed := strings.TrimSpace(code)
	if trimmed == "" || !postalRegexpCache.MatchFull(f.Country, f.PostalCodePattern, trimmed) {
		return false
	}
	sub, ok := lookupSubdivision(f.Country, state)
	if !ok || sub.PostalCodePattern == "" {
		return true
	}
	return subPostalRegexpCache.MatchPrefix(string(f.Country)+":"+sub.Key, sub.PostalCodePattern, trimmed)
}

// Render formats a structured Input into display lines following country's
// libaddressinput template, applying uppercase rules and omitting empty lines.
func Render(country choros.Alpha2, in Input) []string {
	f, ok := lookupFormat(country)
	if !ok {
		f = Format{Template: "%N%n%O%n%A%n%C"}
	}
	return renderWithTemplate(f.Template, f.Uppercase, in)
}

// RenderLatin formats a structured Input using country's Latin/romanized
// libaddressinput template (lfmt) when defined (e.g. JP, CN, KR, TW), falling
// back to Template otherwise.
func RenderLatin(country choros.Alpha2, in Input) []string {
	f, ok := lookupFormat(country)
	if !ok {
		f = Format{Template: "%N%n%O%n%A%n%C"}
	}
	tmpl := f.LatinTemplate
	if tmpl == "" {
		tmpl = f.Template
	}
	return renderWithTemplate(tmpl, f.Uppercase, in)
}

func renderWithTemplate(tmpl string, uppercase []Field, in Input) []string {
	formatField := func(field Field, s string) string {
		s = strings.TrimSpace(s)
		if s == "" {
			return ""
		}
		if slices.Contains(uppercase, field) {
			return strings.ToUpper(s)
		}
		return s
	}

	var streetLines []string
	for _, line := range in.StreetLines {
		if trimmed := formatField(FieldStreet, line); trimmed != "" {
			streetLines = append(streetLines, trimmed)
		}
	}

	formatted := Input{
		Name:              formatField(FieldName, in.Name),
		Organization:      formatField(FieldOrganization, in.Organization),
		DependentLocality: formatField(FieldDependentLocality, in.DependentLocality),
		City:              formatField(FieldCity, in.City),
		State:             formatField(FieldState, in.State),
		PostalCode:        formatField(FieldPostalCode, in.PostalCode),
		SortingCode:       formatField(FieldSortingCode, in.SortingCode),
	}
	if len(streetLines) == 0 &&
		formatted.Name == "" &&
		formatted.Organization == "" &&
		formatted.DependentLocality == "" &&
		formatted.City == "" &&
		formatted.State == "" &&
		formatted.PostalCode == "" &&
		formatted.SortingCode == "" {
		return nil
	}

	var out []string
	streetJoined := strings.Join(streetLines, ", ")
	for rawLine := range strings.SplitSeq(tmpl, "%n") {
		// Street line token expands into one output line per non-empty street line.
		if rawLine == "%A" {
			out = append(out, streetLines...)
			continue
		}
		if rendered := renderTemplateLine(rawLine, formatted, streetJoined); rendered != "" {
			out = append(out, rendered)
		}
	}
	return out
}

func renderTemplateLine(tmpl string, in Input, streetJoined string) string {
	var b strings.Builder
	var pending []byte
	sawToken := false
	hasValue := false
	lastHadValue := false

	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] == '%' && i+1 < len(tmpl) {
			sawToken = true
			tok := Field(tmpl[i+1 : i+2])
			i++
			v := in.fieldValue(tok)
			if tok == FieldStreet {
				v = streetJoined
			}
			if v != "" {
				if hasValue {
					b.Write(pending)
				} else if trimmedLit := strings.TrimLeft(string(pending), " ,-"); trimmedLit != "" {
					b.WriteString(trimmedLit)
				}
				b.WriteString(v)
				hasValue = true
				lastHadValue = true
			} else {
				lastHadValue = false
			}
			pending = pending[:0]
			continue
		}
		pending = append(pending, tmpl[i])
	}
	if !sawToken {
		return strings.TrimSpace(tmpl)
	}
	if !hasValue {
		return ""
	}
	if lastHadValue && len(pending) > 0 {
		b.Write(pending)
	}
	return strings.TrimSpace(b.String())
}
