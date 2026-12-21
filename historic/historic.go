// Package historic provides ISO 3166-3 formerly used country codes (e.g. "SUHH", "YUCS")
// with withdrawal dates and successor ISO 3166-1 alpha-2 codes.
package historic

import (
	"database/sql/driver"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/codec"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Code represents an ISO 3166-3 4-letter formerly used country code (e.g. "SUHH", "YUCS").
type Code string

// String returns the string representation of the Code.
func (h Code) String() string { return string(h) }

// IsValid reports whether h is a recognized ISO 3166-3 code.
func (h Code) IsValid() bool {
	_, ok := byCode[h]
	return ok
}

// AppendText implements encoding.TextAppender.
func (h Code) AppendText(b []byte) ([]byte, error) {
	return append(b, h...), nil
}

// MarshalText implements encoding.TextMarshaler.
func (h Code) MarshalText() ([]byte, error) {
	return []byte(h), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with validation.
func (h *Code) UnmarshalText(text []byte) error {
	candidate := Code(textfold.UpperASCII(strings.TrimSpace(string(text))))
	if !candidate.IsValid() {
		return fmt.Errorf("historic: invalid ISO 3166-3 code %q", string(text))
	}
	*h = candidate
	return nil
}

// MarshalJSON implements json.Marshaler.
func (h Code) MarshalJSON() ([]byte, error) {
	return codec.MarshalString(string(h))
}

// UnmarshalJSON implements json.Unmarshaler with validation.
func (h *Code) UnmarshalJSON(data []byte) error {
	s, err := codec.UnmarshalString(data)
	if err != nil {
		return fmt.Errorf("historic: invalid JSON: %w", err)
	}
	return h.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (h Code) Value() (driver.Value, error) {
	return string(h), nil
}

// Scan implements sql.Scanner with validation.
func (h *Code) Scan(src any) error {
	return codec.ScanString(src, "historic.Code", h.UnmarshalText)
}

// Country represents an ISO 3166-3 formerly used country entry.
// Alpha2, Alpha3, and Numeric store the withdrawn ISO 3166-1 codes.
type Country struct {
	Code       Code            `json:"code"`
	Alpha2     string          `json:"alpha2"`
	Alpha3     string          `json:"alpha3"`
	Numeric    string          `json:"numeric,omitempty"`
	Name       string          `json:"name"`
	Withdrawn  string          `json:"withdrawn,omitempty"`
	Successors []choros.Alpha2 `json:"successors,omitempty"`
}

func cloneHistoric(h Country) Country {
	h.Successors = slices.Clone(h.Successors)
	return h
}

// ByCode returns the Country matching the given ISO 3166-3 code in O(1) time.
func ByCode(code Code) (Country, bool) {
	idx, ok := byCode[code]
	if !ok {
		idx, ok = byCode[Code(textfold.UpperASCII(strings.TrimSpace(string(code))))]
		if !ok {
			return Country{}, false
		}
	}
	return cloneHistoric(allHistoric[idx]), true
}

// ByFormerAlpha2 returns all historic countries that formerly held the given alpha-2 code
// (for example, "CS" returns both Czechoslovakia CSHH and Serbia and Montenegro CSXX).
func ByFormerAlpha2(code string) []Country {
	key := textfold.UpperASCII(strings.TrimSpace(code))
	codes := byFormerAlpha2[key]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, c := range codes {
		out[i] = cloneHistoric(allHistoric[byCode[c]])
	}
	return out
}

// BySuccessor returns all historic countries that transitioned into the given successor alpha-2 code.
func BySuccessor(code choros.Alpha2) []Country {
	codes, ok := bySuccessor[code]
	if !ok {
		codes = bySuccessor[choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(code))))]
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, c := range codes {
		out[i] = cloneHistoric(allHistoric[byCode[c]])
	}
	return out
}

// All returns a deep-copied slice of all ISO 3166-3 historic countries.
func All() []Country {
	out := make([]Country, len(allHistoric))
	for i, h := range allHistoric {
		out[i] = cloneHistoric(h)
	}
	return out
}

// AllSeq returns an iterator over all ISO 3166-3 historic countries.
func AllSeq() iter.Seq[Country] {
	return func(yield func(Country) bool) {
		for _, h := range allHistoric {
			if !yield(cloneHistoric(h)) {
				return
			}
		}
	}
}
