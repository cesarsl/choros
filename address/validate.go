package address

import (
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
)

// IssueCode identifies a country-level address validation problem.
type IssueCode string

const (
	IssueUnknownCountry          IssueCode = "unknown_country"
	IssueMissingRequired         IssueCode = "missing_required"
	IssueInvalidPostalCode       IssueCode = "invalid_postal_code"
	IssuePostalCodeStateMismatch IssueCode = "postal_code_state_mismatch"
)

// Issue identifies an invalid field. Field is empty for IssueUnknownCountry.
type Issue struct {
	Field Field     `json:"field,omitempty"`
	Code  IssueCode `json:"code"`
}

// Validate reports missing fields in template requirement order, followed by
// any malformed postal code or subdivision/postal-code prefix mismatch. It
// returns nil on success. It does not verify deliverability or check codes for
// countries without a postal pattern.
func Validate(country choros.Alpha2, in Input) []Issue {
	f, ok := lookupFormat(country)
	if !ok {
		return []Issue{{Code: IssueUnknownCountry}}
	}
	var issues []Issue
	for _, field := range f.Required {
		if field == FieldStreet {
			if slices.ContainsFunc(in.StreetLines, func(line string) bool { return strings.TrimSpace(line) != "" }) {
				continue
			}
		} else if strings.TrimSpace(in.fieldValue(field)) != "" {
			continue
		}
		issues = append(issues, Issue{Field: field, Code: IssueMissingRequired})
	}
	if f.PostalCodePattern != "" && strings.TrimSpace(in.PostalCode) != "" {
		if !ValidatePostalCode(f.Country, in.PostalCode) {
			issues = append(issues, Issue{Field: FieldPostalCode, Code: IssueInvalidPostalCode})
		} else if strings.TrimSpace(in.State) != "" && !ValidateSubdivisionPostalCode(f.Country, in.State, in.PostalCode) {
			issues = append(issues, Issue{Field: FieldPostalCode, Code: IssuePostalCodeStateMismatch})
		}
	}
	return issues
}
