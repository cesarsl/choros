package travel

import (
	"slices"

	"github.com/tabularium-orbis/choros"
)

// ElectricalStandard is a nominal household supply in volts and hertz.
type ElectricalStandard struct {
	Voltage   int `json:"voltage"`
	Frequency int `json:"frequency"`
}

// ElectricalStandards returns the country profile's supply first, followed by
// documented alternatives. Coverage is partial and local supplies can vary.
// The caller owns the result. Unknown countries return nil.
func ElectricalStandards(country choros.Alpha2) []ElectricalStandard {
	info, ok := lookupInfo(country)
	if !ok || info.Voltage == 0 || info.Frequency == 0 {
		return nil
	}
	out := []ElectricalStandard{{info.Voltage, info.Frequency}}
	// See docs/travel-plugs.md for sources. Keep each supply as a pair.
	switch info.Country {
	case "BR", "CU":
		return append(out, ElectricalStandard{220, 60})
	case "JP":
		return append(out, ElectricalStandard{100, 60})
	}
	return out
}

// SocketInfo describes common physical fits for a socket family. Accepts
// assumes matching standard variants. VariantDependent requires checking the
// exact design. An omitted plug has no documented fit in this catalog.
// Neither list establishes grounding, voltage or electrical safety.
type SocketInfo struct {
	Type             PlugType   `json:"type"`
	Accepts          []PlugType `json:"accepts"`
	VariantDependent []PlugType `json:"variant_dependent,omitempty"`
}

// SocketDetails looks up a socket, not a plug. For example, a Type J socket
// accepts a Type C Europlug. The reverse does not follow. The caller owns
// both result slices. Unknown socket types return false.
func SocketDetails(socket PlugType) (SocketInfo, bool) {
	info, ok := sockets[normalizePlug(socket)]
	info.Accepts = slices.Clone(info.Accepts)
	info.VariantDependent = slices.Clone(info.VariantDependent)
	return info, ok
}

// Restrict Type C to the Europlug described by PlugDetails. E/F crossover
// depends on the grounding contacts, e.g. a hybrid CEE 7/7 plug.
var sockets = map[PlugType]SocketInfo{
	PlugA: {PlugA, nil, []PlugType{PlugA}},
	PlugB: {PlugB, []PlugType{PlugA, PlugB}, nil},
	PlugC: {PlugC, []PlugType{PlugC}, nil},
	PlugD: {PlugD, []PlugType{PlugD}, nil},
	PlugE: {PlugE, []PlugType{PlugC, PlugE}, []PlugType{PlugF}},
	PlugF: {PlugF, []PlugType{PlugC, PlugF}, []PlugType{PlugE}},
	PlugG: {PlugG, []PlugType{PlugG}, nil},
	PlugH: {PlugH, nil, []PlugType{PlugC, PlugH}},
	PlugI: {PlugI, nil, []PlugType{PlugI}},
	PlugJ: {PlugJ, []PlugType{PlugC, PlugJ}, nil},
	PlugK: {PlugK, []PlugType{PlugC, PlugK}, nil},
	PlugL: {PlugL, nil, []PlugType{PlugC, PlugL}},
	PlugM: {PlugM, []PlugType{PlugM}, nil},
	PlugN: {PlugN, []PlugType{PlugC}, []PlugType{PlugN}},
	PlugO: {PlugO, []PlugType{PlugC, PlugO}, nil},
}
