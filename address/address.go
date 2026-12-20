// Package address provides structured postal address metadata per country
// sourced from Google libaddressinput: address format templates, required fields,
// uppercase fields, postal code regexes & examples, administrative field labels
// (ZIP/CEP/Postcode, State/Province/Prefecture), and address line formatting.
package address

import (
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/internal/regcache"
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
	Required          []Field       `json:"required,omitempty"`
	Uppercase         []Field       `json:"uppercase,omitempty"`
	PostalCodePattern string        `json:"postal_code_pattern,omitempty"`
	PostalCodeExample string        `json:"postal_code_example,omitempty"`
	PostalCodeType    string        `json:"postal_code_type,omitempty"`
	StateType         string        `json:"state_type,omitempty"`
	LocalityType      string        `json:"locality_type,omitempty"`
	SublocalityType   string        `json:"sublocality_type,omitempty"`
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
		idx, ok = byCountry[choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(country))))]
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

var postalRegexpCache regcache.Cache[choros.Alpha2]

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

// Render formats a structured Input into display lines following country's
// libaddressinput template, applying uppercase rules and omitting empty lines.
func Render(country choros.Alpha2, in Input) []string {
	f, ok := lookupFormat(country)
	if !ok {
		f = Format{Template: "%N%n%O%n%A%n%C"}
	}
	formatField := func(field Field, s string) string {
		s = strings.TrimSpace(s)
		if s == "" {
			return ""
		}
		if slices.Contains(f.Uppercase, field) {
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
	for rawLine := range strings.SplitSeq(f.Template, "%n") {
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
