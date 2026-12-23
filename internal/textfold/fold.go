// Package textfold provides zero-dependency Unicode lowercasing and Latin
// diacritic folding for case- and accent-insensitive name lookups.
package textfold

import (
	"strings"
	"unicode"
)

// Fold trims whitespace, lowercases s, strips accents and optional vowel points,
// normalizes typographic apostrophes, and folds common Latin diacritics and
// ligatures to plain ASCII equivalents (e.g. "São Paulo" -> "sao paulo",
// "Türkiye" -> "turkiye", "Åland" -> "aland", "Côte d’Ivoire" -> "cote d'ivoire").
func Fold(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Fast path for pure ASCII.
	if isASCII(s) {
		return strings.ToLower(s)
	}

	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if isDiacritic(r) {
			// Handles NFD input and Turkish İ -> i + combining dot.
			continue
		}
		if rep, ok := latinFold[r]; ok {
			b.WriteString(rep)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// isDiacritic reports whether r is a nonspacing mark that readers can leave out:
// accents shared between scripts, Arabic and Hebrew points, and the Devanagari
// nukta. In Indic and Southeast Asian scripts, other nonspacing marks are vowels
// and consonant signs, so dropping them would turn one word into another.
func isDiacritic(r rune) bool {
	return unicode.Is(unicode.Mn, r) &&
		(r == '\u093c' || unicode.In(r, unicode.Inherited, unicode.Arabic, unicode.Hebrew))
}

var latinFold = map[rune]string{
	// Typographic apostrophes/quotes
	'\u2018': "'", '\u2019': "'", '\u02bc': "'",
	// Latin-1 Supplement
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae",
	'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ð': "d", 'ñ': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u",
	'ý': "y", 'ÿ': "y", 'þ': "th", 'ß': "ss",
	// Latin Extended-A
	'ā': "a", 'ă': "a", 'ą': "a",
	'ć': "c", 'ĉ': "c", 'ċ': "c", 'č': "c",
	'ď': "d", 'đ': "d",
	'ē': "e", 'ĕ': "e", 'ė': "e", 'ę': "e", 'ě': "e",
	'ĝ': "g", 'ğ': "g", 'ġ': "g", 'ģ': "g",
	'ĥ': "h", 'ħ': "h",
	'ĩ': "i", 'ī': "i", 'ĭ': "i", 'į': "i", 'ı': "i",
	'ĳ': "ij", 'ĵ': "j", 'ķ': "k", 'ĸ': "k",
	'ĺ': "l", 'ļ': "l", 'ľ': "l", 'ŀ': "l", 'ł': "l",
	'ń': "n", 'ņ': "n", 'ň': "n", 'ŉ': "n", 'ŋ': "n",
	'ō': "o", 'ŏ': "o", 'ő': "o", 'œ': "oe",
	'ŕ': "r", 'ŗ': "r", 'ř': "r",
	'ś': "s", 'ŝ': "s", 'ş': "s", 'š': "s",
	'ţ': "t", 'ť': "t", 'ŧ': "t",
	'ũ': "u", 'ū': "u", 'ŭ': "u", 'ů': "u", 'ű': "u", 'ų': "u",
	'ŵ': "w", 'ŷ': "y",
	'ź': "z", 'ż': "z", 'ž': "z",
	// Latin Extended-B (selected country/subdivision characters: Romanian ș/ț, Vietnamese ơ/ư, etc.)
	'ơ': "o", 'ư': "u", 'ș': "s", 'ț': "t",
	// Latin Extended Additional (Vietnamese & Welsh/African transliterations)
	'ạ': "a", 'ả': "a", 'ấ': "a", 'ầ': "a", 'ẩ': "a", 'ẫ': "a", 'ậ': "a",
	'ắ': "a", 'ằ': "a", 'ẳ': "a", 'ẵ': "a", 'ặ': "a",
	'ẹ': "e", 'ẻ': "e", 'ẽ': "e", 'ế': "e", 'ề': "e", 'ể': "e", 'ễ': "e", 'ệ': "e",
	'ỉ': "i", 'ị': "i",
	'ọ': "o", 'ỏ': "o", 'ố': "o", 'ồ': "o", 'ổ': "o", 'ỗ': "o", 'ộ': "o",
	'ớ': "o", 'ờ': "o", 'ở': "o", 'ỡ': "o", 'ợ': "o",
	'ụ': "u", 'ủ': "u", 'ứ': "u", 'ừ': "u", 'ử': "u", 'ữ': "u", 'ự': "u",
	'ỳ': "y", 'ỵ': "y", 'ỷ': "y", 'ỹ': "y",
	'ḉ': "c", 'ḍ': "d", 'ḥ': "h", 'ṇ': "n", 'ṛ': "r", 'ṣ': "s", 'ṭ': "t", 'ẓ': "z",
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// UpperASCII preserves non-ASCII input so it cannot become a valid ASCII
// identifier through Unicode case conversion (for example, uſ to US).
func UpperASCII(s string) string {
	if !isASCII(s) {
		return s
	}
	return strings.ToUpper(s)
}

// CodeOr returns s unchanged when known reports that it is already a valid code,
// so valid codes skip trimming and case conversion. Otherwise it returns Code(s).
func CodeOr[T ~string](s T, known func(T) bool) T {
	if known(s) {
		return s
	}
	return Code(s)
}

// Lookup returns m[code], or the entry for Code(code) when code is not a key.
// Valid codes need a single map access and skip trimming and case conversion.
func Lookup[K ~string, V any](m map[K]V, code K) (V, bool) {
	if v, ok := m[code]; ok {
		return v, true
	}
	v, ok := m[Code(code)]
	return v, ok
}

// Digits returns the ASCII digits of a phone number, skipping spaces, tabs,
// hyphens, dots and parentheses. It reports false for any other character.
func Digits(s string) (string, bool) {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			b.WriteByte(c)
		case ' ', '\t', '-', '.', '(', ')':
		default:
			return "", false
		}
	}
	return b.String(), true
}

// Code trims surrounding space and upper-cases ASCII letters, keeping the type of s.
// It normalizes user-supplied codes before a lookup. Non-ASCII input is not
// case-converted (see UpperASCII).
func Code[T ~string](s T) T {
	return T(UpperASCII(strings.TrimSpace(string(s))))
}

// LowerASCII is the lowercase counterpart of UpperASCII.
func LowerASCII(s string) string {
	if !isASCII(s) {
		return s
	}
	return strings.ToLower(s)
}

// IsASCIIAlpha reports whether s is non-empty and consists solely of ASCII letters.
func IsASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return len(s) > 0
}

// IsASCIIDigit reports whether s is non-empty and consists solely of ASCII digits.
func IsASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// TitleCaseASCII formats a 4-letter ASCII script subtag in ISO 15924 Title Case (e.g. "Latn").
func TitleCaseASCII(s string) string {
	if s == "" || !isASCII(s) {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

// Words folds s and joins its runs of letters, numbers and the marks attached to
// them with single spaces.
// Search compares queries and labels in this form.
func Words(s string) string {
	return strings.Join(strings.FieldsFunc(Fold(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.In(r, unicode.Mn, unicode.Mc)
	}), " ")
}

// RuneMask returns a 64-bit set of the runes in s, used to skip labels that cannot
// match. A missing rune rules out a substring match, and a single edit can remove at
// most one distinct query rune. Collisions only cause extra rank checks.
func RuneMask(s string) uint64 {
	var mask uint64
	for _, r := range s {
		mask |= 1 << (r & 63)
	}
	return mask
}
