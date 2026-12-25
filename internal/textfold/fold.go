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
		if rep, ok := foldLatin(r); ok {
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

func foldLatin(r rune) (string, bool) {
	switch r {
	case '\u2018':
		return "'", true
	case '\u2019':
		return "'", true
	case '\u02bc':
		return "'", true
	case 'à':
		return "a", true
	case 'á':
		return "a", true
	case 'â':
		return "a", true
	case 'ã':
		return "a", true
	case 'ä':
		return "a", true
	case 'å':
		return "a", true
	case 'æ':
		return "ae", true
	case 'ç':
		return "c", true
	case 'è':
		return "e", true
	case 'é':
		return "e", true
	case 'ê':
		return "e", true
	case 'ë':
		return "e", true
	case 'ì':
		return "i", true
	case 'í':
		return "i", true
	case 'î':
		return "i", true
	case 'ï':
		return "i", true
	case 'ð':
		return "d", true
	case 'ñ':
		return "n", true
	case 'ò':
		return "o", true
	case 'ó':
		return "o", true
	case 'ô':
		return "o", true
	case 'õ':
		return "o", true
	case 'ö':
		return "o", true
	case 'ø':
		return "o", true
	case 'ù':
		return "u", true
	case 'ú':
		return "u", true
	case 'û':
		return "u", true
	case 'ü':
		return "u", true
	case 'ý':
		return "y", true
	case 'ÿ':
		return "y", true
	case 'þ':
		return "th", true
	case 'ß':
		return "ss", true
	case 'ā':
		return "a", true
	case 'ă':
		return "a", true
	case 'ą':
		return "a", true
	case 'ć':
		return "c", true
	case 'ĉ':
		return "c", true
	case 'ċ':
		return "c", true
	case 'č':
		return "c", true
	case 'ď':
		return "d", true
	case 'đ':
		return "d", true
	case 'ē':
		return "e", true
	case 'ĕ':
		return "e", true
	case 'ė':
		return "e", true
	case 'ę':
		return "e", true
	case 'ě':
		return "e", true
	case 'ĝ':
		return "g", true
	case 'ğ':
		return "g", true
	case 'ġ':
		return "g", true
	case 'ģ':
		return "g", true
	case 'ĥ':
		return "h", true
	case 'ħ':
		return "h", true
	case 'ĩ':
		return "i", true
	case 'ī':
		return "i", true
	case 'ĭ':
		return "i", true
	case 'į':
		return "i", true
	case 'ı':
		return "i", true
	case 'ĳ':
		return "ij", true
	case 'ĵ':
		return "j", true
	case 'ķ':
		return "k", true
	case 'ĸ':
		return "k", true
	case 'ĺ':
		return "l", true
	case 'ļ':
		return "l", true
	case 'ľ':
		return "l", true
	case 'ŀ':
		return "l", true
	case 'ł':
		return "l", true
	case 'ń':
		return "n", true
	case 'ņ':
		return "n", true
	case 'ň':
		return "n", true
	case 'ŉ':
		return "n", true
	case 'ŋ':
		return "n", true
	case 'ō':
		return "o", true
	case 'ŏ':
		return "o", true
	case 'ő':
		return "o", true
	case 'œ':
		return "oe", true
	case 'ŕ':
		return "r", true
	case 'ŗ':
		return "r", true
	case 'ř':
		return "r", true
	case 'ś':
		return "s", true
	case 'ŝ':
		return "s", true
	case 'ş':
		return "s", true
	case 'š':
		return "s", true
	case 'ţ':
		return "t", true
	case 'ť':
		return "t", true
	case 'ŧ':
		return "t", true
	case 'ũ':
		return "u", true
	case 'ū':
		return "u", true
	case 'ŭ':
		return "u", true
	case 'ů':
		return "u", true
	case 'ű':
		return "u", true
	case 'ų':
		return "u", true
	case 'ŵ':
		return "w", true
	case 'ŷ':
		return "y", true
	case 'ź':
		return "z", true
	case 'ż':
		return "z", true
	case 'ž':
		return "z", true
	case 'ơ':
		return "o", true
	case 'ư':
		return "u", true
	case 'ș':
		return "s", true
	case 'ț':
		return "t", true
	case 'ạ':
		return "a", true
	case 'ả':
		return "a", true
	case 'ấ':
		return "a", true
	case 'ầ':
		return "a", true
	case 'ẩ':
		return "a", true
	case 'ẫ':
		return "a", true
	case 'ậ':
		return "a", true
	case 'ắ':
		return "a", true
	case 'ằ':
		return "a", true
	case 'ẳ':
		return "a", true
	case 'ẵ':
		return "a", true
	case 'ặ':
		return "a", true
	case 'ẹ':
		return "e", true
	case 'ẻ':
		return "e", true
	case 'ẽ':
		return "e", true
	case 'ế':
		return "e", true
	case 'ề':
		return "e", true
	case 'ể':
		return "e", true
	case 'ễ':
		return "e", true
	case 'ệ':
		return "e", true
	case 'ỉ':
		return "i", true
	case 'ị':
		return "i", true
	case 'ọ':
		return "o", true
	case 'ỏ':
		return "o", true
	case 'ố':
		return "o", true
	case 'ồ':
		return "o", true
	case 'ổ':
		return "o", true
	case 'ỗ':
		return "o", true
	case 'ộ':
		return "o", true
	case 'ớ':
		return "o", true
	case 'ờ':
		return "o", true
	case 'ở':
		return "o", true
	case 'ỡ':
		return "o", true
	case 'ợ':
		return "o", true
	case 'ụ':
		return "u", true
	case 'ủ':
		return "u", true
	case 'ứ':
		return "u", true
	case 'ừ':
		return "u", true
	case 'ử':
		return "u", true
	case 'ữ':
		return "u", true
	case 'ự':
		return "u", true
	case 'ỳ':
		return "y", true
	case 'ỵ':
		return "y", true
	case 'ỷ':
		return "y", true
	case 'ỹ':
		return "y", true
	case 'ḉ':
		return "c", true
	case 'ḍ':
		return "d", true
	case 'ḥ':
		return "h", true
	case 'ṇ':
		return "n", true
	case 'ṛ':
		return "r", true
	case 'ṣ':
		return "s", true
	case 'ṭ':
		return "t", true
	case 'ẓ':
		return "z", true
	default:
		return "", false
	}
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
