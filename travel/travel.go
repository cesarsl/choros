// Package travel provides country-level physical travel, infrastructure, and safety
// metadata, including emergency telephone numbers (from Google libphonenumber),
// road driving side ("left" or "right"), mains electrical voltage/frequency,
// and common A–O power plug classifications.
package travel

import (
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/regcache"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// DrivingSide identifies which side of the road traffic drives on.
type DrivingSide string

const (
	DrivingLeft  DrivingSide = "left"
	DrivingRight DrivingSide = "right"
)

// PlugType identifies a common A–O classification for household mains plugs.
type PlugType string

const (
	PlugA PlugType = "A"
	PlugB PlugType = "B"
	PlugC PlugType = "C"
	PlugD PlugType = "D"
	PlugE PlugType = "E"
	PlugF PlugType = "F"
	PlugG PlugType = "G"
	PlugH PlugType = "H"
	PlugI PlugType = "I"
	PlugJ PlugType = "J"
	PlugK PlugType = "K"
	PlugL PlugType = "L"
	PlugM PlugType = "M"
	PlugN PlugType = "N"
	PlugO PlugType = "O"
)

// Info holds emergency telephone numbers, driving side, and electrical power standards
// for a country or territory. See ElectricalSupplies for additional supplies.
type Info struct {
	Country          choros.Alpha2 `json:"country"`
	DrivingSide      DrivingSide   `json:"driving_side,omitempty"`
	Voltage          int           `json:"voltage,omitempty"`
	Frequency        int           `json:"frequency,omitempty"`
	PlugTypes        []PlugType    `json:"plug_types,omitempty"`
	EmergencyNumbers []string      `json:"emergency_numbers,omitempty"`
	EmergencyPattern string        `json:"emergency_pattern,omitempty"`
}

func cloneInfo(info Info) Info {
	info.PlugTypes = slices.Clone(info.PlugTypes)
	info.EmergencyNumbers = slices.Clone(info.EmergencyNumbers)
	return info
}

func lookupInfo(country choros.Alpha2) (Info, bool) {
	idx, ok := byCountry.Get(country)
	if !ok {
		idx, ok = byCountry.Get(choros.Alpha2(textfold.Code(string(country))))
	}
	if !ok {
		return Info{}, false
	}
	return allTravel[idx], true
}

// ByCountry returns travel, emergency, and electrical standards for the given country.
func ByCountry(country choros.Alpha2) (Info, bool) {
	info, ok := lookupInfo(country)
	if !ok {
		return Info{}, false
	}
	return cloneInfo(info), true
}

// ByDrivingSide returns all countries driving on the given side ("left" or "right").
func ByDrivingSide(side DrivingSide) []Info {
	codes, ok := byDrivingSide.Get(side)
	if !ok {
		codes, _ = byDrivingSide.Get(DrivingSide(textfold.LowerASCII(strings.TrimSpace(string(side)))))
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Info, len(codes))
	for i, a2 := range codes {
		idx, _ := byCountry.Get(a2)
		out[i] = cloneInfo(allTravel[idx])
	}
	return out
}

// ByPlugType returns all countries using the given A–O plug classification (e.g. PlugA, PlugC, PlugG, PlugN).
func ByPlugType(plug PlugType) []Info {
	codes, ok := byPlugType.Get(plug)
	if !ok {
		codes, _ = byPlugType.Get(normalizePlug(plug))
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Info, len(codes))
	for i, a2 := range codes {
		idx, _ := byCountry.Get(a2)
		out[i] = cloneInfo(allTravel[idx])
	}
	return out
}

// All returns a deep-copied slice of all country travel info entries.
func All() []Info {
	out := make([]Info, len(allTravel))
	for i, info := range allTravel {
		out[i] = cloneInfo(info)
	}
	return out
}

// AllSeq returns an iterator over all country travel info entries.
func AllSeq() iter.Seq[Info] {
	return func(yield func(Info) bool) {
		for _, info := range allTravel {
			if !yield(cloneInfo(info)) {
				return
			}
		}
	}
}

var emergencyRegexpCache regcache.Cache[choros.Alpha2]

// IsEmergencyNumber reports whether number is a recognized emergency short number
// in the given country according to Google libphonenumber's ShortNumberMetadata.
func IsEmergencyNumber(country choros.Alpha2, number string) bool {
	info, ok := lookupInfo(country)
	if !ok || info.EmergencyPattern == "" {
		return false
	}
	var cleaned strings.Builder
	for i := 0; i < len(number); i++ {
		c := number[i]
		if c >= '0' && c <= '9' {
			cleaned.WriteByte(c)
		} else if c != ' ' && c != '-' && c != '\t' {
			return false
		}
	}
	digits := cleaned.String()
	if digits == "" {
		return false
	}
	return emergencyRegexpCache.MatchFull(info.Country, info.EmergencyPattern, digits)
}
