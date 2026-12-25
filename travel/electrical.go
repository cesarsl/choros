package travel

import (
	"slices"

	"github.com/tabularium-orbis/choros"
)

// ElectricalSupply is a nominal household supply in volts and hertz.
type ElectricalSupply struct {
	Voltage   int `json:"voltage"`
	Frequency int `json:"frequency"`
}

// ElectricalSupplies returns the country profile's supply first, followed by
// documented alternatives. Coverage is partial and local supplies can vary.
// The caller owns the result. Unknown countries return nil.
func ElectricalSupplies(country choros.Alpha2) []ElectricalSupply {
	info, ok := lookupInfo(country)
	if !ok || info.Voltage == 0 || info.Frequency == 0 {
		return nil
	}
	out := []ElectricalSupply{{info.Voltage, info.Frequency}}
	// See docs/travel-plugs.md for sources. Keep each supply as a pair.
	switch info.Country {
	case "BR", "CU":
		return append(out, ElectricalSupply{220, 60})
	case "JP":
		return append(out, ElectricalSupply{100, 60})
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
	info, ok := socketInfo(normalizePlug(socket))
	info.Accepts = slices.Clone(info.Accepts)
	info.VariantDependent = slices.Clone(info.VariantDependent)
	return info, ok
}

// Restrict Type C to the Europlug described by PlugDetails. E/F crossover
// depends on the grounding contacts, e.g. a hybrid CEE 7/7 plug.
func socketInfo(plug PlugType) (SocketInfo, bool) {
	switch plug {
	case PlugA:
		return SocketInfo{PlugA, nil, []PlugType{PlugA}}, true
	case PlugB:
		return SocketInfo{PlugB, []PlugType{PlugA, PlugB}, nil}, true
	case PlugC:
		return SocketInfo{PlugC, []PlugType{PlugC}, nil}, true
	case PlugD:
		return SocketInfo{PlugD, []PlugType{PlugD}, nil}, true
	case PlugE:
		return SocketInfo{PlugE, []PlugType{PlugC, PlugE}, []PlugType{PlugF}}, true
	case PlugF:
		return SocketInfo{PlugF, []PlugType{PlugC, PlugF}, []PlugType{PlugE}}, true
	case PlugG:
		return SocketInfo{PlugG, []PlugType{PlugG}, nil}, true
	case PlugH:
		return SocketInfo{PlugH, nil, []PlugType{PlugC, PlugH}}, true
	case PlugI:
		return SocketInfo{PlugI, nil, []PlugType{PlugI}}, true
	case PlugJ:
		return SocketInfo{PlugJ, []PlugType{PlugC, PlugJ}, nil}, true
	case PlugK:
		return SocketInfo{PlugK, []PlugType{PlugC, PlugK}, nil}, true
	case PlugL:
		return SocketInfo{PlugL, nil, []PlugType{PlugC, PlugL}}, true
	case PlugM:
		return SocketInfo{PlugM, []PlugType{PlugM}, nil}, true
	case PlugN:
		return SocketInfo{PlugN, []PlugType{PlugC}, []PlugType{PlugN}}, true
	case PlugO:
		return SocketInfo{PlugO, []PlugType{PlugC, PlugO}, nil}, true
	default:
		return SocketInfo{}, false
	}
}
