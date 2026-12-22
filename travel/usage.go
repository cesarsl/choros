package travel

import "github.com/tabularium-orbis/choros"

// PlugStatus describes the evidence for a country and plug family.
// Always interpret it with PlugUsage.Scope. Several families can have a
// national standard, and a requirement can apply to only one product class.
type PlugStatus string

const (
	// PlugMandatory means a rule requires compliance within the stated scope.
	PlugMandatory PlugStatus = "mandatory"
	// PlugStandardized identifies a published standard without asserting a mandate.
	PlugStandardized PlugStatus = "standardized"
	// PlugPermitted means an authority explicitly allows this design.
	PlugPermitted PlugStatus = "permitted"
	// PlugLegacy means an authority allows existing installations to remain in service.
	PlugLegacy PlugStatus = "legacy"
	// PlugReported means a source associates the plug with the destination.
	// It does not establish prevalence or regulatory status.
	PlugReported PlugStatus = "reported"
	// PlugUnknown means Choros has no verified classification for this pair.
	PlugUnknown PlugStatus = "unknown"
)

// PlugUsage describes one entry in Info.PlugTypes. Standard names the
// specification where known. VerifiedOn is the source review date (YYYY-MM-DD),
// distinct from publication or effective dates. Unknown entries have no citation.
type PlugUsage struct {
	Type       PlugType   `json:"type"`
	Status     PlugStatus `json:"status"`
	Standard   string     `json:"standard,omitempty"`
	Scope      string     `json:"scope,omitempty"`
	Authority  string     `json:"authority,omitempty"`
	Source     string     `json:"source,omitempty"`
	VerifiedOn string     `json:"verified_on,omitempty"`
}

// PlugUsages returns a caller-owned entry for each of the country's travel
// plug families in catalog order. Order does not imply preference. Coverage
// is partial. Unknown countries return nil. For physical fit see SocketDetails.
func PlugUsages(country choros.Alpha2) []PlugUsage {
	info, ok := lookupInfo(country)
	if !ok {
		return nil
	}
	out := make([]PlugUsage, 0, len(info.PlugTypes))
	for _, plug := range info.PlugTypes {
		entry, found := usageEvidence.Get()[info.Country][plug]
		if !found {
			entry.Status = PlugUnknown
		}
		entry.Type = plug
		out = append(out, entry)
	}
	return out
}
