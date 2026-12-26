package main

import (
	"bytes"
	"fmt"
	"strings"
)

type genAddressSubdivision struct {
	Key               string
	Code              string
	Name              string
	LatinName         string
	PostalCodePattern string
	PostalCodeExample string
}
type genAddress struct {
	Country           string
	Template          string
	LatinTemplate     string
	Required          []string
	Uppercase         []string
	PostalCodePattern string
	PostalCodeExample string
	PostalCodeType    string
	StateType         string
	LocalityType      string
	SublocalityType   string
	Subdivisions      []genAddressSubdivision
}

func emitAddress(path string, items []genAddress) error {
	var buf bytes.Buffer
	emitHeader(&buf, "address", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCountry := make(map[string]int, len(items))
	buf.WriteString("var allFormats = []Format{\n")
	for i, a := range items {
		fmt.Fprintf(&buf, "\t{Country: %q, Template: %q", a.Country, a.Template)
		if a.LatinTemplate != "" {
			fmt.Fprintf(&buf, ", LatinTemplate: %q", a.LatinTemplate)
		}
		if len(a.Required) > 0 {
			fmt.Fprintf(&buf, ", Required: %s", formatStringSlice("Field", a.Required))
		}
		if len(a.Uppercase) > 0 {
			fmt.Fprintf(&buf, ", Uppercase: %s", formatStringSlice("Field", a.Uppercase))
		}
		if a.PostalCodePattern != "" {
			fmt.Fprintf(&buf, ", PostalCodePattern: %q", a.PostalCodePattern)
		}
		if a.PostalCodeExample != "" {
			fmt.Fprintf(&buf, ", PostalCodeExample: %q", a.PostalCodeExample)
		}
		if a.PostalCodeType != "" {
			fmt.Fprintf(&buf, ", PostalCodeType: %q", a.PostalCodeType)
		}
		if a.StateType != "" {
			fmt.Fprintf(&buf, ", StateType: %q", a.StateType)
		}
		if a.LocalityType != "" {
			fmt.Fprintf(&buf, ", LocalityType: %q", a.LocalityType)
		}
		if a.SublocalityType != "" {
			fmt.Fprintf(&buf, ", SublocalityType: %q", a.SublocalityType)
		}
		buf.WriteString("},\n")
		idxCountry[a.Country] = i
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCountry", "choros.Alpha2", sortedMapKeys(idxCountry), idxCountry)

	buf.WriteString("var subdivisionsByCountry = table.Table[choros.Alpha2, []SubdivisionFormat]{\n")
	for _, a := range items {
		if len(a.Subdivisions) == 0 {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: []SubdivisionFormat{\n", a.Country)
		for _, s := range a.Subdivisions {
			fmt.Fprintf(&buf, "\t\t{Country: %q, Key: %q", a.Country, s.Key)
			if s.Code != "" {
				fmt.Fprintf(&buf, ", Code: %q", s.Code)
			}
			if s.Name != "" {
				fmt.Fprintf(&buf, ", Name: %q", s.Name)
			}
			if s.LatinName != "" {
				fmt.Fprintf(&buf, ", LatinName: %q", s.LatinName)
			}
			if s.PostalCodePattern != "" {
				fmt.Fprintf(&buf, ", PostalCodePattern: %q", s.PostalCodePattern)
			}
			if s.PostalCodeExample != "" {
				fmt.Fprintf(&buf, ", PostalCodeExample: %q", s.PostalCodeExample)
			}
			buf.WriteString("},\n")
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n\n")

	return writeFormattedGo(path, buf.Bytes())
}

type constEntry struct {
	Ident   string
	Value   string
	Comment string
}

func emitConstants(path, pkg, typeName, headerComment string, entries []constEntry) error {
	var buf bytes.Buffer
	emitHeader(&buf, pkg)
	if headerComment != "" {
		fmt.Fprintf(&buf, "// %s\n", headerComment)
	}
	buf.WriteString("const (\n")
	for _, e := range entries {
		if e.Comment != "" {
			fmt.Fprintf(&buf, "\t%s %s = %q // %s\n", e.Ident, typeName, e.Value, e.Comment)
		} else {
			fmt.Fprintf(&buf, "\t%s %s = %q\n", e.Ident, typeName, e.Value)
		}
	}
	buf.WriteString(")\n")
	return writeFormattedGo(path, buf.Bytes())
}
func emitPhone(path string, items []genPhone) error {
	var buf bytes.Buffer
	emitHeader(&buf, "phone", "github.com/tabularium-orbis/choros", "github.com/tabularium-orbis/choros/internal/table")

	idxCountry := make(map[string]int, len(items))
	byCCMain := make(map[string][]string)
	byCCOther := make(map[string][]string)

	buf.WriteString("var allPhone = []Metadata{\n")
	for i, p := range items {
		fmt.Fprintf(&buf, "\t{Country: %q, CallingCode: %q", p.Country, p.CallingCode)
		if p.MainCountry {
			buf.WriteString(", MainCountry: true")
		}
		if p.InternationalPrefix != "" {
			fmt.Fprintf(&buf, ", InternationalPrefix: %q", p.InternationalPrefix)
		}
		if p.NationalPrefix != "" {
			fmt.Fprintf(&buf, ", NationalPrefix: %q", p.NationalPrefix)
		}
		if p.LeadingDigits != "" {
			fmt.Fprintf(&buf, ", LeadingDigits: %q", p.LeadingDigits)
		}
		if p.NationalPattern != "" {
			fmt.Fprintf(&buf, ", NationalPattern: %q", p.NationalPattern)
		}
		if len(p.NationalLengths) > 0 {
			buf.WriteString(", NationalLengths: []int{")
			for j, l := range p.NationalLengths {
				if j > 0 {
					buf.WriteString(", ")
				}
				fmt.Fprintf(&buf, "%d", l)
			}
			buf.WriteByte('}')
		}
		if p.ExampleNumber != "" {
			fmt.Fprintf(&buf, ", ExampleNumber: %q", p.ExampleNumber)
		}
		buf.WriteString("},\n")

		idxCountry[p.Country] = i
		if p.MainCountry {
			byCCMain[p.CallingCode] = append(byCCMain[p.CallingCode], p.Country)
		} else {
			byCCOther[p.CallingCode] = append(byCCOther[p.CallingCode], p.Country)
		}
	}
	buf.WriteString("}\n\n")

	emitIndexRefTable(&buf, "byCountry", "choros.Alpha2", sortedMapKeys(idxCountry), idxCountry)

	byCC := make(map[string][]string)
	for cc, list := range byCCMain {
		byCC[cc] = append(byCC[cc], list...)
	}
	for cc, list := range byCCOther {
		byCC[cc] = append(byCC[cc], list...)
	}
	emitSliceTable(&buf, "byCallingCode", "choros.CallingCode", "choros.Alpha2", byCC)

	buf.WriteString("var nationalPrefixRules = table.Table[choros.Alpha2, nationalPrefixRule]{\n")
	for _, p := range items {
		if p.NationalPrefixForParsing == "" {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: nationalPrefixRule{pattern: %q, transform: %q}},\n", p.Country, p.NationalPrefixForParsing, p.NationalPrefixTransformRule)
	}
	buf.WriteString("}\n\n")

	// General patterns overlap within shared calling codes. Keep type-specific
	// patterns only for these territories.
	buf.WriteString("var specificPatterns = table.Table[choros.Alpha2, string]{\n")
	for _, p := range items {
		if len(byCC[p.CallingCode]) > 1 && p.SpecificPattern != "" {
			fmt.Fprintf(&buf, "\t{Key: %q, Value: %q},\n", p.Country, p.SpecificPattern)
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var typePatterns = table.Table[choros.Alpha2, numberTypePatterns]{\n")
	for _, p := range items {
		tp := p.Types
		if tp == (genPhoneTypes{}) {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: numberTypePatterns{", p.Country)
		var fields []string
		add := func(name, val string) {
			if val != "" {
				fields = append(fields, fmt.Sprintf("%s: %q", name, val))
			}
		}
		add("fixedLine", tp.FixedLine)
		add("mobile", tp.Mobile)
		add("tollFree", tp.TollFree)
		add("premiumRate", tp.PremiumRate)
		add("sharedCost", tp.SharedCost)
		add("voip", tp.VoIP)
		add("personalNumber", tp.PersonalNumber)
		add("pager", tp.Pager)
		add("uan", tp.UAN)
		add("voicemail", tp.Voicemail)
		buf.WriteString(strings.Join(fields, ", "))
		buf.WriteString("}},\n")
	}
	buf.WriteString("}\n\n")

	buf.WriteString("var numberFormats = table.Table[choros.Alpha2, []formatRule]{\n")
	for _, p := range items {
		if len(p.Formats) == 0 {
			continue
		}
		fmt.Fprintf(&buf, "\t{Key: %q, Value: []formatRule{\n", p.Country)
		for _, f := range p.Formats {
			fmt.Fprintf(&buf, "\t\t{pattern: %q, format: %q", f.Pattern, f.Format)
			if f.IntlFormat != "" {
				fmt.Fprintf(&buf, ", intlFormat: %q", f.IntlFormat)
			}
			if f.LeadingDigits != "" {
				fmt.Fprintf(&buf, ", leadingDigits: %q", f.LeadingDigits)
			}
			if f.NationalPrefixRule != "" {
				fmt.Fprintf(&buf, ", npRule: %q", f.NationalPrefixRule)
			}
			buf.WriteString("},\n")
		}
		buf.WriteString("\t}},\n")
	}
	buf.WriteString("}\n")

	return writeFormattedGo(path, buf.Bytes())
}
