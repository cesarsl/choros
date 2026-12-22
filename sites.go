package choros

import "slices"

// Website is a reviewed official site for a country or territory. Review
// covers who runs the site, not its safety or continued availability.
type Website struct {
	// Name says whose site it is, which can be narrower than the whole
	// government, such as a presidency.
	Name       string `json:"name"`
	URL        string `json:"url"`
	WikidataID string `json:"wikidata_id"`
	// SecureTransport is true when URL uses HTTPS.
	SecureTransport bool `json:"secure_transport"`
}

// GovernmentSites returns the reviewed government website for a country or
// territory. The caller owns the result. It returns nil when no suitable site
// is recorded. Check Name for scope.
func (c Country) GovernmentSites() []Website {
	return slices.Clone(countrySites[c.Alpha2])
}

// Languages returns the explicitly recorded language tags available for the website.
// It returns nil when language information has not been recorded.
func (w Website) Languages() []string {
	return slices.Clone(websiteLanguages[w.URL])
}
