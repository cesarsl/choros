// Package address provides structured postal address metadata per country
// sourced from Google libaddressinput: address format templates, required fields,
// uppercase fields, postal code regexes & examples, administrative field labels
// (ZIP/CEP/Postcode, State/Province/Prefecture), and address line formatting.
package address

import (
	"iter"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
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
	Name              string
	Organization      string
	StreetLines       []string
	DependentLocality string
	City              string
	State             string
	PostalCode        string
	SortingCode       string
}

// Single-line fields shared by rendering and validation.
func (in Input) values() map[Field]string {
	return map[Field]string{
		FieldName:              in.Name,
		FieldOrganization:      in.Organization,
		FieldDependentLocality: in.DependentLocality,
		FieldCity:              in.City,
		FieldState:             in.State,
		FieldPostalCode:        in.PostalCode,
		FieldSortingCode:       in.SortingCode,
	}
}

func cloneFormat(f Format) Format {
	f.Required = slices.Clone(f.Required)
	f.Uppercase = slices.Clone(f.Uppercase)
	return f
}

// ByCountry returns the libaddressinput postal address format for country in O(1) time.
func ByCountry(country choros.Alpha2) (Format, bool) {
	idx, ok := byCountry[country]
	if !ok {
		return Format{}, false
	}
	return cloneFormat(allFormats[idx]), true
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
	idx, ok := byCountry[country]
	if !ok {
		return false
	}
	return slices.Contains(allFormats[idx].Required, field)
}

var postalRegexpCache sync.Map // map[choros.Alpha2]*regexp.Regexp

// ValidatePostalCode validates code against country's libaddressinput postal code regex.
func ValidatePostalCode(country choros.Alpha2, code string) bool {
	idx, ok := byCountry[country]
	if !ok || allFormats[idx].PostalCodePattern == "" {
		return false
	}
	f := allFormats[idx]
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return false
	}
	var re *regexp.Regexp
	if cached, hit := postalRegexpCache.Load(country); hit {
		re = cached.(*regexp.Regexp)
	} else {
		compiled, err := regexp.Compile("^(?:" + f.PostalCodePattern + ")$")
		if err != nil {
			return false
		}
		actual, _ := postalRegexpCache.LoadOrStore(country, compiled)
		re = actual.(*regexp.Regexp)
	}
	return re.MatchString(trimmed)
}

// Render formats a structured Input into display lines following country's
// libaddressinput template, applying uppercase rules and omitting empty lines.
func Render(country choros.Alpha2, in Input) []string {
	var f Format
	if idx, ok := byCountry[country]; ok {
		f = allFormats[idx]
	} else {
		f = Format{Template: "%N%n%O%n%A%n%C"}
	}
	upper := make(map[Field]bool, len(f.Uppercase))
	for _, u := range f.Uppercase {
		upper[u] = true
	}
	val := func(field Field, s string) string {
		s = strings.TrimSpace(s)
		if s == "" {
			return ""
		}
		if upper[field] {
			return strings.ToUpper(s)
		}
		return s
	}

	var streetLines []string
	for _, line := range in.StreetLines {
		if trimmed := val(FieldStreet, line); trimmed != "" {
			streetLines = append(streetLines, trimmed)
		}
	}

	values := in.values()
	for field, value := range values {
		values[field] = val(field, value)
	}

	var out []string
	for rawLine := range strings.SplitSeq(f.Template, "%n") {
		// Street line token expands into one output line per non-empty street line.
		if rawLine == "%A" {
			out = append(out, streetLines...)
			continue
		}
		rendered := renderTemplateLine(rawLine, values, strings.Join(streetLines, ", "))
		if rendered != "" {
			out = append(out, rendered)
		}
	}
	return out
}

// FormatAddress formats a structured Input into display lines following country's
// libaddressinput template.
//
// Deprecated: Use Render instead.
func FormatAddress(country choros.Alpha2, in Input) []string {
	return Render(country, in)
}

func renderTemplateLine(tmpl string, values map[Field]string, streetJoined string) string {
	var b strings.Builder
	hasValue := false
	pendingLit := ""

	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] == '%' && i+1 < len(tmpl) {
			tok := Field(tmpl[i+1 : i+2])
			i++
			v := values[tok]
			if tok == FieldStreet {
				v = streetJoined
			}
			if v != "" {
				if hasValue {
					b.WriteString(pendingLit)
				} else if trimmedLit := strings.TrimLeft(pendingLit, " ,-"); trimmedLit != "" {
					b.WriteString(trimmedLit)
				}
				b.WriteString(v)
				hasValue = true
				pendingLit = ""
			} else if !hasValue {
				// Drop separators that only preceded an absent leading token.
				pendingLit = ""
			}
			continue
		}
		pendingLit += string(tmpl[i])
	}
	if !hasValue {
		return ""
	}
	return strings.TrimSpace(b.String())
}
