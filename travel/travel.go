// Package travel provides country-level physical travel and infrastructure metadata,
// including road driving side ("left" or "right"), mains electrical voltage/frequency,
// and standard power plug types (IEC types A–O).
package travel

import (
	"slices"
	"strings"

	"github.com/cesarsl/choros"
)

// DrivingSide identifies which side of the road traffic drives on.
type DrivingSide string

const (
	DrivingLeft  DrivingSide = "left"
	DrivingRight DrivingSide = "right"
)

// Info holds driving side and electrical power standards for a country or territory.
type Info struct {
	Country     choros.Alpha2 `json:"country"`
	DrivingSide DrivingSide   `json:"driving_side,omitempty"`
	Voltage     int           `json:"voltage,omitempty"`
	Frequency   int           `json:"frequency,omitempty"`
	PlugTypes   []string      `json:"plug_types,omitempty"`
}

func cloneInfo(info Info) Info {
	info.PlugTypes = slices.Clone(info.PlugTypes)
	return info
}

// ByCountry returns travel and electrical standards for the given country in O(1) time.
func ByCountry(country choros.Alpha2) (Info, bool) {
	info, ok := byCountry[country]
	if !ok {
		return Info{}, false
	}
	return cloneInfo(info), true
}

// ByDrivingSide returns all countries driving on the given side ("left" or "right").
func ByDrivingSide(side DrivingSide) []Info {
	codes := byDrivingSide[side]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Info, len(codes))
	for i, a2 := range codes {
		out[i] = cloneInfo(byCountry[a2])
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
		out[i] = cloneInfo(byCountry[a2])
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
