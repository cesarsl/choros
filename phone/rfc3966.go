package phone

import (
	"fmt"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// maxExtensionDigits is a library limit. RFC 3966 does not set one.
const maxExtensionDigits = 20

// extensionMarkers precede the digits of an extension in written numbers.
var extensionMarkers = [...]string{";ext=", "extension", "ext.", "ext", "x"}

// RFC3966 returns n as a global "tel:" URI, such as "tel:+16502530000;ext=123".
// An empty extension is omitted. It returns false when n.E164 is not "+" followed
// by 4 to 15 digits, or when extension has other characters than digits or more
// than 20 of them. It does not check that the number is assigned or valid.
func (n Number) RFC3966(extension string) (string, bool) {
	digits, ok := strings.CutPrefix(n.E164, "+")
	if !ok || !allDigits(digits) || !validE164Length(len(digits)) {
		return "", false
	}
	uri := "tel:" + n.E164
	if extension == "" {
		return uri, true
	}
	if !allDigits(extension) || len(extension) > maxExtensionDigits {
		return "", false
	}
	return uri + ";ext=" + extension, true
}

// ParseWithExtension parses raw like [Parse] and also accepts a trailing
// extension or an RFC 3966 "tel:" URI. It returns the extension's digits, or ""
// when there is none.
//
// Written extensions use "ext", "ext.", "extension", "x" or ";ext=" in any case,
// followed by 1 to 20 digits, as in "(650) 253-0000 ext. 123". URIs must hold a
// global number starting with "+". Their unknown parameters are ignored, except
// that mandatory ones ("m-") are rejected as RFC 3966 requires. Returned errors
// wrap ErrInvalidNumber.
func ParseWithExtension(raw string, defaultCountry choros.Alpha2) (Number, string, error) {
	s := strings.TrimSpace(raw)
	if len(s) >= 4 && strings.EqualFold(s[:4], "tel:") {
		return parseTelURI(s[4:], raw)
	}
	number, extension := splitExtension(s)
	if len(extension) > maxExtensionDigits {
		return Number{}, "", fmt.Errorf("%w: extension too long in %q", ErrInvalidNumber, raw)
	}
	n, err := Parse(number, defaultCountry)
	if err != nil {
		return Number{}, "", err
	}
	return n, extension, nil
}

func splitExtension(s string) (number, extension string) {
	head := strings.TrimRight(s, "0123456789")
	extension = s[len(head):]
	if extension == "" {
		return s, ""
	}
	head = strings.TrimRight(head, " \t")
	for _, marker := range extensionMarkers {
		if i := len(head) - len(marker); i > 0 && strings.ToLower(head[i:]) == marker {
			return strings.TrimRight(head[:i], " \t,"), extension
		}
	}
	return s, ""
}

func parseTelURI(s, raw string) (Number, string, error) {
	invalid := func(reason string) (Number, string, error) {
		return Number{}, "", fmt.Errorf("%w: %s in %q", ErrInvalidNumber, reason, raw)
	}
	number, params, hasParams := strings.Cut(s, ";")
	if !strings.HasPrefix(number, "+") {
		return invalid("tel URI without a global number")
	}
	if strings.ContainsAny(number, " \t") {
		return invalid("space")
	}
	extension := ""
	seen := map[string]bool{}
	for hasParams {
		var param string
		param, params, hasParams = strings.Cut(params, ";")
		name, value, _ := strings.Cut(param, "=")
		name = strings.ToLower(name)
		if name == "" || seen[name] {
			return invalid("empty or repeated parameter")
		}
		seen[name] = true
		switch {
		case name == "ext":
			digits, ok := textfold.Digits(value)
			if !ok || digits == "" || len(digits) > maxExtensionDigits || strings.ContainsAny(value, " \t") {
				return invalid("invalid extension")
			}
			extension = digits
		case name == "phone-context":
			return invalid("phone-context on a global number")
		case strings.HasPrefix(name, "m-"):
			return invalid("unsupported mandatory parameter")
		}
	}
	if seen["ext"] && seen["isub"] {
		return invalid("both ext and isub")
	}
	n, err := ParseE164(number)
	if err != nil {
		return Number{}, "", err
	}
	return n, extension, nil
}

func allDigits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}
