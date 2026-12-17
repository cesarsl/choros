package finance

import (
	"iter"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
)

// VATSpec describes a country's VAT or primary business/tax identifier format.
type VATSpec struct {
	Country     choros.Alpha2 `json:"country"`
	Name        string        `json:"name"`
	Prefix      string        `json:"prefix,omitempty"`
	Pattern     string        `json:"pattern"`
	HasChecksum bool          `json:"has_checksum"`
}

var (
	vatByCountry = func() map[choros.Alpha2]VATSpec {
		m := make(map[choros.Alpha2]VATSpec, len(allVATSpecs))
		for _, spec := range allVATSpecs {
			m[spec.Country] = spec
		}
		return m
	}()
	vatRegexpCache sync.Map // map[choros.Alpha2]*regexp.Regexp
)

// VATSpecByCountry returns the VAT/Tax ID specification for country in O(1) time.
func VATSpecByCountry(country choros.Alpha2) (VATSpec, bool) {
	spec, ok := vatByCountry[country]
	return spec, ok
}

// AllVATSpecs returns a copy of all supported VAT/Tax ID specifications sorted by Country.
func AllVATSpecs() []VATSpec {
	return slices.Clone(allVATSpecs)
}

// AllVATSpecsSeq returns an iterator over all supported VAT/Tax ID specifications.
func AllVATSpecsSeq() iter.Seq[VATSpec] {
	return func(yield func(VATSpec) bool) {
		for _, spec := range allVATSpecs {
			if !yield(spec) {
				return
			}
		}
	}
}

// ValidateVAT validates id against country's VAT/Tax ID format specification and,
// where supported (spec.HasChecksum == true), verifies the mathematical check digit(s).
// Common formatting separators (spaces, hyphens, dots, slashes) are stripped before validation.
func ValidateVAT(country choros.Alpha2, id string) bool {
	spec, ok := vatByCountry[country]
	if !ok {
		return false
	}
	norm := normalizeTaxID(id)
	if norm == "" {
		return false
	}
	re, err := compileVATRegexp(country, spec.Pattern)
	if err != nil {
		return false
	}
	if !re.MatchString(norm) {
		return false
	}
	if fn, hasCheck := vatChecksums[country]; hasCheck {
		return fn(norm)
	}
	return true
}

func normalizeTaxID(id string) string {
	var b strings.Builder
	b.Grow(len(id))
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			b.WriteByte(c)
		case c >= 'a' && c <= 'z':
			b.WriteByte(c - ('a' - 'A'))
		case c == ' ' || c == '-' || c == '.' || c == '/' || c == '\t':
			continue
		default:
			return ""
		}
	}
	return b.String()
}

func compileVATRegexp(country choros.Alpha2, pattern string) (*regexp.Regexp, error) {
	if cached, ok := vatRegexpCache.Load(country); ok {
		return cached.(*regexp.Regexp), nil
	}
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return nil, err
	}
	actual, _ := vatRegexpCache.LoadOrStore(country, compiled)
	return actual.(*regexp.Regexp), nil
}

// Country-specific mathematical check-digit validators (input is normalized uppercase alphanumeric).
var vatChecksums = map[choros.Alpha2]func(string) bool{
	"AR": validateARCUIT,
	"AT": validateATUID,
	"AU": validateAUABN,
	"BE": validateBEVAT,
	"BR": validateBRTaxID,
	"CH": validateCHUID,
	"CL": validateCLRUT,
	"DE": validateDEUStID,
	"DK": validateDKCVR,
	"ES": validateESNIF,
	"FI": validateFIALV,
	"FR": validateFRTVA,
	"GB": validateGBVAT,
	"IN": validateINGSTIN,
	"IT": validateITPIVA,
	"JP": validateJPCorporate,
	"NL": validateNLBTW,
	"PL": validatePLNIP,
	"PT": validatePTNIF,
}

func stripOptionalPrefix(s, prefix string) string {
	return strings.TrimPrefix(s, prefix)
}

func allSameChar(s string) bool {
	if len(s) <= 1 {
		return true
	}
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

// validateBRTaxID validates Brazilian CPF (11 digits) and CNPJ (14 digits) via Mod-11.
func validateBRTaxID(s string) bool {
	s = stripOptionalPrefix(s, "BR")
	if allSameChar(s) {
		return false
	}
	switch len(s) {
	case 11: // CPF
		return checkBRCPF(s)
	case 14: // CNPJ
		return checkBRCNPJ(s)
	default:
		return false
	}
}

func checkBRCPF(d string) bool {
	sum := 0
	for i := range 9 {
		sum += int(d[i]-'0') * (10 - i)
	}
	r := (sum * 10) % 11
	if r == 10 {
		r = 0
	}
	if r != int(d[9]-'0') {
		return false
	}
	sum = 0
	for i := range 10 {
		sum += int(d[i]-'0') * (11 - i)
	}
	r = (sum * 10) % 11
	if r == 10 {
		r = 0
	}
	return r == int(d[10]-'0')
}

func checkBRCNPJ(d string) bool {
	w1 := [12]int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := range 12 {
		sum += int(d[i]-'0') * w1[i]
	}
	r := sum % 11
	d1 := 0
	if r >= 2 {
		d1 = 11 - r
	}
	if d1 != int(d[12]-'0') {
		return false
	}
	w2 := [13]int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := range 13 {
		sum += int(d[i]-'0') * w2[i]
	}
	r = sum % 11
	d2 := 0
	if r >= 2 {
		d2 = 11 - r
	}
	return d2 == int(d[13]-'0')
}

// validateAUABN validates Australian Business Number (11 digits, Mod-89).
func validateAUABN(s string) bool {
	s = stripOptionalPrefix(s, "AU")
	if len(s) != 11 {
		return false
	}
	weights := [11]int{10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19}
	first := int(s[0]-'0') - 1
	if first < 0 {
		return false
	}
	sum := first * weights[0]
	for i := 1; i < 11; i++ {
		sum += int(s[i]-'0') * weights[i]
	}
	return sum%89 == 0
}

// validateARCUIT validates Argentine CUIT/CUIL (11 digits, Mod-11).
func validateARCUIT(s string) bool {
	s = stripOptionalPrefix(s, "AR")
	if len(s) != 11 {
		return false
	}
	weights := [10]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := range 10 {
		sum += int(s[i]-'0') * weights[i]
	}
	rem := 11 - (sum % 11)
	if rem == 11 {
		rem = 0
	} else if rem == 10 {
		return false
	}
	return rem == int(s[10]-'0')
}

// validateCLRUT validates Chilean RUT (7-8 digits + check digit 0-9/K, Mod-11).
func validateCLRUT(s string) bool {
	s = stripOptionalPrefix(s, "CL")
	if len(s) < 8 || len(s) > 9 {
		return false
	}
	body := s[:len(s)-1]
	check := s[len(s)-1]
	sum := 0
	mult := 2
	for i := len(body) - 1; i >= 0; i-- {
		sum += int(body[i]-'0') * mult
		mult++
		if mult > 7 {
			mult = 2
		}
	}
	rem := 11 - (sum % 11)
	switch rem {
	case 11:
		return check == '0'
	case 10:
		return check == 'K'
	default:
		return check == byte('0'+rem)
	}
}

// validateBEVAT validates Belgian VAT (10 digits starting with 0 or 1, Mod-97).
func validateBEVAT(s string) bool {
	s = stripOptionalPrefix(s, "BE")
	if len(s) != 10 {
		return false
	}
	base := 0
	for i := range 8 {
		base = base*10 + int(s[i]-'0')
	}
	check := int(s[8]-'0')*10 + int(s[9]-'0')
	return 97-(base%97) == check
}

// validateDKCVR validates Danish CVR/SE number (8 digits, weighted Mod-11).
func validateDKCVR(s string) bool {
	s = stripOptionalPrefix(s, "DK")
	if len(s) != 8 {
		return false
	}
	weights := [8]int{2, 7, 6, 5, 4, 3, 2, 1}
	sum := 0
	for i := range 8 {
		sum += int(s[i]-'0') * weights[i]
	}
	return sum%11 == 0
}

// validateFIALV validates Finnish ALV/Y-tunnus (8 digits, weighted Mod-11).
func validateFIALV(s string) bool {
	s = stripOptionalPrefix(s, "FI")
	if len(s) != 8 {
		return false
	}
	weights := [7]int{7, 9, 10, 5, 8, 4, 2}
	sum := 0
	for i := range 7 {
		sum += int(s[i]-'0') * weights[i]
	}
	rem := sum % 11
	if rem == 1 {
		return false
	}
	check := 0
	if rem > 1 {
		check = 11 - rem
	}
	return check == int(s[7]-'0')
}

// validateFRTVA validates French TVA intracommunautaire (2-char key + 9-digit SIREN).
func validateFRTVA(s string) bool {
	s = stripOptionalPrefix(s, "FR")
	if len(s) != 11 {
		return false
	}
	// Numeric keys follow (12 + 3*(SIREN % 97)) % 97.
	if s[0] >= '0' && s[0] <= '9' && s[1] >= '0' && s[1] <= '9' {
		key := int(s[0]-'0')*10 + int(s[1]-'0')
		siren := 0
		for i := 2; i < 11; i++ {
			siren = siren*10 + int(s[i]-'0')
		}
		return (12+3*(siren%97))%97 == key
	}
	// Alphanumeric keys omit O and I; format already checked by regex.
	return true
}

// validateJPCorporate validates Japanese 13-digit Corporate Number (Houjin Bangou).
func validateJPCorporate(s string) bool {
	s = stripOptionalPrefix(s, "JP")
	s = stripOptionalPrefix(s, "T")
	if len(s) != 13 {
		return false
	}
	sum := 0
	for i := 1; i < 13; i++ {
		d := int(s[i] - '0')
		// Positions counted from right (1..12): odd weight 1, even weight 2.
		posFromRight := 13 - i
		if posFromRight%2 == 0 {
			sum += d * 2
		} else {
			sum += d
		}
	}
	check := 9 - (sum % 9)
	return check == int(s[0]-'0')
}

// validateNLBTW validates Dutch BTW-ID via either modern Mod-97 (since 2020) or classic 11-proof.
func validateNLBTW(s string) bool {
	full := s
	if !strings.HasPrefix(full, "NL") {
		full = "NL" + full
	}
	if len(full) != 14 {
		return false
	}
	// Modern Dutch BTW-ID: Mod-97 on "NL"+9digits+"B"+2digits == 1.
	rem := 0
	for i := 0; i < len(full); i++ {
		c := full[i]
		if c >= '0' && c <= '9' {
			rem = (rem*10 + int(c-'0')) % 97
		} else {
			rem = (rem*100 + int(c-'A') + 10) % 97
		}
	}
	if rem == 1 {
		return true
	}
	// Classic Dutch corporate 11-proof on the 9-digit RSIN portion.
	digits := full[2:11]
	sum := 0
	for i := range 8 {
		sum += int(digits[i]-'0') * (9 - i)
	}
	sum -= int(digits[8] - '0')
	return sum%11 == 0
}

// validatePLNIP validates Polish NIP (10 digits, weighted Mod-11).
func validatePLNIP(s string) bool {
	s = stripOptionalPrefix(s, "PL")
	if len(s) != 10 {
		return false
	}
	weights := [9]int{6, 5, 7, 2, 3, 4, 5, 6, 7}
	sum := 0
	for i := range 9 {
		sum += int(s[i]-'0') * weights[i]
	}
	rem := sum % 11
	return rem != 10 && rem == int(s[9]-'0')
}

// validatePTNIF validates Portuguese NIF (9 digits, weighted Mod-11).
func validatePTNIF(s string) bool {
	s = stripOptionalPrefix(s, "PT")
	if len(s) != 9 {
		return false
	}
	sum := 0
	for i := range 8 {
		sum += int(s[i]-'0') * (9 - i)
	}
	rem := 11 - (sum % 11)
	if rem >= 10 {
		rem = 0
	}
	return rem == int(s[8]-'0')
}

// validateATUID validates Austrian UID (ATU + 8 digits, weighted Luhn-style Mod-10).
func validateATUID(s string) bool {
	s = stripOptionalPrefix(s, "AT")
	s = stripOptionalPrefix(s, "U")
	if len(s) != 8 {
		return false
	}
	sum := 0
	for i := range 7 {
		d := int(s[i] - '0')
		if i%2 == 1 {
			d *= 2
			if d > 9 {
				d = d/10 + d%10
			}
		}
		sum += d
	}
	check := (10 - (sum+4)%10) % 10
	return check == int(s[7]-'0')
}

// validateCHUID validates Swiss UID (CHE + 9 digits + optional MWST/TVA/IVA, Mod-11).
func validateCHUID(s string) bool {
	s = stripOptionalPrefix(s, "CHE")
	if len(s) < 9 {
		return false
	}
	digits := s[:9]
	weights := [8]int{5, 4, 3, 2, 7, 6, 5, 4}
	sum := 0
	for i := range 8 {
		sum += int(digits[i]-'0') * weights[i]
	}
	rem := 11 - (sum % 11)
	if rem == 11 {
		rem = 0
	} else if rem == 10 {
		return false
	}
	return rem == int(digits[8]-'0')
}

// validateDEUStID validates German USt-IdNr. (9 digits, ISO 7064 Mod 11,10).
func validateDEUStID(s string) bool {
	s = stripOptionalPrefix(s, "DE")
	if len(s) != 9 {
		return false
	}
	prod := 10
	for i := range 8 {
		sum := (int(s[i]-'0') + prod) % 10
		if sum == 0 {
			sum = 10
		}
		prod = (2 * sum) % 11
	}
	check := 11 - prod
	if check == 10 {
		check = 0
	}
	return check == int(s[8]-'0')
}

// validateESNIF validates Spanish NIF/DNI, NIE, and CIF check character.
func validateESNIF(s string) bool {
	s = stripOptionalPrefix(s, "ES")
	if len(s) != 9 {
		return false
	}
	const dniLetters = "TRWAGMYFPDXBNJZSQVHLCKE"
	first := s[0]
	last := s[8]

	// DNI (8 digits + letter) or NIE (X/Y/Z + 7 digits + letter).
	if (first >= '0' && first <= '9') || first == 'X' || first == 'Y' || first == 'Z' {
		num := 0
		switch first {
		case 'X':
			num = 0
		case 'Y':
			num = 1
		case 'Z':
			num = 2
		default:
			num = int(first - '0')
		}
		for i := 1; i < 8; i++ {
			num = num*10 + int(s[i]-'0')
		}
		return last == dniLetters[num%23]
	}

	// CIF (org letter + 7 digits + control digit or letter J..I).
	evenSum := 0
	oddSum := 0
	for i := 1; i < 8; i++ {
		d := int(s[i] - '0')
		if i%2 == 0 {
			evenSum += d
		} else {
			p := d * 2
			oddSum += p/10 + p%10
		}
	}
	unit := (evenSum + oddSum) % 10
	ctrl := (10 - unit) % 10
	const cifLetters = "JABCDEFGHI"
	switch first {
	case 'K', 'P', 'Q', 'S', 'N', 'W':
		return last == cifLetters[ctrl]
	case 'A', 'B', 'E', 'H':
		return last == byte('0'+ctrl)
	default:
		return last == byte('0'+ctrl) || last == cifLetters[ctrl]
	}
}

// validateGBVAT validates UK 9-digit (and 12-digit branch) VAT numbers via Mod-97.
// Government department (GD) and health authority (HA) codes have no checksum.
func validateGBVAT(s string) bool {
	s = stripOptionalPrefix(s, "GB")
	if strings.HasPrefix(s, "GD") || strings.HasPrefix(s, "HA") {
		return true
	}
	if len(s) != 9 && len(s) != 12 {
		return false
	}
	digits := s[:9]
	sum := 0
	for i := range 7 {
		sum += int(digits[i]-'0') * (8 - i)
	}
	check := int(digits[7]-'0')*10 + int(digits[8]-'0')
	// Standard Mod-97: (sum + check) % 97 == 0, or modern 9797 series: (sum + check + 55) % 97 == 0.
	return (sum+check)%97 == 0 || (sum+check+55)%97 == 0
}

// validateINGSTIN validates Indian 15-character GSTIN using Luhn Mod-36.
func validateINGSTIN(s string) bool {
	if len(s) != 15 {
		return false
	}
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	sum := 0
	for i := range 14 {
		idx := strings.IndexByte(alphabet, s[i])
		if idx < 0 {
			return false
		}
		factor := 1
		if i%2 == 1 {
			factor = 2
		}
		p := idx * factor
		sum += p/36 + p%36
	}
	check := (36 - (sum % 36)) % 36
	return s[14] == alphabet[check]
}

// validateITPIVA validates Italian 11-digit Partita IVA via Luhn-variant Mod-10.
func validateITPIVA(s string) bool {
	s = stripOptionalPrefix(s, "IT")
	if len(s) != 11 {
		return false
	}
	sum := 0
	for i := range 10 {
		d := int(s[i] - '0')
		if i%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	check := (10 - (sum % 10)) % 10
	return check == int(s[10]-'0')
}

// allVATSpecs is sorted by Country code and covers all 27 EU member states plus major global economies.
var allVATSpecs = []VATSpec{
	{Country: "AE", Name: "TRN", Pattern: `[0-9]{15}`, HasChecksum: false},
	{Country: "AR", Name: "CUIT", Prefix: "AR", Pattern: `(?:AR)?[0-9]{11}`, HasChecksum: true},
	{Country: "AT", Name: "UID", Prefix: "ATU", Pattern: `(?:AT)?U[0-9]{8}`, HasChecksum: true},
	{Country: "AU", Name: "ABN", Prefix: "AU", Pattern: `(?:AU)?[0-9]{11}`, HasChecksum: true},
	{Country: "BE", Name: "BTW/TVA", Prefix: "BE", Pattern: `(?:BE)?[01][0-9]{9}`, HasChecksum: true},
	{Country: "BG", Name: "VAT", Prefix: "BG", Pattern: `(?:BG)?[0-9]{9,10}`, HasChecksum: false},
	{Country: "BR", Name: "CPF/CNPJ", Prefix: "BR", Pattern: `(?:BR)?(?:[0-9]{11}|[0-9]{14})`, HasChecksum: true},
	{Country: "CA", Name: "BN/GST", Pattern: `[0-9]{9}(?:RT[0-9]{4})?`, HasChecksum: false},
	{Country: "CH", Name: "UID/MWST", Prefix: "CHE", Pattern: `CHE[0-9]{9}(?:MWST|TVA|IVA)?`, HasChecksum: true},
	{Country: "CL", Name: "RUT", Prefix: "CL", Pattern: `(?:CL)?[0-9]{7,8}[0-9K]`, HasChecksum: true},
	{Country: "CO", Name: "NIT", Pattern: `[0-9]{9,10}`, HasChecksum: false},
	{Country: "CY", Name: "VAT", Prefix: "CY", Pattern: `(?:CY)?[0-9]{8}[A-Z]`, HasChecksum: false},
	{Country: "CZ", Name: "DIČ", Prefix: "CZ", Pattern: `(?:CZ)?[0-9]{8,10}`, HasChecksum: false},
	{Country: "DE", Name: "USt-IdNr.", Prefix: "DE", Pattern: `(?:DE)?[1-9][0-9]{8}`, HasChecksum: true},
	{Country: "DK", Name: "CVR/SE", Prefix: "DK", Pattern: `(?:DK)?[0-9]{8}`, HasChecksum: true},
	{Country: "EE", Name: "KMKR", Prefix: "EE", Pattern: `(?:EE)?[0-9]{9}`, HasChecksum: false},
	{Country: "ES", Name: "NIF/CIF", Prefix: "ES", Pattern: `(?:ES)?(?:[A-Z0-9][0-9]{7}[A-Z0-9])`, HasChecksum: true},
	{Country: "FI", Name: "ALV", Prefix: "FI", Pattern: `(?:FI)?[0-9]{8}`, HasChecksum: true},
	{Country: "FR", Name: "TVA", Prefix: "FR", Pattern: `(?:FR)?[0-9A-HJ-NP-Z]{2}[0-9]{9}`, HasChecksum: true},
	{Country: "GB", Name: "VAT", Prefix: "GB", Pattern: `(?:GB)?(?:[0-9]{9}|[0-9]{12}|GD[0-4][0-9]{2}|HA[5-9][0-9]{2})`, HasChecksum: true},
	{Country: "GR", Name: "AFM", Prefix: "EL", Pattern: `(?:EL|GR)?[0-9]{9}`, HasChecksum: false},
	{Country: "HR", Name: "OIB", Prefix: "HR", Pattern: `(?:HR)?[0-9]{11}`, HasChecksum: false},
	{Country: "HU", Name: "ANUM", Prefix: "HU", Pattern: `(?:HU)?[0-9]{8}`, HasChecksum: false},
	{Country: "IE", Name: "VAT", Prefix: "IE", Pattern: `(?:IE)?(?:[0-9][A-Z0-9+*][0-9]{5}[A-Z]{1,2}|[0-9]{7}[A-W]I?)`, HasChecksum: false},
	{Country: "IL", Name: "VAT", Pattern: `[0-9]{9}`, HasChecksum: false},
	{Country: "IN", Name: "GSTIN", Pattern: `[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]`, HasChecksum: true},
	{Country: "IS", Name: "VSK", Prefix: "IS", Pattern: `(?:IS)?[0-9]{5,6}`, HasChecksum: false},
	{Country: "IT", Name: "P.IVA", Prefix: "IT", Pattern: `(?:IT)?[0-9]{11}`, HasChecksum: true},
	{Country: "JP", Name: "Corporate Number", Prefix: "T", Pattern: `(?:JP)?T?[0-9]{13}`, HasChecksum: true},
	{Country: "KR", Name: "BRN", Pattern: `[0-9]{10}`, HasChecksum: false},
	{Country: "LT", Name: "PVM", Prefix: "LT", Pattern: `(?:LT)?(?:[0-9]{9}|[0-9]{12})`, HasChecksum: false},
	{Country: "LU", Name: "TVA", Prefix: "LU", Pattern: `(?:LU)?[0-9]{8}`, HasChecksum: false},
	{Country: "LV", Name: "PVN", Prefix: "LV", Pattern: `(?:LV)?[0-9]{11}`, HasChecksum: false},
	{Country: "MT", Name: "VAT", Prefix: "MT", Pattern: `(?:MT)?[0-9]{8}`, HasChecksum: false},
	{Country: "MX", Name: "RFC", Pattern: `[A-Z&Ñ]{3,4}[0-9]{6}[A-Z0-9]{3}`, HasChecksum: false},
	{Country: "NL", Name: "BTW", Prefix: "NL", Pattern: `(?:NL)?[0-9]{9}B[0-9]{2}`, HasChecksum: true},
	{Country: "NO", Name: "MVA", Prefix: "NO", Pattern: `(?:NO)?[0-9]{9}(?:MVA)?`, HasChecksum: false},
	{Country: "NZ", Name: "GST/IRD", Pattern: `[0-9]{8,9}`, HasChecksum: false},
	{Country: "PL", Name: "NIP", Prefix: "PL", Pattern: `(?:PL)?[0-9]{10}`, HasChecksum: true},
	{Country: "PT", Name: "NIF", Prefix: "PT", Pattern: `(?:PT)?[0-9]{9}`, HasChecksum: true},
	{Country: "RO", Name: "CIF", Prefix: "RO", Pattern: `(?:RO)?[0-9]{2,10}`, HasChecksum: false},
	{Country: "RS", Name: "PIB", Prefix: "RS", Pattern: `(?:RS)?[0-9]{9}`, HasChecksum: false},
	{Country: "SA", Name: "VAT", Pattern: `3[0-9]{13}3`, HasChecksum: false},
	{Country: "SE", Name: "Moms", Prefix: "SE", Pattern: `(?:SE)?[0-9]{10}01`, HasChecksum: false},
	{Country: "SG", Name: "GST/UEN", Pattern: `(?:[A-Z0-9]{8,10}|[0-9]{8}[A-Z])`, HasChecksum: false},
	{Country: "SI", Name: "ID za DDV", Prefix: "SI", Pattern: `(?:SI)?[0-9]{8}`, HasChecksum: false},
	{Country: "SK", Name: "IČ DPH", Prefix: "SK", Pattern: `(?:SK)?[0-9]{10}`, HasChecksum: false},
	{Country: "TR", Name: "VKN", Prefix: "TR", Pattern: `(?:TR)?[0-9]{10}`, HasChecksum: false},
	{Country: "UA", Name: "EDRPOU/IPN", Pattern: `[0-9]{8,12}`, HasChecksum: false},
	{Country: "US", Name: "EIN", Pattern: `[0-9]{9}`, HasChecksum: false},
	{Country: "ZA", Name: "VAT", Pattern: `4[0-9]{9}`, HasChecksum: false},
}
