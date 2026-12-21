package choros

import (
	"database/sql/driver"
	"fmt"
	"math"
	"strings"

	"github.com/tabularium-orbis/choros/internal/codec"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Alpha2 represents an ISO 3166-1 alpha-2 country or territory code (e.g. "BR", "US").
type Alpha2 string

// String returns the string representation of the Alpha2 code.
func (a Alpha2) String() string { return string(a) }

// IsValid reports whether a is a recognized ISO 3166-1 alpha-2 code
// (including widely used user-assigned codes such as "XK").
func (a Alpha2) IsValid() bool {
	_, ok := byAlpha2[a]
	return ok
}

// IsUserAssigned reports whether a is a user-assigned code (such as "XK" for Kosovo)
// rather than an officially assigned ISO 3166-1 alpha-2 code.
func (a Alpha2) IsUserAssigned() bool {
	idx, ok := byAlpha2[a]
	return ok && allCountries[idx].UserAssigned
}

// Flag returns the Unicode regional indicator flag emoji for a (e.g. "BR" -> "🇧🇷"),
// or "" if a is not a valid Alpha2 code.
func (a Alpha2) Flag() string {
	if !a.IsValid() || len(a) != 2 {
		return ""
	}
	const regionalIndicatorA = rune(0x1F1E6)
	r1 := regionalIndicatorA + rune(a[0]-'A')
	r2 := regionalIndicatorA + rune(a[1]-'A')
	return string([]rune{r1, r2})
}

// AppendText implements encoding.TextAppender.
func (a Alpha2) AppendText(b []byte) ([]byte, error) {
	return append(b, a...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (a Alpha2) MarshalText() ([]byte, error) {
	return []byte(a), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (a *Alpha2) UnmarshalText(text []byte) error {
	candidate := Alpha2(textfold.UpperASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("choros: invalid ISO 3166-1 alpha-2 code %q", string(text))
	}
	*a = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (a Alpha2) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(a))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (a *Alpha2) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid alpha-2 JSON: %w", err)
	}
	return a.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (a Alpha2) Value() (driver.Value, error) {
	return string(a), nil
}

// Scan implements sql.Scanner with validation.
func (a *Alpha2) Scan(src any) error {
	return codec.ScanString(src, "choros.Alpha2", a.UnmarshalText)
}

// Alpha3 represents an ISO 3166-1 alpha-3 country or territory code (e.g. "BRA", "USA").
type Alpha3 string

// String returns the string representation of the Alpha3 code.
func (a Alpha3) String() string { return string(a) }

// IsValid reports whether a is a recognized ISO 3166-1 alpha-3 code.
func (a Alpha3) IsValid() bool {
	_, ok := byAlpha3[a]
	return ok
}

// AppendText implements encoding.TextAppender.
func (a Alpha3) AppendText(b []byte) ([]byte, error) {
	return append(b, a...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (a Alpha3) MarshalText() ([]byte, error) {
	return []byte(a), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (a *Alpha3) UnmarshalText(text []byte) error {
	candidate := Alpha3(textfold.UpperASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("choros: invalid ISO 3166-1 alpha-3 code %q", string(text))
	}
	*a = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (a Alpha3) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(a))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (a *Alpha3) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid alpha-3 JSON: %w", err)
	}
	return a.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (a Alpha3) Value() (driver.Value, error) {
	return string(a), nil
}

// Scan implements sql.Scanner with validation.
func (a *Alpha3) Scan(src any) error {
	return codec.ScanString(src, "choros.Alpha3", a.UnmarshalText)
}

// Numeric represents an ISO 3166-1 numeric-3 country code stored as a 3-character
// string to preserve leading zeros (e.g. "076" for Brazil, "840" for United States).
type Numeric string

// String returns the 3-digit string representation of the Numeric code.
func (n Numeric) String() string { return string(n) }

// IsValid reports whether n is a recognized ISO 3166-1 numeric-3 code.
func (n Numeric) IsValid() bool {
	_, ok := byNumeric[n]
	return ok
}

// AppendText implements encoding.TextAppender.
func (n Numeric) AppendText(b []byte) ([]byte, error) {
	return append(b, n...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (n Numeric) MarshalText() ([]byte, error) {
	return []byte(n), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (n *Numeric) UnmarshalText(text []byte) error {
	candidate := Numeric(strings.TrimSpace(string(text)))
	if !candidate.IsValid() {
		return fmt.Errorf("choros: invalid ISO 3166-1 numeric code %q", string(text))
	}
	*n = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (n Numeric) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(n))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (n *Numeric) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid numeric JSON: %w", err)
	}
	return n.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (n Numeric) Value() (driver.Value, error) {
	return string(n), nil
}

// Scan implements sql.Scanner with validation.
func (n *Numeric) Scan(src any) error {
	return codec.ScanString(src, "choros.Numeric", n.UnmarshalText)
}

// RegionCode represents a UN M.49 3-digit regional or continental code
// stored as a string to preserve leading zeros (e.g. "005" for South America).
type RegionCode string

// String returns the 3-digit string representation of the RegionCode.
func (r RegionCode) String() string { return string(r) }

// IsValid reports whether r is a recognized UN M.49 region code.
func (r RegionCode) IsValid() bool {
	_, ok := regionsByCode[r]
	return ok
}

// AppendText implements encoding.TextAppender.
func (r RegionCode) AppendText(b []byte) ([]byte, error) {
	return append(b, r...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (r RegionCode) MarshalText() ([]byte, error) {
	return []byte(r), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (r *RegionCode) UnmarshalText(text []byte) error {
	candidate := RegionCode(strings.TrimSpace(string(text)))
	if !candidate.IsValid() {
		return fmt.Errorf("choros: invalid UN M.49 region code %q", string(text))
	}
	*r = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (r RegionCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(r))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (r *RegionCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid region code JSON: %w", err)
	}
	return r.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (r RegionCode) Value() (driver.Value, error) {
	return string(r), nil
}

// Scan implements sql.Scanner with validation.
func (r *RegionCode) Scan(src any) error {
	return codec.ScanString(src, "choros.RegionCode", r.UnmarshalText)
}

// CallingCode represents an ITU-T E.164 international telephone calling code
// without a leading '+' (e.g. "55", "1", "44").
type CallingCode string

// String returns the calling code digits.
func (c CallingCode) String() string { return string(c) }

// IsValid reports whether c is a recognized ITU-T E.164 calling code.
func (c CallingCode) IsValid() bool {
	_, ok := byCallingCode[c]
	return ok
}

// AppendText implements encoding.TextAppender.
func (c CallingCode) AppendText(b []byte) ([]byte, error) {
	return append(b, c...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (c CallingCode) MarshalText() ([]byte, error) {
	return []byte(c), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (c *CallingCode) UnmarshalText(text []byte) error {
	s := strings.TrimPrefix(strings.TrimSpace(string(text)), "+")
	candidate := CallingCode(s)
	if !candidate.IsValid() {
		return fmt.Errorf("choros: invalid ITU-T E.164 calling code %q", string(text))
	}
	*c = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (c CallingCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(c))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (c *CallingCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid calling code JSON: %w", err)
	}
	return c.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (c CallingCode) Value() (driver.Value, error) {
	return string(c), nil
}

// Scan implements sql.Scanner with validation.
func (c *CallingCode) Scan(src any) error {
	return codec.ScanString(src, "choros.CallingCode", c.UnmarshalText)
}

// CurrencyCode represents an ISO 4217 3-letter currency code (e.g. "BRL", "USD").
type CurrencyCode string

// String returns the string representation of the CurrencyCode.
func (c CurrencyCode) String() string { return string(c) }

// IsValidFormat reports whether c has valid ISO 4217 3-letter uppercase ASCII syntax.
// For dataset membership validation, use currency.IsValid or currency.ByCode.
func (c CurrencyCode) IsValidFormat() bool {
	if len(c) != 3 {
		return false
	}
	for i := range 3 {
		if c[i] < 'A' || c[i] > 'Z' {
			return false
		}
	}
	return true
}

// AppendText implements encoding.TextAppender.
func (c CurrencyCode) AppendText(b []byte) ([]byte, error) {
	return append(b, c...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (c CurrencyCode) MarshalText() ([]byte, error) {
	return []byte(c), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with format validation.
func (c *CurrencyCode) UnmarshalText(text []byte) error {
	candidate := CurrencyCode(textfold.UpperASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValidFormat() {
		return fmt.Errorf("choros: invalid ISO 4217 currency code %q", string(text))
	}
	*c = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (c CurrencyCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(c))
}

// UnmarshalJSON implements json.Unmarshaler with format validation.
func (c *CurrencyCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid currency code JSON: %w", err)
	}
	return c.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (c CurrencyCode) Value() (driver.Value, error) {
	return string(c), nil
}

// Scan implements sql.Scanner with format validation.
func (c *CurrencyCode) Scan(src any) error {
	return codec.ScanString(src, "choros.CurrencyCode", c.UnmarshalText)
}

// LanguageCode represents an ISO 639-1, 639-2, or 639-3 language code (e.g. "pt", "en", "eng").
type LanguageCode string

// String returns the string representation of the LanguageCode.
func (l LanguageCode) String() string { return string(l) }

// IsValidFormat reports whether l has valid ISO 639 2- or 3-letter lowercase ASCII syntax.
func (l LanguageCode) IsValidFormat() bool {
	if len(l) != 2 && len(l) != 3 {
		return false
	}
	for i := 0; i < len(l); i++ {
		if l[i] < 'a' || l[i] > 'z' {
			return false
		}
	}
	return true
}

// AppendText implements encoding.TextAppender.
func (l LanguageCode) AppendText(b []byte) ([]byte, error) {
	return append(b, l...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (l LanguageCode) MarshalText() ([]byte, error) {
	return []byte(l), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with format validation.
func (l *LanguageCode) UnmarshalText(text []byte) error {
	candidate := LanguageCode(textfold.LowerASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValidFormat() {
		return fmt.Errorf("choros: invalid ISO 639 language code %q", string(text))
	}
	*l = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (l LanguageCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(l))
}

// UnmarshalJSON implements json.Unmarshaler with format validation.
func (l *LanguageCode) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid language code JSON: %w", err)
	}
	return l.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (l LanguageCode) Value() (driver.Value, error) {
	return string(l), nil
}

// Scan implements sql.Scanner with format validation.
func (l *LanguageCode) Scan(src any) error {
	return codec.ScanString(src, "choros.LanguageCode", l.UnmarshalText)
}

// ScriptCode represents an ISO 15924 4-letter script code in Title Case (e.g. "Latn", "Cyrl").
type ScriptCode string

// String returns the string representation of the ScriptCode.
func (s ScriptCode) String() string { return string(s) }

// IsValidFormat reports whether s has valid ISO 15924 Title Case 4-letter syntax.
func (s ScriptCode) IsValidFormat() bool {
	if len(s) != 4 {
		return false
	}
	if s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < 4; i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

// AppendText implements encoding.TextAppender.
func (s ScriptCode) AppendText(b []byte) ([]byte, error) {
	return append(b, s...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (s ScriptCode) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with format validation.
func (s *ScriptCode) UnmarshalText(text []byte) error {
	raw := strings.TrimSpace(string(text))
	if len(raw) != 4 {
		return fmt.Errorf("choros: invalid ISO 15924 script code %q", string(text))
	}
	normalized := textfold.TitleCaseASCII(raw)
	candidate := ScriptCode(normalized)
	if !candidate.IsValidFormat() {
		return fmt.Errorf("choros: invalid ISO 15924 script code %q", string(text))
	}
	*s = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (s ScriptCode) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(s))
}

// UnmarshalJSON implements json.Unmarshaler with format validation.
func (s *ScriptCode) UnmarshalJSON(data []byte) error {
	str, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("choros: invalid script code JSON: %w", err)
	}
	return s.UnmarshalText([]byte(str))
}

// Value implements driver.Valuer.
func (s ScriptCode) Value() (driver.Value, error) {
	return string(s), nil
}

// Scan implements sql.Scanner with format validation.
func (s *ScriptCode) Scan(src any) error {
	return codec.ScanString(src, "choros.ScriptCode", s.UnmarshalText)
}

// Coordinates represents geographic latitude and longitude in decimal degrees (ISO 6709).
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// String formats Coordinates in ISO 6709 Annex D / human-readable decimal degree notation.
func (c Coordinates) String() string {
	return c.FormatISO6709()
}

// FormatISO6709 formats Coordinates in standard ISO 6709 signed decimal degrees (e.g. "-15.7939-047.8828/").
func (c Coordinates) FormatISO6709() string {
	latSign := "+"
	if c.Latitude < 0 {
		latSign = "-"
	}
	lonSign := "+"
	if c.Longitude < 0 {
		lonSign = "-"
	}
	return fmt.Sprintf("%s%07.4f%s%08.4f/", latSign, math.Abs(c.Latitude), lonSign, math.Abs(c.Longitude))
}

// DistanceKm returns the great-circle distance in kilometers between c and other
// using the Haversine formula (WGS-84 mean Earth radius 6371.0088 km).
func (c Coordinates) DistanceKm(other Coordinates) float64 {
	const earthRadiusKm = 6371.0088
	const degToRad = math.Pi / 180.0
	lat1 := c.Latitude * degToRad
	lat2 := other.Latitude * degToRad
	dLat := (other.Latitude - c.Latitude) * degToRad
	dLon := (other.Longitude - c.Longitude) * degToRad

	sinDLat := math.Sin(dLat / 2)
	sinDLon := math.Sin(dLon / 2)
	a := sinDLat*sinDLat + math.Cos(lat1)*math.Cos(lat2)*sinDLon*sinDLon
	if a > 1 {
		a = 1
	}
	return 2 * earthRadiusKm * math.Asin(math.Sqrt(a))
}

// DistanceMiles returns the great-circle distance in statute miles between c and other.
func (c Coordinates) DistanceMiles(other Coordinates) float64 {
	return c.DistanceKm(other) * 0.621371192237334
}

// Bearing returns the initial compass bearing in degrees [0, 360) from c to other.
func (c Coordinates) Bearing(other Coordinates) float64 {
	const degToRad = math.Pi / 180.0
	lat1 := c.Latitude * degToRad
	lat2 := other.Latitude * degToRad
	dLon := (other.Longitude - c.Longitude) * degToRad

	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	brng := math.Atan2(y, x) * (180.0 / math.Pi)
	return math.Mod(brng+360.0, 360.0)
}

// Region represents a UN M.49 geographic region or subregion.
type Region struct {
	Code   RegionCode `json:"code"`
	Name   string     `json:"name"`
	Parent RegionCode `json:"parent,omitempty"`
}

// Country represents an ISO 3166-1 country or territory unified with UN M.49,
// ITU-T E.164, ISO 4217, ISO 639, and ISO 6709 metadata.
type Country struct {
	Alpha2        Alpha2         `json:"alpha2"`
	Alpha3        Alpha3         `json:"alpha3"`
	Numeric       Numeric        `json:"numeric,omitempty"`
	IOCCode       string         `json:"ioc,omitempty"`
	FIFACode      string         `json:"fifa,omitempty"`
	TLD           string         `json:"tld,omitempty"`
	VehicleCode   string         `json:"vehicle_code,omitempty"`
	Name          string         `json:"name"`
	OfficialName  string         `json:"official_name,omitempty"`
	Demonym       string         `json:"demonym,omitempty"`
	Aliases       []string       `json:"aliases,omitempty"`
	Region        RegionCode     `json:"region,omitempty"`
	Subregion     RegionCode     `json:"subregion,omitempty"`
	RegionName    string         `json:"region_name,omitempty"`
	SubregionName string         `json:"subregion_name,omitempty"`
	CallingCodes  []CallingCode  `json:"calling_codes,omitempty"`
	Currencies    []CurrencyCode `json:"currencies,omitempty"`
	Languages     []LanguageCode `json:"languages,omitempty"`
	Capital       string         `json:"capital,omitempty"`
	Coordinates   Coordinates    `json:"coordinates"`
	Independent   bool           `json:"independent"`
	UserAssigned  bool           `json:"user_assigned,omitempty"`
}
