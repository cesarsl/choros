package phone

import (
	"regexp"
	"strings"
	"sync"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/regcache"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Type classifies a telephone number using Google libphonenumber metadata.
type Type string

const (
	Unknown        Type = ""
	FixedLine      Type = "fixed_line"
	Mobile         Type = "mobile"
	FixedOrMobile  Type = "fixed_or_mobile"
	TollFree       Type = "toll_free"
	PremiumRate    Type = "premium_rate"
	SharedCost     Type = "shared_cost"
	VoIP           Type = "voip"
	PersonalNumber Type = "personal_number"
	Pager          Type = "pager"
	UAN            Type = "uan"
	Voicemail      Type = "voicemail"
)

type numberTypePatterns struct {
	fixedLine      string
	mobile         string
	tollFree       string
	premiumRate    string
	sharedCost     string
	voip           string
	personalNumber string
	pager          string
	uan            string
	voicemail      string
}

type formatRule struct {
	pattern       string
	format        string
	intlFormat    string
	leadingDigits string
	npRule        string
}

type nationalPrefixRule struct {
	pattern   string
	transform string
}

type compiledNationalPrefixRule struct {
	pattern   *regexp.Regexp
	transform string
}

type typeKey struct {
	country choros.Alpha2
	kind    Type
}

var typeRegexpCache regcache.Cache[typeKey]

var nationalPrefixRuleCache sync.Map // key: choros.Alpha2 -> compiledNationalPrefixRule

func applyNationalPrefixRule(country choros.Alpha2, digits string) (string, bool) {
	rule, ok := nationalPrefixRules[country]
	if !ok {
		return "", false
	}
	compiled, ok := nationalPrefixRuleCache.Load(country)
	if !ok {
		pattern, err := regexp.Compile("^(?:" + rule.pattern + ")")
		if err != nil {
			return "", false
		}
		compiled, _ = nationalPrefixRuleCache.LoadOrStore(country, compiledNationalPrefixRule{
			pattern:   pattern,
			transform: rule.transform,
		})
	}
	cr := compiled.(compiledNationalPrefixRule)
	match := cr.pattern.FindStringSubmatchIndex(digits)
	if len(match) < 2 || match[0] != 0 || match[1] == 0 {
		return "", false
	}
	var replacement []byte
	if cr.transform != "" {
		for i := 2; i+1 < len(match); i += 2 {
			if match[i] >= 0 {
				replacement = cr.pattern.ExpandString(nil, cr.transform, digits, match)
				break
			}
		}
	}
	return string(replacement) + digits[match[1]:], true
}

// Classify identifies the Type of national for country according to
// Google libphonenumber's type-specific national number patterns, accepting
// numbers with or without a leading trunk prefix.
// Countries where fixed-line and mobile share identical patterns (such as US
// and CA) return FixedOrMobile. Unknown or non-matching numbers return Unknown.
func Classify(country choros.Alpha2, national string) Type {
	m, ok := lookupMeta(country)
	if !ok {
		return Unknown
	}
	digits, ok := normalizeNationalInput(m, national)
	if !ok {
		return Unknown
	}
	return classifyDigits(m, digits)
}

func classifyDigits(m Metadata, digits string) Type {
	if !matchNational(m, digits) {
		return Unknown
	}
	tp, ok := typePatterns[m.Country]
	if !ok {
		return Unknown
	}
	match := func(kind Type, pattern string) bool {
		return pattern != "" && typeRegexpCache.MatchFull(typeKey{m.Country, kind}, pattern, digits)
	}

	// Check distinct non-geographic types before fixed/mobile, matching libphonenumber order.
	for _, entry := range []struct {
		kind    Type
		pattern string
	}{
		{PremiumRate, tp.premiumRate},
		{TollFree, tp.tollFree},
		{SharedCost, tp.sharedCost},
		{VoIP, tp.voip},
		{PersonalNumber, tp.personalNumber},
		{Pager, tp.pager},
		{UAN, tp.uan},
		{Voicemail, tp.voicemail},
	} {
		if match(entry.kind, entry.pattern) {
			return entry.kind
		}
	}

	isFixed := match(FixedLine, tp.fixedLine)
	isMobile := match(Mobile, tp.mobile)
	switch {
	case isFixed && isMobile:
		return FixedOrMobile
	case isFixed:
		return FixedLine
	case isMobile:
		return Mobile
	default:
		return Unknown
	}
}

type compiledFormatRule struct {
	pat  *regexp.Regexp
	lead *regexp.Regexp
}

var formatRuleCache sync.Map // key: choros.Alpha2 -> []compiledFormatRule

func compiledRulesFor(country choros.Alpha2) ([]formatRule, []compiledFormatRule) {
	rules := numberFormats[country]
	if len(rules) == 0 {
		return nil, nil
	}
	if cached, ok := formatRuleCache.Load(country); ok {
		return rules, cached.([]compiledFormatRule)
	}
	compiled := make([]compiledFormatRule, len(rules))
	for i, r := range rules {
		if p, err := regexp.Compile("^(?:" + r.pattern + ")$"); err == nil {
			compiled[i].pat = p
		}
		if r.leadingDigits != "" {
			if l, err := regexp.Compile("^(?:" + r.leadingDigits + ")"); err == nil {
				compiled[i].lead = l
			}
		}
	}
	actual, _ := formatRuleCache.LoadOrStore(country, compiled)
	return rules, actual.([]compiledFormatRule)
}

func formatCountry(m Metadata) choros.Alpha2 {
	if len(numberFormats[m.Country]) > 0 {
		return m.Country
	}
	// Shared calling-code territories inherit <availableFormats> from the main territory.
	if list := byCallingCode[m.CallingCode]; len(list) > 0 && len(numberFormats[list[0]]) > 0 {
		return list[0]
	}
	return ""
}

func matchFormatRule(m Metadata, digits string) (formatRule, *regexp.Regexp, bool) {
	fc := formatCountry(m)
	if fc == "" {
		return formatRule{}, nil, false
	}
	rules, compiled := compiledRulesFor(fc)
	for i, r := range rules {
		c := compiled[i]
		if c.pat == nil {
			continue
		}
		if c.lead != nil && !c.lead.MatchString(digits) {
			continue
		}
		if c.pat.MatchString(digits) {
			return r, c.pat, true
		}
	}
	return formatRule{}, nil, false
}

func normalizeNationalInput(m Metadata, national string) (string, bool) {
	digits, ok := textfold.Digits(national)
	if !ok || digits == "" {
		return "", false
	}
	if matchNational(m, digits) {
		return digits, true
	}
	if normalized, found := applyNationalPrefixRule(m.Country, digits); found && matchNational(m, normalized) {
		return normalized, true
	}
	stripped, found := strings.CutPrefix(digits, m.NationalPrefix)
	if !found || m.NationalPrefix == "" || !matchNational(m, stripped) {
		return "", false
	}
	return stripped, true
}

// FormatNational formats a valid national number for country using Google
// libphonenumber's domestic <numberFormat> and nationalPrefixFormattingRule
// metadata (e.g. BR "11961234567" -> "(11) 96123-4567", GB "2079460958" -> "020 7946 0958").
// Numbers with or without a trunk prefix are accepted.
func FormatNational(country choros.Alpha2, national string) (string, bool) {
	m, ok := lookupMeta(country)
	if !ok {
		return "", false
	}
	digits, ok := normalizeNationalInput(m, national)
	if !ok {
		return "", false
	}
	rule, pat, found := matchFormatRule(m, digits)
	if !found || rule.format == "" {
		return m.NationalPrefix + digits, true
	}
	tmpl := rule.format
	if rule.npRule != "" {
		if idx := firstGroupIndex(tmpl); idx >= 0 {
			expanded := strings.ReplaceAll(rule.npRule, "$NP", m.NationalPrefix)
			expanded = strings.ReplaceAll(expanded, "$FG", "${"+tmpl[idx+1:idx+2]+"}")
			tmpl = tmpl[:idx] + expanded + tmpl[idx+2:]
		}
	}
	return pat.ReplaceAllString(digits, tmpl), true
}

func firstGroupIndex(tmpl string) int {
	for i := 0; i+1 < len(tmpl); i++ {
		if tmpl[i] == '$' && tmpl[i+1] >= '1' && tmpl[i+1] <= '9' {
			return i
		}
	}
	return -1
}

// FormatInternational formats a valid national number for country in standard
// international display format using Google libphonenumber's <numberFormat> rules
// (e.g. BR "11961234567" -> "+55 11 96123-4567", US "6502530000" -> "+1 650-253-0000").
// The full number must fit the E.164 digit limit.
// Rules marked intlFormat="NA" fall back to "+<callingCode> <national>".
func FormatInternational(country choros.Alpha2, national string) (string, bool) {
	m, ok := lookupMeta(country)
	if !ok {
		return "", false
	}
	digits, ok := normalizeNationalInput(m, national)
	if !ok || !validE164Length(len(m.CallingCode)+len(digits)) {
		return "", false
	}
	rule, pat, found := matchFormatRule(m, digits)
	if !found || rule.intlFormat == "NA" {
		return "+" + string(m.CallingCode) + " " + digits, true
	}
	tmpl := rule.intlFormat
	if tmpl == "" {
		tmpl = rule.format
	}
	if tmpl == "" {
		return "+" + string(m.CallingCode) + " " + digits, true
	}
	return "+" + string(m.CallingCode) + " " + pat.ReplaceAllString(digits, tmpl), true
}

// FormatNational formats n using its country's domestic numbering format.
func (n Number) FormatNational() string {
	if s, ok := FormatNational(n.Country, n.National); ok {
		return s
	}
	return n.National
}

// FormatInternational formats n using its country's international display format.
func (n Number) FormatInternational() string {
	if s, ok := FormatInternational(n.Country, n.National); ok {
		return s
	}
	return n.E164
}
