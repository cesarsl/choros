// Package namedata contains generated static CLDR display-name tables.
package namedata

// CountryName stores a localized country name and optional alternate forms.
type CountryName struct {
	Name string
	Alt  *AltNames
}

// AltNames stores short and variant country-name forms.
type AltNames struct {
	Short   string
	Variant string
}
