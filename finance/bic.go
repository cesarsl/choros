package finance

import (
	"fmt"
	"strings"

	"github.com/cesarsl/choros"
)

// BIC represents a validated ISO 9362 Bank Identifier Code (SWIFT code).
type BIC struct {
	Code     string        `json:"code"`
	Bank     string        `json:"bank"`
	Country  choros.Alpha2 `json:"country"`
	Location string        `json:"location"`
	Branch   string        `json:"branch,omitempty"`
}

// String returns the canonical uppercase 8- or 11-character BIC.
func (b BIC) String() string { return b.Code }

// IsPrimaryOffice reports whether b refers to a primary office (8-character BIC or "XXX" branch).
func (b BIC) IsPrimaryOffice() bool {
	return b.Branch == "" || b.Branch == "XXX"
}

// ParseBIC normalizes, validates, and parses an ISO 9362 BIC/SWIFT code (8 or 11 characters:
// 4 letters bank code + 2 letters ISO 3166-1 alpha-2 country + 2 alphanumeric location +
// optional 3 alphanumeric branch).
func ParseBIC(raw string) (BIC, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if len(s) != 8 && len(s) != 11 {
		return BIC{}, fmt.Errorf("finance: invalid BIC length %d (must be 8 or 11)", len(s))
	}
	for i := range 4 {
		if s[i] < 'A' || s[i] > 'Z' {
			return BIC{}, fmt.Errorf("finance: invalid BIC bank code %q", s[:4])
		}
	}
	country := choros.Alpha2(s[4:6])
	if !country.IsValid() {
		return BIC{}, fmt.Errorf("finance: invalid ISO 3166-1 country %q in BIC", s[4:6])
	}
	for i := 6; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return BIC{}, fmt.Errorf("finance: invalid character %q in BIC", c)
		}
	}
	// ISO 9362: location first character cannot be '0' or '1', second cannot be 'O'.
	if s[6] == '0' || s[6] == '1' || s[7] == 'O' {
		return BIC{}, fmt.Errorf("finance: invalid BIC location code %q", s[6:8])
	}
	branch := ""
	if len(s) == 11 {
		branch = s[8:11]
	}
	return BIC{
		Code:     s,
		Bank:     s[:4],
		Country:  country,
		Location: s[6:8],
		Branch:   branch,
	}, nil
}

// ValidateBIC reports whether raw is a syntactically valid ISO 9362 BIC/SWIFT code
// with a recognized ISO 3166-1 alpha-2 country code.
func ValidateBIC(raw string) bool {
	_, err := ParseBIC(raw)
	return err == nil
}
