// Package travel provides country-level physical travel, infrastructure, and safety
// metadata, including emergency telephone numbers (from Google libphonenumber),
// road driving side ("left" or "right"), mains electrical voltage/frequency,
// and standard power plug types (IEC types A–O).
package travel

import (
	"iter"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
)

// DrivingSide identifies which side of the road traffic drives on.
type DrivingSide string

const (
	DrivingLeft  DrivingSide = "left"
	DrivingRight DrivingSide = "right"
)

// Info holds emergency telephone numbers, driving side, and electrical power standards
// for a country or territory.
type Info struct {
	Country          choros.Alpha2 `json:"country"`
	DrivingSide      DrivingSide   `json:"driving_side,omitempty"`
	Voltage          int           `json:"voltage,omitempty"`
	Frequency        int           `json:"frequency,omitempty"`
	PlugTypes        []string      `json:"plug_types,omitempty"`
	EmergencyNumbers []string      `json:"emergency_numbers,omitempty"`
	EmergencyPattern string        `json:"emergency_pattern,omitempty"`
}

func cloneInfo(info Info) Info {
	info.PlugTypes = slices.Clone(info.PlugTypes)
	info.EmergencyNumbers = slices.Clone(info.EmergencyNumbers)
	return info
}

// ByCountry returns travel, emergency, and electrical standards for the given country in O(1) time.
func ByCountry(country choros.Alpha2) (Info, bool) {
	idx, ok := byCountry[country]
	if !ok {
		return Info{}, false
	}
	return cloneInfo(allTravel[idx]), true
}

// ByDrivingSide returns all countries driving on the given side ("left" or "right").
func ByDrivingSide(side DrivingSide) []Info {
	codes := byDrivingSide[side]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Info, len(codes))
	for i, a2 := range codes {
		out[i] = cloneInfo(allTravel[byCountry[a2]])
	}
	return out
}

// ByPlugType returns all countries using the given IEC power plug type (e.g. "A", "C", "G", "N").
func ByPlugType(plug string) []Info {
	key := strings.ToUpper(strings.TrimSpace(plug))
	codes := byPlugType[key]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Info, len(codes))
	for i, a2 := range codes {
		out[i] = cloneInfo(allTravel[byCountry[a2]])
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

var emergencyRegexpCache sync.Map // map[choros.Alpha2]*regexp.Regexp

// IsEmergencyNumber reports whether number is a recognized emergency short number
// in the given country according to Google libphonenumber's ShortNumberMetadata.
func IsEmergencyNumber(country choros.Alpha2, number string) bool {
	idx, ok := byCountry[country]
	if !ok || allTravel[idx].EmergencyPattern == "" {
		return false
	}
	info := allTravel[idx]
	var cleaned strings.Builder
	for i := 0; i < len(number); i++ {
		c := number[i]
		if c >= '0' && c <= '9' {
			cleaned.WriteByte(c)
		} else if c != ' ' && c != '-' {
			return false
		}
	}
	digits := cleaned.String()
	if digits == "" {
		return false
	}
	var re *regexp.Regexp
	if cached, hit := emergencyRegexpCache.Load(country); hit {
		re = cached.(*regexp.Regexp)
	} else {
		compiled, err := regexp.Compile("^(?:" + info.EmergencyPattern + ")$")
		if err != nil {
			return false
		}
		actual, _ := emergencyRegexpCache.LoadOrStore(country, compiled)
		re = actual.(*regexp.Regexp)
	}
	return re.MatchString(digits)
}
