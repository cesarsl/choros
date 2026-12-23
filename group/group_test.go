package group_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/group"
)

func TestGroups(t *testing.T) {
	var (
		_ encoding.TextAppender = group.Code("")
		_ sql.Scanner           = (*group.Code)(nil)
		_ driver.Valuer         = group.Code("")
	)

	eu, ok := group.ByCode(group.EU)
	if !ok || len(eu.Members) != 27 {
		t.Fatalf("ByCode(EU) = %+v (len=%d), ok=%v", eu, len(eu.Members), ok)
	}
	if !group.IsMember(choros.DE, group.EU) || !group.IsMember(choros.FR, "eu") || group.IsMember(choros.CH, group.EU) || group.IsMember(choros.GB, group.EU) {
		t.Fatal("unexpected EU membership check")
	}
	if !group.IsMember(choros.CH, group.SCHENGEN) || !group.IsMember(choros.NO, group.EEA) || !group.IsMember(choros.BR, group.MERCOSUR) {
		t.Fatal("unexpected Schengen/EEA/Mercosur membership check")
	}
	if !group.IsMember("JP", "G7") || !group.IsMember("BR", "G20") || !group.IsMember("SG", "ASEAN") {
		t.Fatal("unexpected G7/G20/ASEAN membership check")
	}

	// Serbia joined SEPA in May 2025. The UAE left OPEC in May 2026.
	if !group.IsMember(choros.RS, group.SEPA) || len(group.Members(group.SEPA)) != 41 {
		t.Error("SEPA does not have its 41 countries")
	}
	if group.IsMember(choros.AE, group.OPEC) || len(group.Members(group.OPEC)) != 11 {
		t.Error("OPEC does not have its 11 members")
	}

	brGroups := group.ByCountry("BR")
	if !slices.ContainsFunc(brGroups, func(g group.Group) bool { return g.Code == "MERCOSUR" }) ||
		!slices.ContainsFunc(brGroups, func(g group.Group) bool { return g.Code == "G20" }) ||
		!slices.ContainsFunc(brGroups, func(g group.Group) bool { return g.Code == "BRICS" }) ||
		!slices.ContainsFunc(brGroups, func(g group.Group) bool { return g.Code == "UN" }) {
		t.Fatalf("unexpected groups for BR: %+v", brGroups)
	}

	// Defensive copy check.
	m1 := group.Members("G7")
	orig := m1[0]
	m1[0] = "ZZ"
	if group.Members("G7")[0] != orig {
		t.Fatal("Members() mutated static catalog")
	}

	// MemberCountries check.
	g7Countries := group.MemberCountries("G7")
	if len(g7Countries) != 7 || !slices.ContainsFunc(g7Countries, func(c choros.Country) bool { return c.Alpha2 == "JP" }) {
		t.Fatalf("unexpected MemberCountries(G7): len=%d", len(g7Countries))
	}

	// ByCategory check.
	econ := group.ByCategory(group.CategoryEconomic)
	if len(econ) == 0 || !slices.ContainsFunc(econ, func(g group.Group) bool { return g.Code == group.EU }) {
		t.Fatalf("unexpected ByCategory(economic): %+v", econ)
	}
	if len(group.ByCategory(" ECONOMIC ")) != len(econ) {
		t.Fatal("expected case- and whitespace-insensitive ByCategory")
	}
	if group.ByCategory("") != nil || group.ByCategory("nonexistent") != nil {
		t.Fatal("expected nil for empty or unknown category")
	}

	// AllSeq parity with All.
	all := group.All()
	count := 0
	for g := range group.AllSeq() {
		if g.Code != all[count].Code {
			t.Fatalf("AllSeq mismatch at %d: %s vs %s", count, g.Code, all[count].Code)
		}
		count++
	}
	if count != len(all) || count < 20 {
		t.Fatalf("AllSeq count = %d, All len = %d", count, len(all))
	}

	// Text/JSON/SQL codecs.
	got, err := group.Code("EU").AppendText([]byte("g:"))
	if err != nil || string(got) != "g:EU" {
		t.Fatalf("AppendText = %q, err=%v", got, err)
	}
	var gc group.Code
	if err := json.Unmarshal([]byte(`"schengen"`), &gc); err != nil || gc != "SCHENGEN" {
		t.Fatalf("json.Unmarshal = %q, err=%v", gc, err)
	}
	if err := gc.Scan([]byte("mercosur")); err != nil || gc != "MERCOSUR" {
		t.Fatalf("Scan = %q, err=%v", gc, err)
	}
	if v, err := gc.Value(); err != nil || v != "MERCOSUR" {
		t.Fatalf("Value = %v, err=%v", v, err)
	}
	if err := gc.Scan(nil); err == nil {
		t.Fatal("expected error scanning nil")
	}
	if err := gc.Scan("UNKNOWN_BLOC"); err == nil {
		t.Fatal("expected error scanning invalid group")
	}
	if !group.IsMember("ch", "schengen") || len(group.ByCountry("ch")) == 0 || len(group.ByCountry("ch")) != len(group.ByCountry(choros.CH)) {
		t.Fatal("unexpected case-insensitive group ByCountry/IsMember")
	}
	if b, err := group.EU.MarshalText(); err != nil || string(b) != "EU" {
		t.Fatalf("MarshalText = %q, err=%v", b, err)
	}
	if b, err := json.Marshal(group.EU); err != nil || string(b) != `"EU"` {
		t.Fatalf("json.Marshal = %q, err=%v", b, err)
	}
	if err := json.Unmarshal([]byte(`123`), &gc); err == nil {
		t.Fatal("expected error unmarshaling non-string JSON")
	}
	if _, ok := group.ByCode(" eu "); !ok {
		t.Fatal("expected trimmed lowercase ByCode")
	}
	if _, ok := group.ByCode("UNKNOWN"); ok {
		t.Fatal("expected unknown ByCode to fail")
	}
}

func BenchmarkIsMember(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if !group.IsMember("DE", "EU") {
			b.Fatal("expected DE in EU")
		}
	}
}

func TestUnknownMembership(t *testing.T) {
	const unknown = "UNKNOWN"
	if group.Members(unknown) != nil || group.MemberCountries(unknown) != nil || group.IsMember(choros.DE, unknown) {
		t.Error("unknown group returned members")
	}
	if group.ByCountry("XX") != nil || group.IsMember("XX", group.EU) {
		t.Error("unknown country matched a group")
	}
}

// Call the JSON methods directly so streaming codecs cannot bypass them.
func TestCodeJSON(t *testing.T) {
	var code group.Code
	if err := code.UnmarshalJSON([]byte(`" eu "`)); err != nil || code != group.EU {
		t.Fatalf("decoded %q, err=%v", code, err)
	}
	b, err := code.MarshalJSON()
	if err != nil || string(b) != `"EU"` {
		t.Fatalf("encoded %s, err=%v", b, err)
	}
	for _, raw := range []string{`"unknown"`, "123", "null", `"unterminated`} {
		if err := code.UnmarshalJSON([]byte(raw)); err == nil || code != group.EU {
			t.Errorf("UnmarshalJSON(%s) = %q, err=%v, want unchanged EU and error", raw, code, err)
		}
	}
}
