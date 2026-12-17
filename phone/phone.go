// Package phone provides lightweight, zero-dependency ITU-T E.164 phone number
// parsing, validation, and international/domestic dialing metadata sourced from
// Google libphonenumber's PhoneNumberMetadata.xml.
package phone

import (
	"fmt"
	"iter"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
)

// Metadata holds country-level dialing rules and validation metadata from libphonenumber.
type Metadata struct {
	Country             choros.Alpha2      `json:"country"`
	CallingCode         choros.CallingCode `json:"calling_code"`
	MainCountry         bool               `json:"main_country,omitempty"`
	InternationalPrefix string             `json:"international_prefix,omitempty"`
	NationalPrefix      string             `json:"national_prefix,omitempty"`
	LeadingDigits       string             `json:"leading_digits,omitempty"`
	NationalPattern     string             `json:"national_pattern,omitempty"`
	NationalLengths     []int              `json:"national_lengths,omitempty"`
	ExampleNumber       string             `json:"example_number,omitempty"`
}

// Number represents a validated, parsed ITU-T E.164 telephone number.
type Number struct {
	Country     choros.Alpha2      `json:"country"`
	CallingCode choros.CallingCode `json:"calling_code"`
	National    string             `json:"national"`
	E164        string             `json:"e164"`
}

// String returns the canonical E.164 representation (e.g. "+5511999999999").
func (n Number) String() string { return n.E164 }

func cloneMetadata(m Metadata) Metadata {
	m.NationalLengths = slices.Clone(m.NationalLengths)
	return m
}

// ByCountry returns the libphonenumber dialing metadata for country in O(1) time.
func ByCountry(country choros.Alpha2) (Metadata, bool) {
	idx, ok := byCountry[country]
	if !ok {
		return Metadata{}, false
	}
	return cloneMetadata(allPhone[idx]), true
}

// All returns a deep-copied slice of all country phone metadata sorted by Country code.
func All() []Metadata {
	out := make([]Metadata, len(allPhone))
	for i, m := range allPhone {
		out[i] = cloneMetadata(m)
	}
	return out
}

// AllSeq returns an iterator over all country phone metadata sorted by Country code.
func AllSeq() iter.Seq[Metadata] {
	return func(yield func(Metadata) bool) {
		for _, m := range allPhone {
			if !yield(cloneMetadata(m)) {
				return
			}
		}
	}
}

var (
	nationalRegexpCache sync.Map // map[choros.Alpha2]*regexp.Regexp
	leadingRegexpCache  sync.Map // map[choros.Alpha2]*regexp.Regexp
)

func matchNational(m Metadata, national string) bool {
	if len(m.NationalLengths) > 0 && !slices.Contains(m.NationalLengths, len(national)) {
		return false
	}
	if m.NationalPattern == "" {
		return len(national) > 0
	}
	var re *regexp.Regexp
	if cached, hit := nationalRegexpCache.Load(m.Country); hit {
		re = cached.(*regexp.Regexp)
	} else {
		compiled, err := regexp.Compile("^(?:" + m.NationalPattern + ")$")
		if err != nil {
			return false
		}
		actual, _ := nationalRegexpCache.LoadOrStore(m.Country, compiled)
		re = actual.(*regexp.Regexp)
	}
	return re.MatchString(national)
}

func matchLeading(m Metadata, national string) bool {
	if m.LeadingDigits == "" {
		return false
	}
	var re *regexp.Regexp
	if cached, hit := leadingRegexpCache.Load(m.Country); hit {
		re = cached.(*regexp.Regexp)
	} else {
		compiled, err := regexp.Compile("^(?:" + m.LeadingDigits + ")")
		if err != nil {
			return false
		}
		actual, _ := leadingRegexpCache.LoadOrStore(m.Country, compiled)
		re = actual.(*regexp.Regexp)
	}
	return re.MatchString(national)
}

// ValidateNational reports whether national is a valid national significant number
// for country according to libphonenumber's lengths and general national pattern.
func ValidateNational(country choros.Alpha2, national string) bool {
	idx, ok := byCountry[country]
	if !ok {
		return false
	}
	digits, ok := cleanDigits(national)
	if !ok || digits == "" {
		return false
	}
	return matchNational(allPhone[idx], digits)
}

// ParseE164 parses and validates an international E.164 phone number (must start with '+',
// e.g. "+55 11 99999-9999", "+1 (809) 234-5678", "+44 20 7946 0958").
// Shared calling codes (such as +1 NANP, +44, +7) are disambiguated using each territory's
// leading-digit rules and national number patterns.
func ParseE164(raw string) (Number, error) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "+") {
		return Number{}, fmt.Errorf("phone: E.164 number must start with '+'")
	}
	digits, ok := cleanDigits(s[1:])
	if !ok || len(digits) < 4 || len(digits) > 15 {
		return Number{}, fmt.Errorf("phone: invalid E.164 digits in %q", raw)
	}

	// E.164 country calling codes are 1 to 3 digits and prefix-free.
	var cc choros.CallingCode
	var candidates []choros.Alpha2
	for l := 1; l <= 3 && l < len(digits); l++ {
		tryCC := choros.CallingCode(digits[:l])
		if list := byCallingCode[tryCC]; len(list) > 0 {
			cc = tryCC
			candidates = list
			break
		}
	}
	if len(candidates) == 0 {
		return Number{}, fmt.Errorf("phone: unknown calling code in %q", raw)
	}
	national := digits[len(cc):]

	// Pass 1: territories with explicit LeadingDigits rules matching the national prefix.
	for _, a2 := range candidates {
		m := allPhone[byCountry[a2]]
		if m.LeadingDigits != "" && matchLeading(m, national) && matchNational(m, national) {
			return Number{
				Country:     a2,
				CallingCode: cc,
				National:    national,
				E164:        "+" + string(cc) + national,
			}, nil
		}
	}
	// Pass 2: mainCountryForCode (ordered first in candidates) or any matching territory.
	for _, a2 := range candidates {
		m := allPhone[byCountry[a2]]
		if matchNational(m, national) {
			return Number{
				Country:     a2,
				CallingCode: cc,
				National:    national,
				E164:        "+" + string(cc) + national,
			}, nil
		}
	}
	return Number{}, fmt.Errorf("phone: national number %q is invalid for calling code +%s", national, cc)
}

// ValidateE164 reports whether raw is a valid international E.164 telephone number.
func ValidateE164(raw string) bool {
	_, err := ParseE164(raw)
	return err == nil
}

// FormatDialing builds the dialable digit sequence when dialing national in country to
// from country from (using from's NationalPrefix for domestic calls or from's
// InternationalPrefix + to's CallingCode for international calls).
func FormatDialing(from, to choros.Alpha2, national string) (string, bool) {
	fromIdx, okFrom := byCountry[from]
	toIdx, okTo := byCountry[to]
	if !okFrom || !okTo {
		return "", false
	}
	digits, ok := cleanDigits(national)
	if !ok || digits == "" {
		return "", false
	}
	fromMeta := allPhone[fromIdx]
	toMeta := allPhone[toIdx]

	if from == to {
		if fromMeta.NationalPrefix != "" && !strings.HasPrefix(digits, fromMeta.NationalPrefix) {
			return fromMeta.NationalPrefix + digits, true
		}
		return digits, true
	}

	if fromMeta.InternationalPrefix == "" || toMeta.CallingCode == "" {
		return "", false
	}
	if toMeta.NationalPrefix != "" && strings.HasPrefix(digits, toMeta.NationalPrefix) && !matchNational(toMeta, digits) {
		digits = strings.TrimPrefix(digits, toMeta.NationalPrefix)
	}
	return fromMeta.InternationalPrefix + string(toMeta.CallingCode) + digits, true
}

func cleanDigits(s string) (string, bool) {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			b.WriteByte(c)
		case c == ' ' || c == '-' || c == '(' || c == ')' || c == '.' || c == '\t':
			continue
		default:
			return "", false
		}
	}
	return b.String(), true
}
