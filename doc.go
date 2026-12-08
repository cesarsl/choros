// Package choros (from Greek chorography, the art of describing regions and territories)
// unifies major international country, territory, regional, calling code, and coordinate
// standards into a fast, zero-dependency, strongly-typed Go library.
//
// Country names (Name, OfficialName, and ByName) are English/ISO-canonical names plus
// selected common aliases, not localized per-locale translations.
//
// Widely used ISO 3166-1 user-assigned codes (such as "XK" for Kosovo) are included and
// explicitly marked with Country.UserAssigned == true (and Alpha2.IsUserAssigned). Use
// Official() when strictly official ISO 3166-1 entries are required.
package choros

//go:generate go run ./internal/gen -verify
