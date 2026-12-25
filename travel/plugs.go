package travel

import (
	"slices"

	"github.com/tabularium-orbis/choros/internal/textfold"
)

// PlugInfo describes a plug family and selected common household variants.
// A physical fit alone does not establish electrical compatibility.
type PlugInfo struct {
	Type        PlugType      `json:"type"`
	Description string        `json:"description"`
	Variants    []PlugVariant `json:"variants"`
}

// PlugVariant describes one configuration. Pins counts projecting pins and
// blades, including a ground pin when present. Grounded indicates a provision
// for earthing, which can also use a contact on the plug body.
// RatedAmps is the nominal plug rating, not a recommendation for an appliance.
type PlugVariant struct {
	Pins      int     `json:"pins"`
	Grounded  bool    `json:"grounded"`
	RatedAmps float64 `json:"rated_amps"`
}

func normalizePlug(plug PlugType) PlugType {
	return textfold.Code(plug)
}

// PlugDetails returns a caller-owned description of a plug classification.
// It accepts ASCII letters A through O in either case with surrounding whitespace.
func PlugDetails(plug PlugType) (PlugInfo, bool) {
	info, ok := plugDetail(normalizePlug(plug))
	info.Variants = slices.Clone(info.Variants)
	return info, ok
}

// Sources and scope are documented in docs/travel-plugs.md.
func plugDetail(plug PlugType) (PlugInfo, bool) {
	switch plug {
	case PlugA:
		return PlugInfo{PlugA, "Two parallel flat blades carry power. Polarized versions have one wider blade.", []PlugVariant{{2, false, 15}}}, true
	case PlugB:
		return PlugInfo{PlugB, "A longer round ground pin accompanies two parallel flat blades.", []PlugVariant{{3, true, 15}}}, true
	case PlugC:
		return PlugInfo{PlugC, "The slim Europlug has two round pins and no ground contact.", []PlugVariant{{2, false, 2.5}}}, true
	case PlugD:
		return PlugInfo{PlugD, "Three round pins form a triangle. The ground pin is thicker than the two power pins.", []PlugVariant{{3, true, 5}, {3, true, 6}}}, true
	case PlugE:
		return PlugInfo{PlugE, "Two round pins supply power. A contact in the plug face receives the socket’s projecting ground pin.", []PlugVariant{{2, true, 16}}}, true
	case PlugF:
		return PlugInfo{PlugF, "The Schuko plug has two round pins and uses contacts on its rim for grounding.", []PlugVariant{{2, true, 16}}}, true
	case PlugG:
		return PlugInfo{PlugG, "Three rectangular blades form a triangle. The plug contains a fuse.", []PlugVariant{{3, true, 13}}}, true
	case PlugH:
		return PlugInfo{PlugH, "Modern plugs have three round pins. Earlier versions used flat blades arranged in a Y.", []PlugVariant{{3, true, 16}}}, true
	case PlugI:
		return PlugInfo{PlugI, "Two flat blades angle toward each other. Grounded versions add a vertical blade, which is wider on the Australian 15 A version.", []PlugVariant{{2, false, 10}, {3, true, 10}, {3, true, 15}}}, true
	case PlugJ:
		return PlugInfo{PlugJ, "Two round power pins flank an offset ground pin. Its larger offset prevents a Type J plug from fitting a Type N socket. Type J sockets also accept Type C Europlugs.", []PlugVariant{{3, true, 10}}}, true
	case PlugK:
		return PlugInfo{PlugK, "A ground pin with a flat side sits below two round power pins.", []PlugVariant{{3, true, 16}}}, true
	case PlugL:
		return PlugInfo{PlugL, "Three round pins line up with ground in the middle. The 16 A version has thicker pins spaced farther apart.", []PlugVariant{{3, true, 10}, {3, true, 16}}}, true
	case PlugM:
		return PlugInfo{PlugM, "Three round pins form a triangle like Type D, with larger pins and wider spacing.", []PlugVariant{{3, true, 15}, {3, true, 16}}}, true
	case PlugN:
		return PlugInfo{PlugN, "The ground pin sits closer to the line between the power pins than on Type J. The Brazilian 10 A and 20 A versions differ in pin thickness.", []PlugVariant{{3, true, 10}, {3, true, 16}, {3, true, 20}}}, true
	case PlugO:
		return PlugInfo{PlugO, "Three round pins of equal diameter form a triangle. Insulating sleeves cover the bases of the two power pins.", []PlugVariant{{3, true, 16}}}, true
	default:
		return PlugInfo{}, false
	}
}
