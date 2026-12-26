package main

import (
	"path/filepath"
	"strings"
)

// buildAddresses builds structured postal address metadata.
func (g *generation) buildAddresses() error {
	subs := g.subs
	countries := g.countries
	rawAddresses := g.rawAddresses
	rootDir := g.rootDir

	// 12. Structured Postal Address Metadata (Google libaddressinput)
	validSubCodes := make(map[string]bool, len(subs))
	for _, s := range subs {
		validSubCodes[s.Code] = true
	}
	splitTilde := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, "~")
	}
	at := func(list []string, idx int) string {
		if idx < len(list) {
			return list[idx]
		}
		return ""
	}
	zz := rawAddresses["ZZ"]
	if zz.Format == "" {
		zz.Format = "%N%n%O%n%A%n%C"
	}
	if zz.Require == "" {
		zz.Require = "AC"
	}
	if zz.Upper == "" {
		zz.Upper = "C"
	}
	if zz.ZipNameType == "" {
		zz.ZipNameType = "postal"
	}
	if zz.StateNameType == "" {
		zz.StateNameType = "province"
	}
	if zz.LocalityNameType == "" {
		zz.LocalityNameType = "city"
	}
	if zz.SublocalityNameType == "" {
		zz.SublocalityNameType = "suburb"
	}
	splitFields := func(s string) []string {
		if s == "" {
			return nil
		}
		out := make([]string, 0, len(s))
		for i := 0; i < len(s); i++ {
			out = append(out, s[i:i+1])
		}
		return out
	}
	addrItems := make([]genAddress, 0, len(countries))
	for _, c := range countries {
		raw := rawAddresses[c.Alpha2]
		tmpl := raw.Format
		if tmpl == "" {
			tmpl = zz.Format
		}
		req := raw.Require
		if req == "" {
			req = zz.Require
		}
		up := raw.Upper
		if up == "" {
			up = zz.Upper
		}
		zipType := raw.ZipNameType
		if zipType == "" && raw.Zip != "" {
			zipType = zz.ZipNameType
		}
		stateType := raw.StateNameType
		if stateType == "" && strings.Contains(tmpl, "%S") {
			stateType = zz.StateNameType
		}
		locType := raw.LocalityNameType
		if locType == "" && strings.Contains(tmpl, "%C") {
			locType = zz.LocalityNameType
		}
		sublocType := raw.SublocalityNameType
		if sublocType == "" && strings.Contains(tmpl, "%D") {
			sublocType = zz.SublocalityNameType
		}
		zipEx := raw.ZipEx
		if first, _, ok := strings.Cut(zipEx, ","); ok {
			zipEx = first
		}
		latinTmpl := raw.LocalFormat
		if latinTmpl == tmpl {
			latinTmpl = ""
		}
		var addrSubs []genAddressSubdivision
		if raw.SubKeys != "" {
			subKeys := splitTilde(raw.SubKeys)
			subNames := splitTilde(raw.SubNames)
			subLNames := splitTilde(raw.SubLNames)
			subISOIDs := splitTilde(raw.SubISOIDs)
			subZips := splitTilde(raw.SubZips)
			subZipExs := splitTilde(raw.SubZipExs)
			addrSubs = make([]genAddressSubdivision, 0, len(subKeys))
			for i, key := range subKeys {
				code := ""
				if isoID := at(subISOIDs, i); isoID != "" {
					if cand := c.Alpha2 + "-" + isoID; validSubCodes[cand] {
						code = cand
					}
				}
				if code == "" {
					if cand := c.Alpha2 + "-" + key; validSubCodes[cand] {
						code = cand
					}
				}
				subZipEx := at(subZipExs, i)
				if first, _, ok := strings.Cut(subZipEx, ","); ok {
					subZipEx = first
				}
				addrSubs = append(addrSubs, genAddressSubdivision{
					Key:               key,
					Code:              code,
					Name:              at(subNames, i),
					LatinName:         at(subLNames, i),
					PostalCodePattern: at(subZips, i),
					PostalCodeExample: subZipEx,
				})
			}
		}
		addrItems = append(addrItems, genAddress{
			Country:           c.Alpha2,
			Template:          tmpl,
			LatinTemplate:     latinTmpl,
			Required:          splitFields(req),
			Uppercase:         splitFields(up),
			PostalCodePattern: raw.Zip,
			PostalCodeExample: zipEx,
			PostalCodeType:    zipType,
			StateType:         stateType,
			LocalityType:      locType,
			SublocalityType:   sublocType,
			Subdivisions:      addrSubs,
		})
	}
	if err := emitAddress(filepath.Join(rootDir, "address", "data_gen.go"), addrItems); err != nil {
		return err
	}

	return nil
}

// buildPhones builds phone dialing and E.164 metadata.
func (g *generation) buildPhones() error {
	dataDir := g.dataDir
	seenAlpha2 := g.seenAlpha2
	rootDir := g.rootDir

	// 13. Phone Dialing & E.164 Metadata (Google libphonenumber)
	phoneItems, err := parseLibphonenumberMetadata(dataDir, seenAlpha2)
	if err != nil {
		return err
	}
	if err := emitPhone(filepath.Join(rootDir, "phone", "data_gen.go"), phoneItems); err != nil {
		return err
	}

	return nil
}
