package main

import (
	"path/filepath"
)

type rawAddressEntry struct {
	Format              string `json:"fmt,omitempty"`
	LocalFormat         string `json:"lfmt,omitempty"`
	Require             string `json:"require,omitempty"`
	Upper               string `json:"upper,omitempty"`
	Zip                 string `json:"zip,omitempty"`
	ZipEx               string `json:"zipex,omitempty"`
	ZipNameType         string `json:"zip_name_type,omitempty"`
	StateNameType       string `json:"state_name_type,omitempty"`
	LocalityNameType    string `json:"locality_name_type,omitempty"`
	SublocalityNameType string `json:"sublocality_name_type,omitempty"`
	SubKeys             string `json:"sub_keys,omitempty"`
	SubNames            string `json:"sub_names,omitempty"`
	SubLNames           string `json:"sub_lnames,omitempty"`
	SubISOIDs           string `json:"sub_isoids,omitempty"`
	SubZips             string `json:"sub_zips,omitempty"`
	SubZipExs           string `json:"sub_zipexs,omitempty"`
}

// parseLibaddressinput parses internal/gen/data/libaddressinput.json.
func parseLibaddressinput(dataDir string) (map[string]rawAddressEntry, error) {
	path := filepath.Join(dataDir, "libaddressinput.json")
	var out map[string]rawAddressEntry
	if err := readJSONFile(path, &out); err != nil {
		return nil, err
	}
	return out, nil
}
