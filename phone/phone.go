// Package phone provides lightweight, zero-dependency ITU-T E.164 phone number
// parsing, validation, and international/domestic dialing metadata sourced from
// Google libphonenumber's PhoneNumberMetadata.xml.
//
// Use [Parse] for input with a default country and [ParseE164] for
// international numbers beginning with "+". When several territories
// share a calling code, [ParseE164Candidates] returns plausible matches
// in preference order.
package phone

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/regcache"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// ErrInvalidNumber indicates that a phone number is not a valid ITU-T E.164 or national number.
var ErrInvalidNumber = errors.New("phone: invalid phone number")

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
	Type        Type               `json:"type,omitempty"`
}

// String returns the canonical E.164 representation (e.g. "+5511999999999").
func (n Number) String() string { return n.E164 }

func cloneMetadata(m Metadata) Metadata {
	m.NationalLengths = slices.Clone(m.NationalLengths)
	return m
}

func lookupMeta(country choros.Alpha2) (Metadata, bool) {
	idx, ok := byCountry[country]
	if !ok {
		idx, ok = byCountry[choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))]
		if !ok {
			return Metadata{}, false
		}
	}
	return allPhone[idx], true
}

// ByCountry returns the libphonenumber dialing metadata for country in O(1) time.
func ByCountry(country choros.Alpha2) (Metadata, bool) {
	m, ok := lookupMeta(country)
	if !ok {
		return Metadata{}, false
	}
	return cloneMetadata(m), true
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
	specificRegexpCache regcache.Cache[choros.Alpha2]
	nationalRegexpCache regcache.Cache[choros.Alpha2]
	leadingRegexpCache  regcache.Cache[choros.Alpha2]
)

func validE164Length(digits int) bool {
	return digits >= 4 && digits <= 15
}

func matchNational(m Metadata, national string) bool {
	if len(m.NationalLengths) > 0 && !slices.Contains(m.NationalLengths, len(national)) {
		return false
	}
	if m.NationalPattern == "" {
		return len(national) > 0
	}
	return nationalRegexpCache.MatchFull(m.Country, m.NationalPattern, national)
}

// ValidateNational reports whether national is a valid national number for
// country according to libphonenumber's lengths and general national pattern,
// accepting numbers with or without a leading trunk prefix.
func ValidateNational(country choros.Alpha2, national string) bool {
	m, ok := lookupMeta(country)
	if !ok {
		return false
	}
	_, ok = normalizeNationalInput(m, national)
	return ok
}

// ParseE164 parses and validates an international E.164 phone number (must start with '+',
// e.g. "+55 11 99999-9999", "+1 (809) 234-5678", "+44 20 7946 0958").
// It returns the first match from [ParseE164Candidates]. Overlapping number
// ranges can produce several plausible territories for the same number.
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
// Returned errors wrap ErrInvalidNumber.
func ParseE164Candidates(raw string) ([]Number, error) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "+") {
		return nil, fmt.Errorf("%w: must start with '+'", ErrInvalidNumber)
	}
	digits, ok := cleanDigits(s[1:])
	if !ok || !validE164Length(len(digits)) {
		return nil, fmt.Errorf("%w: invalid digits in %q", ErrInvalidNumber, raw)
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
		return nil, fmt.Errorf("%w: unknown calling code in %q", ErrInvalidNumber, raw)
	}
	national := digits[len(cc):]

	var leading, specific, general []Number
	canonical := "+" + digits
	for _, a2 := range candidates {
		m := allPhone[byCountry[a2]]
		if !matchNational(m, national) {
			continue
		}
		n := Number{
			Country:     a2,
			CallingCode: cc,
			National:    national,
			E164:        canonical,
			Type:        classifyDigits(m, national),
		}
		pattern := specificPatterns[a2]
		switch {
		case m.LeadingDigits != "" && leadingRegexpCache.MatchPrefix(a2, m.LeadingDigits, national):
			leading = append(leading, n)
		case pattern != "" && specificRegexpCache.MatchFull(a2, pattern, national):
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
	return nil, fmt.Errorf("%w: national number %q is invalid for calling code +%s", ErrInvalidNumber, national, cc)
}

// FormatE164 validates national for country (accepting numbers with or without a
// leading trunk prefix) and returns its canonical E.164 representation
// (e.g. BR "(11) 96123-4567" -> "+5511961234567", GB "020 7946 0958" -> "+442079460958").
func FormatE164(country choros.Alpha2, national string) (string, bool) {
	m, ok := lookupMeta(country)
	if !ok || m.CallingCode == "" {
		return "", false
	}
	digits, ok := normalizeNationalInput(m, national)
	if !ok || !validE164Length(len(m.CallingCode)+len(digits)) {
		return "", false
	}
	return "+" + string(m.CallingCode) + digits, true
}

// Parse parses and validates a phone number entered either in international E.164
// format (starting with '+'), with defaultCountry's international dialing prefix
// (e.g. US "011 55 11 96123-4567", DE "00 55 11 96123-4567"), or as a domestic
// national number for defaultCountry (with or without its trunk prefix, e.g.
// GB "020 7946 0958", BR "(11) 96123-4567").
// A valid international-prefix interpretation takes priority over a domestic match.
// If the domestic pattern fails, another territory sharing the calling code
// must match a known number type. Domestic inputs use bundled national-prefix
// parsing rules, including Argentina's mobile "15" and Belarus's "0", "8" and "80" forms.
// Numbers starting with '+' delegate directly to ParseE164. Returned errors wrap ErrInvalidNumber.
func Parse(raw string, defaultCountry choros.Alpha2) (Number, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Number{}, fmt.Errorf("%w: empty input", ErrInvalidNumber)
	}
	if strings.HasPrefix(s, "+") {
		return ParseE164(s)
	}
	m, ok := lookupMeta(defaultCountry)
	if !ok || m.CallingCode == "" {
		return Number{}, fmt.Errorf("%w: unknown default country %q", ErrInvalidNumber, defaultCountry)
	}
	digits, ok := cleanDigits(s)
	if !ok || digits == "" {
		return Number{}, fmt.Errorf("%w: invalid digits in %q", ErrInvalidNumber, raw)
	}
	if m.InternationalPrefix != "" {
		if rest, found := strings.CutPrefix(digits, m.InternationalPrefix); found && rest != "" {
			if n, err := ParseE164("+" + rest); err == nil {
				return n, nil
			}
		}
	}
	if nat, ok := normalizeNationalInput(m, digits); ok && validE164Length(len(m.CallingCode)+len(nat)) {
		e164 := "+" + string(m.CallingCode) + nat
		if len(byCallingCode[m.CallingCode]) > 1 {
			if candidates, err := ParseE164Candidates(e164); err == nil {
				for _, cand := range candidates {
					if cand.Country == m.Country {
						return cand, nil
					}
				}
				return candidates[0], nil
			}
		}
		return Number{
			Country:     m.Country,
			CallingCode: m.CallingCode,
			National:    nat,
			E164:        e164,
			Type:        classifyDigits(m, nat),
		}, nil
	}
	// A shared dialing plan can reach a territory whose national pattern
	// differs from the origin's. Prefer the dialed trunk form, but also
	// accept the national digits alone. General length matches are too broad.
	if len(byCallingCode[m.CallingCode]) > 1 {
		if national, found := strings.CutPrefix(digits, m.NationalPrefix); found && m.NationalPrefix != "" {
			if n, ok := sharedDestination(m, national); ok {
				return n, nil
			}
		}
		if n, ok := sharedDestination(m, digits); ok {
			return n, nil
		}
	}
	return Number{}, fmt.Errorf("%w: %q is not valid for %s", ErrInvalidNumber, raw, m.Country)
}

func sharedDestination(origin Metadata, national string) (Number, bool) {
	if !validE164Length(len(origin.CallingCode) + len(national)) {
		return Number{}, false
	}
	candidates, err := ParseE164Candidates("+" + string(origin.CallingCode) + national)
	if err != nil {
		return Number{}, false
	}
	for _, n := range candidates {
		if n.Country != origin.Country && n.Type != Unknown {
			return n, true
		}
	}
	return Number{}, false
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
	fromMeta, okFrom := lookupMeta(from)
	toMeta, okTo := lookupMeta(to)
	if !okFrom || !okTo {
		return "", false
	}
	digits, ok := normalizeNationalInput(toMeta, national)
	if !ok {
		return "", false
	}
	if fromMeta.Country == toMeta.Country || (fromMeta.CallingCode != "" && fromMeta.CallingCode == toMeta.CallingCode) {
		return fromMeta.NationalPrefix + digits, true
	}
	if fromMeta.InternationalPrefix == "" || toMeta.CallingCode == "" || !validE164Length(len(toMeta.CallingCode)+len(digits)) {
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
