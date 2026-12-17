// Package finance provides zero-dependency ISO 13616 IBAN parsing, formatting,
// and Mod-97 checksum validation, as well as country-level VAT and Tax ID validation.
package finance

import (
	"fmt"
	"iter"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
)

// IBANSpec describes the ISO 13616 IBAN structure for a country or territory.
type IBANSpec struct {
	Country     choros.Alpha2 `json:"country"`
	Length      int           `json:"length"`
	BBANPattern string        `json:"bban_pattern"`
	SEPA        bool          `json:"sepa"`
	Example     string        `json:"example"`
}

// IBAN represents a validated, parsed ISO 13616 International Bank Account Number.
type IBAN struct {
	Country     choros.Alpha2 `json:"country"`
	CheckDigits string        `json:"check_digits"`
	BBAN        string        `json:"bban"`
	Electronic  string        `json:"electronic"`
	Print       string        `json:"print"`
}

// String returns the electronic (compact uppercase) representation of the IBAN.
func (i IBAN) String() string { return i.Electronic }

var (
	ibanByCountry = func() map[choros.Alpha2]IBANSpec {
		m := make(map[choros.Alpha2]IBANSpec, len(allIBANSpecs))
		for _, spec := range allIBANSpecs {
			m[spec.Country] = spec
		}
		return m
	}()
	ibanRegexpCache sync.Map // map[choros.Alpha2]*regexp.Regexp
)

// IBANSpecByCountry returns the ISO 13616 IBAN specification for country in O(1) time.
func IBANSpecByCountry(country choros.Alpha2) (IBANSpec, bool) {
	spec, ok := ibanByCountry[country]
	return spec, ok
}

// IsSEPA reports whether country participates in the Single Euro Payments Area (SEPA)
// according to the IBAN registry.
func IsSEPA(country choros.Alpha2) bool {
	spec, ok := ibanByCountry[country]
	return ok && spec.SEPA
}

// AllIBANSpecs returns a copy of all supported ISO 13616 IBAN specifications sorted by Country.
func AllIBANSpecs() []IBANSpec {
	return slices.Clone(allIBANSpecs)
}

// AllIBANSpecsSeq returns an iterator over all supported ISO 13616 IBAN specifications.
func AllIBANSpecsSeq() iter.Seq[IBANSpec] {
	return func(yield func(IBANSpec) bool) {
		for _, spec := range allIBANSpecs {
			if !yield(spec) {
				return
			}
		}
	}
}

// ValidateIBAN reports whether raw is a syntactically and mathematically valid
// ISO 13616 IBAN (checking country specification, exact length, BBAN structure,
// and ISO 7064 Mod-97-10 checksum). Spaces and hyphens are ignored.
func ValidateIBAN(raw string) bool {
	_, err := ParseIBAN(raw)
	return err == nil
}

// FormatIBAN parses, validates, and returns raw formatted in standard 4-character
// space-separated print groups (e.g. "DE89 3704 0044 0532 0130 00").
func FormatIBAN(raw string) (string, error) {
	parsed, err := ParseIBAN(raw)
	if err != nil {
		return "", err
	}
	return parsed.Print, nil
}

// ComputeIBAN computes the ISO 7064 Mod-97-10 check digits for country and bban,
// validates the BBAN structure, and returns the resulting IBAN.
func ComputeIBAN(country choros.Alpha2, bban string) (IBAN, error) {
	spec, ok := ibanByCountry[country]
	if !ok {
		return IBAN{}, fmt.Errorf("finance: unsupported IBAN country %q", country)
	}
	var clean strings.Builder
	clean.Grow(len(bban))
	for i := 0; i < len(bban); i++ {
		c := bban[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			clean.WriteByte(c)
		case c >= 'a' && c <= 'z':
			clean.WriteByte(c - ('a' - 'A'))
		case c == ' ' || c == '-' || c == '\t':
			continue
		default:
			return IBAN{}, fmt.Errorf("finance: invalid character %q in BBAN", c)
		}
	}
	normBBAN := clean.String()
	if len(normBBAN)+4 != spec.Length {
		return IBAN{}, fmt.Errorf("finance: invalid BBAN length for %s: got %d, want %d", country, len(normBBAN), spec.Length-4)
	}
	re, err := compileIBANRegexp(country, spec.BBANPattern)
	if err != nil {
		return IBAN{}, err
	}
	if !re.MatchString(normBBAN) {
		return IBAN{}, fmt.Errorf("finance: BBAN does not match %s structure", country)
	}
	chk := 98 - mod97IBAN(string(country)+"00"+normBBAN)
	return ParseIBAN(fmt.Sprintf("%s%02d%s", country, chk, normBBAN))
}

// ParseIBAN normalizes, validates, and parses an ISO 13616 IBAN.
func ParseIBAN(raw string) (IBAN, error) {
	var clean strings.Builder
	clean.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c >= 'A' && c <= 'Z':
			clean.WriteByte(c)
		case c >= 'a' && c <= 'z':
			clean.WriteByte(c - ('a' - 'A'))
		case c >= '0' && c <= '9':
			clean.WriteByte(c)
		case c == ' ' || c == '-' || c == '\t' || c == '\r' || c == '\n':
			continue
		default:
			return IBAN{}, fmt.Errorf("finance: invalid character %q in IBAN", c)
		}
	}
	elec := clean.String()
	if len(elec) < 5 {
		return IBAN{}, fmt.Errorf("finance: IBAN too short")
	}
	country := choros.Alpha2(elec[:2])
	spec, ok := ibanByCountry[country]
	if !ok {
		return IBAN{}, fmt.Errorf("finance: unsupported IBAN country %q", country)
	}
	if len(elec) != spec.Length {
		return IBAN{}, fmt.Errorf("finance: invalid IBAN length for %s: got %d, want %d", country, len(elec), spec.Length)
	}
	check := elec[2:4]
	if check[0] < '0' || check[0] > '9' || check[1] < '0' || check[1] > '9' || check == "00" || check == "01" || check == "99" {
		return IBAN{}, fmt.Errorf("finance: invalid IBAN check digits %q", check)
	}
	bban := elec[4:]
	re, err := compileIBANRegexp(country, spec.BBANPattern)
	if err != nil {
		return IBAN{}, err
	}
	if !re.MatchString(bban) {
		return IBAN{}, fmt.Errorf("finance: BBAN does not match %s structure", country)
	}
	if mod97IBAN(elec) != 1 {
		return IBAN{}, fmt.Errorf("finance: invalid IBAN Mod-97 checksum")
	}

	var printBuf strings.Builder
	printBuf.Grow(len(elec) + len(elec)/4)
	for i := 0; i < len(elec); i++ {
		if i > 0 && i%4 == 0 {
			printBuf.WriteByte(' ')
		}
		printBuf.WriteByte(elec[i])
	}
	return IBAN{
		Country:     country,
		CheckDigits: check,
		BBAN:        bban,
		Electronic:  elec,
		Print:       printBuf.String(),
	}, nil
}

func compileIBANRegexp(country choros.Alpha2, pattern string) (*regexp.Regexp, error) {
	if cached, ok := ibanRegexpCache.Load(country); ok {
		return cached.(*regexp.Regexp), nil
	}
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return nil, err
	}
	actual, _ := ibanRegexpCache.LoadOrStore(country, compiled)
	return actual.(*regexp.Regexp), nil
}

// mod97IBAN computes the ISO 7064 Mod-97-10 remainder on an uppercase alphanumeric
// IBAN by moving the first 4 characters to the end and expanding A=10..Z=35 on the fly.
func mod97IBAN(elec string) int {
	rem := 0
	process := func(s string) {
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c >= '0' && c <= '9' {
				rem = (rem*10 + int(c-'0')) % 97
			} else {
				val := int(c-'A') + 10
				rem = (rem*100 + val) % 97
			}
		}
	}
	process(elec[4:])
	process(elec[:4])
	return rem
}

// allIBANSpecs is sorted by Country code and based on the official SWIFT ISO 13616 IBAN Registry.
var allIBANSpecs = []IBANSpec{
	{Country: "AD", Length: 24, BBANPattern: `[0-9]{8}[A-Z0-9]{12}`, SEPA: true, Example: "AD1200012030200359100100"},
	{Country: "AE", Length: 23, BBANPattern: `[0-9]{19}`, SEPA: false, Example: "AE070331234567890123456"},
	{Country: "AL", Length: 28, BBANPattern: `[0-9]{8}[A-Z0-9]{16}`, SEPA: true, Example: "AL47212110090000000235698741"},
	{Country: "AT", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: true, Example: "AT611904300234573201"},
	{Country: "AZ", Length: 28, BBANPattern: `[A-Z]{4}[A-Z0-9]{20}`, SEPA: false, Example: "AZ21NABZ00000000137010001944"},
	{Country: "BA", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: false, Example: "BA391290079401028494"},
	{Country: "BE", Length: 16, BBANPattern: `[0-9]{12}`, SEPA: true, Example: "BE68539007547034"},
	{Country: "BG", Length: 22, BBANPattern: `[A-Z]{4}[0-9]{6}[A-Z0-9]{8}`, SEPA: true, Example: "BG80BNBG96611020345678"},
	{Country: "BH", Length: 22, BBANPattern: `[A-Z]{4}[A-Z0-9]{14}`, SEPA: false, Example: "BH67BMAG00001299123456"},
	{Country: "BI", Length: 27, BBANPattern: `[0-9]{23}`, SEPA: false, Example: "BI4920001100010000000001234"},
	{Country: "BR", Length: 29, BBANPattern: `[0-9]{23}[A-Z]{1}[A-Z0-9]{1}`, SEPA: false, Example: "BR9700360305000010009795493P1"},
	{Country: "BY", Length: 28, BBANPattern: `[A-Z0-9]{4}[0-9]{4}[A-Z0-9]{16}`, SEPA: false, Example: "BY13NBRB3600900000002Z00AB00"},
	{Country: "CH", Length: 21, BBANPattern: `[0-9]{5}[A-Z0-9]{12}`, SEPA: true, Example: "CH9300762011623852957"},
	{Country: "CR", Length: 22, BBANPattern: `[0-9]{18}`, SEPA: false, Example: "CR05015202001026284066"},
	{Country: "CY", Length: 28, BBANPattern: `[0-9]{8}[A-Z0-9]{16}`, SEPA: true, Example: "CY17002001280000001200527600"},
	{Country: "CZ", Length: 24, BBANPattern: `[0-9]{20}`, SEPA: true, Example: "CZ6508000000192000145399"},
	{Country: "DE", Length: 22, BBANPattern: `[0-9]{18}`, SEPA: true, Example: "DE89370400440532013000"},
	{Country: "DJ", Length: 27, BBANPattern: `[0-9]{23}`, SEPA: false, Example: "DJ2110002010010409943020008"},
	{Country: "DK", Length: 18, BBANPattern: `[0-9]{14}`, SEPA: true, Example: "DK5000400440116243"},
	{Country: "DO", Length: 28, BBANPattern: `[A-Z0-9]{4}[0-9]{20}`, SEPA: false, Example: "DO28BAGR00000001212453611324"},
	{Country: "EE", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: true, Example: "EE382200221020145685"},
	{Country: "EG", Length: 29, BBANPattern: `[0-9]{25}`, SEPA: false, Example: "EG380019000500000000263180002"},
	{Country: "ES", Length: 24, BBANPattern: `[0-9]{20}`, SEPA: true, Example: "ES9121000418450200051332"},
	{Country: "FI", Length: 18, BBANPattern: `[0-9]{14}`, SEPA: true, Example: "FI2112345600000785"},
	{Country: "FK", Length: 18, BBANPattern: `[A-Z]{2}[0-9]{12}`, SEPA: false, Example: "FK35SC001234567890"},
	{Country: "FO", Length: 18, BBANPattern: `[0-9]{14}`, SEPA: false, Example: "FO6264600001631634"},
	{Country: "FR", Length: 27, BBANPattern: `[0-9]{10}[A-Z0-9]{11}[0-9]{2}`, SEPA: true, Example: "FR7630006000011234567890189"},
	{Country: "GB", Length: 22, BBANPattern: `[A-Z]{4}[0-9]{14}`, SEPA: true, Example: "GB29NWBK60161331926819"},
	{Country: "GE", Length: 22, BBANPattern: `[A-Z]{2}[0-9]{16}`, SEPA: false, Example: "GE29NB0000000101904917"},
	{Country: "GI", Length: 23, BBANPattern: `[A-Z]{4}[A-Z0-9]{15}`, SEPA: true, Example: "GI75NWBK000000007099453"},
	{Country: "GL", Length: 18, BBANPattern: `[0-9]{14}`, SEPA: false, Example: "GL8964710001000206"},
	{Country: "GR", Length: 27, BBANPattern: `[0-9]{7}[A-Z0-9]{16}`, SEPA: true, Example: "GR1601101250000000012300695"},
	{Country: "GT", Length: 28, BBANPattern: `[A-Z0-9]{24}`, SEPA: false, Example: "GT82TRAJ01020000001210029690"},
	{Country: "HR", Length: 21, BBANPattern: `[0-9]{17}`, SEPA: true, Example: "HR1210010051863000160"},
	{Country: "HU", Length: 28, BBANPattern: `[0-9]{24}`, SEPA: true, Example: "HU42117730161111101800000000"},
	{Country: "IE", Length: 22, BBANPattern: `[A-Z]{4}[0-9]{14}`, SEPA: true, Example: "IE29AIBK93115212345678"},
	{Country: "IL", Length: 23, BBANPattern: `[0-9]{19}`, SEPA: false, Example: "IL620108000000099999999"},
	{Country: "IQ", Length: 23, BBANPattern: `[A-Z]{4}[0-9]{15}`, SEPA: false, Example: "IQ37NBIQ850100000000044"},
	{Country: "IS", Length: 26, BBANPattern: `[0-9]{22}`, SEPA: true, Example: "IS140159260076545510730339"},
	{Country: "IT", Length: 27, BBANPattern: `[A-Z]{1}[0-9]{10}[A-Z0-9]{12}`, SEPA: true, Example: "IT60X0542811101000000123456"},
	{Country: "JO", Length: 30, BBANPattern: `[A-Z]{4}[0-9]{4}[A-Z0-9]{18}`, SEPA: false, Example: "JO94CBJO0010000000000131000302"},
	{Country: "KW", Length: 30, BBANPattern: `[A-Z]{4}[A-Z0-9]{22}`, SEPA: false, Example: "KW81CBKU0000000000001234560101"},
	{Country: "KZ", Length: 20, BBANPattern: `[0-9]{3}[A-Z0-9]{13}`, SEPA: false, Example: "KZ86125KZT5004100100"},
	{Country: "LB", Length: 28, BBANPattern: `[0-9]{4}[A-Z0-9]{20}`, SEPA: false, Example: "LB62099900000001001901229114"},
	{Country: "LC", Length: 32, BBANPattern: `[A-Z]{4}[A-Z0-9]{24}`, SEPA: false, Example: "LC55HEMM000100010012001200023015"},
	{Country: "LI", Length: 21, BBANPattern: `[0-9]{5}[A-Z0-9]{12}`, SEPA: true, Example: "LI21088100002324013AA"},
	{Country: "LT", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: true, Example: "LT121000011101001000"},
	{Country: "LU", Length: 20, BBANPattern: `[0-9]{3}[A-Z0-9]{13}`, SEPA: true, Example: "LU280019400644750000"},
	{Country: "LV", Length: 21, BBANPattern: `[A-Z]{4}[A-Z0-9]{13}`, SEPA: true, Example: "LV80BANK0000435195001"},
	{Country: "LY", Length: 25, BBANPattern: `[0-9]{21}`, SEPA: false, Example: "LY83002048000020100120361"},
	{Country: "MC", Length: 27, BBANPattern: `[0-9]{10}[A-Z0-9]{11}[0-9]{2}`, SEPA: true, Example: "MC5811222000010123456789030"},
	{Country: "MD", Length: 24, BBANPattern: `[A-Z0-9]{20}`, SEPA: true, Example: "MD24AG000225100013104168"},
	{Country: "ME", Length: 22, BBANPattern: `[0-9]{18}`, SEPA: true, Example: "ME25505000012345678951"},
	{Country: "MK", Length: 19, BBANPattern: `[0-9]{3}[A-Z0-9]{10}[0-9]{2}`, SEPA: true, Example: "MK07250120000058984"},
	{Country: "MN", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: false, Example: "MN740005005011223344"},
	{Country: "MR", Length: 27, BBANPattern: `[0-9]{23}`, SEPA: false, Example: "MR1300020001010000123456753"},
	{Country: "MT", Length: 31, BBANPattern: `[A-Z]{4}[0-9]{5}[A-Z0-9]{18}`, SEPA: true, Example: "MT84MALT011000012345MTLCAST001S"},
	{Country: "MU", Length: 30, BBANPattern: `[A-Z]{4}[0-9]{19}[A-Z]{3}`, SEPA: false, Example: "MU17BOMM0101101030300200000MUR"},
	{Country: "NI", Length: 28, BBANPattern: `[A-Z]{4}[0-9]{20}`, SEPA: false, Example: "NI84BAMC00000000000000000312"},
	{Country: "NL", Length: 18, BBANPattern: `[A-Z]{4}[0-9]{10}`, SEPA: true, Example: "NL91ABNA0417164300"},
	{Country: "NO", Length: 15, BBANPattern: `[0-9]{11}`, SEPA: true, Example: "NO9386011117947"},
	{Country: "OM", Length: 23, BBANPattern: `[0-9]{3}[A-Z0-9]{16}`, SEPA: false, Example: "OM280270000000123456789"},
	{Country: "PK", Length: 24, BBANPattern: `[A-Z]{4}[A-Z0-9]{16}`, SEPA: false, Example: "PK36SCBL0000001123456702"},
	{Country: "PL", Length: 28, BBANPattern: `[0-9]{24}`, SEPA: true, Example: "PL61109010140000071219812874"},
	{Country: "PS", Length: 29, BBANPattern: `[A-Z]{4}[A-Z0-9]{21}`, SEPA: false, Example: "PS92PALS000000000400123456702"},
	{Country: "PT", Length: 25, BBANPattern: `[0-9]{21}`, SEPA: true, Example: "PT50000201231234567890154"},
	{Country: "QA", Length: 29, BBANPattern: `[A-Z]{4}[A-Z0-9]{21}`, SEPA: false, Example: "QA58DOHB00001234567890ABCDEFG"},
	{Country: "RO", Length: 24, BBANPattern: `[A-Z]{4}[A-Z0-9]{16}`, SEPA: true, Example: "RO49AAAA1B31007593840000"},
	{Country: "RS", Length: 22, BBANPattern: `[0-9]{18}`, SEPA: false, Example: "RS35260005601001611379"},
	{Country: "RU", Length: 33, BBANPattern: `[0-9]{14}[A-Z0-9]{15}`, SEPA: false, Example: "RU0204452560040702810412345678901"},
	{Country: "SA", Length: 24, BBANPattern: `[0-9]{2}[A-Z0-9]{18}`, SEPA: false, Example: "SA0380000000608010167519"},
	{Country: "SC", Length: 31, BBANPattern: `[A-Z]{4}[0-9]{20}[A-Z]{3}`, SEPA: false, Example: "SC18SSCB11010000000000001497USD"},
	{Country: "SD", Length: 18, BBANPattern: `[0-9]{14}`, SEPA: false, Example: "SD5505000123456789"},
	{Country: "SE", Length: 24, BBANPattern: `[0-9]{20}`, SEPA: true, Example: "SE4550000000058398257466"},
	{Country: "SI", Length: 19, BBANPattern: `[0-9]{15}`, SEPA: true, Example: "SI56263300012039086"},
	{Country: "SK", Length: 24, BBANPattern: `[0-9]{20}`, SEPA: true, Example: "SK3112000000198742637541"},
	{Country: "SM", Length: 27, BBANPattern: `[A-Z]{1}[0-9]{10}[A-Z0-9]{12}`, SEPA: true, Example: "SM86U0322509800000000270100"},
	{Country: "SO", Length: 23, BBANPattern: `[0-9]{19}`, SEPA: false, Example: "SO271000001001000000123"},
	{Country: "ST", Length: 25, BBANPattern: `[0-9]{21}`, SEPA: false, Example: "ST68000100010051845310112"},
	{Country: "SV", Length: 28, BBANPattern: `[A-Z]{4}[0-9]{20}`, SEPA: false, Example: "SV62CENR00000000000000700025"},
	{Country: "TL", Length: 23, BBANPattern: `[0-9]{19}`, SEPA: false, Example: "TL380080012345678910157"},
	{Country: "TN", Length: 24, BBANPattern: `[0-9]{20}`, SEPA: false, Example: "TN5910006035183598478831"},
	{Country: "TR", Length: 26, BBANPattern: `[0-9]{5}[A-Z0-9]{17}`, SEPA: false, Example: "TR330006100519786457841326"},
	{Country: "UA", Length: 29, BBANPattern: `[0-9]{6}[A-Z0-9]{19}`, SEPA: false, Example: "UA213223130000026007233566001"},
	{Country: "VA", Length: 22, BBANPattern: `[0-9]{18}`, SEPA: true, Example: "VA59001123000012345678"},
	{Country: "VG", Length: 24, BBANPattern: `[A-Z]{4}[0-9]{16}`, SEPA: false, Example: "VG96VPVG0000012345678901"},
	{Country: "XK", Length: 20, BBANPattern: `[0-9]{16}`, SEPA: false, Example: "XK051212012345678906"},
	{Country: "YE", Length: 30, BBANPattern: `[A-Z]{4}[0-9]{4}[A-Z0-9]{18}`, SEPA: false, Example: "YE18CBEY0001000000000000123456"},
}
