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
	specificRegexpCache sync.Map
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
	return matchPattern(&nationalRegexpCache, m.Country, m.NationalPattern, national, "$")
}

func matchPattern(cache *sync.Map, country choros.Alpha2, pattern, national, end string) bool {
	if cached, ok := cache.Load(country); ok {
		return cached.(*regexp.Regexp).MatchString(national)
	}
	re, err := regexp.Compile("^(?:" + pattern + ")" + end)
	if err != nil {
		return false
	}
	actual, _ := cache.LoadOrStore(country, re)
	return actual.(*regexp.Regexp).MatchString(national)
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
	matches, err := ParseE164Candidates(raw)
	if err != nil {
		return Number{}, err
	}
	return matches[0], nil
}

// ParseE164Candidates returns plausible territories in preference order.
// Explicit leading digits rank first, then number-type patterns. When neither
// matches, general patterns provide a fallback. The main territory wins ties.
func ParseE164Candidates(raw string) ([]Number, error) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "+") {
		return nil, fmt.Errorf("phone: E.164 number must start with '+'")
	}
	digits, ok := cleanDigits(s[1:])
	if !ok || len(digits) < 4 || len(digits) > 15 {
		return nil, fmt.Errorf("phone: invalid E.164 digits in %q", raw)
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
		return nil, fmt.Errorf("phone: unknown calling code in %q", raw)
	}
	national := digits[len(cc):]

	var leading, specific, general []Number
	canonical := "+" + digits
	for _, a2 := range candidates {
		m := allPhone[byCountry[a2]]
		if !matchNational(m, national) {
			continue
		}
		n := Number{Country: a2, CallingCode: cc, National: national, E164: canonical}
		pattern := specificPatterns[a2]
		switch {
		case m.LeadingDigits != "" && matchPattern(&leadingRegexpCache, a2, m.LeadingDigits, national, ""):
			leading = append(leading, n)
		case pattern != "" && matchPattern(&specificRegexpCache, a2, pattern, national, "$"):
			specific = append(specific, n)
		default:
			general = append(general, n)
		}
	}
	if len(leading) > 0 {
		return append(leading, specific...), nil
	}
	if len(specific) > 0 {
		return specific, nil
	}
	if len(general) > 0 {
		return general, nil
	}
	return nil, fmt.Errorf("phone: national number %q is invalid for calling code +%s", national, cc)
}

// ValidateE164 reports whether raw is a valid international E.164 telephone number.
func ValidateE164(raw string) bool {
	_, err := ParseE164(raw)
	return err == nil
}

// FormatDialing formats a call from the origin country to the destination.
// It checks the destination's general number pattern and lengths, accepting
// national numbers with or without a trunk prefix.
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

	// Only strip a trunk prefix if the input is not already a significant number.
	if !matchNational(toMeta, digits) {
		var found bool
		digits, found = strings.CutPrefix(digits, toMeta.NationalPrefix)
		if !found || toMeta.NationalPrefix == "" || !matchNational(toMeta, digits) {
			return "", false
		}
	}
	if from == to {
		return fromMeta.NationalPrefix + digits, true
	}
	if fromMeta.InternationalPrefix == "" || toMeta.CallingCode == "" {
		return "", false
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
