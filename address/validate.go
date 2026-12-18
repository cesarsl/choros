package address

import (
	"slices"
	"strings"

	"github.com/cesarsl/choros"
)

// IssueCode identifies a country-level address validation problem.
type IssueCode string

const (
	UnknownCountry    IssueCode = "unknown_country"
	MissingRequired   IssueCode = "missing_required"
	InvalidPostalCode IssueCode = "invalid_postal_code"
)

// Issue identifies an invalid field. Field is empty for UnknownCountry.
type Issue struct {
	Field Field     `json:"field,omitempty"`
	Code  IssueCode `json:"code"`
}

// Validate reports missing fields in template requirement order, followed by
// any malformed postal code. It returns nil on success. It does not verify
// deliverability or check codes for countries without a postal pattern.
func Validate(country choros.Alpha2, in Input) []Issue {
	idx, ok := byCountry[country]
	if !ok {
		return []Issue{{Code: UnknownCountry}}
	}
	f := allFormats[idx]
	values := in.values()
	var issues []Issue
	for _, field := range f.Required {
		if field == FieldStreet {
			if slices.ContainsFunc(in.StreetLines, func(line string) bool { return strings.TrimSpace(line) != "" }) {
				continue
			}
		} else if strings.TrimSpace(values[field]) != "" {
			continue
		}
		issues = append(issues, Issue{Field: field, Code: MissingRequired})
	}
	if f.PostalCodePattern != "" && strings.TrimSpace(in.PostalCode) != "" && !ValidatePostalCode(country, in.PostalCode) {
		issues = append(issues, Issue{Field: FieldPostalCode, Code: InvalidPostalCode})
	}
	return issues
}
