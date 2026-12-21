package subdivision_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/subdivision"
)

func TestSubdivisions(t *testing.T) {
	sp, ok := subdivision.ByCode("BR-SP")
	if !ok {
		t.Fatal("expected BR-SP")
	}
	if sp.Country != "BR" || sp.Code.Country() != "BR" {
		t.Fatalf("unexpected country for BR-SP: %+v", sp)
	}
	if subdivision.Code("br-sp").Country() != "BR" {
		t.Fatalf("Code(br-sp).Country() = %q, want BR", subdivision.Code("br-sp").Country())
	}
	if subdivision.Code("hello-world").Country() != "" || subdivision.Code("XX-99").Country() != "" {
		t.Fatal("expected invalid Code.Country() to return empty Alpha2")
	}

	brSubs := subdivision.ByCountry(choros.BR)
	if len(brSubs) < 27 {
		t.Fatalf("expected >=27 BR subdivisions, got %d", len(brSubs))
	}

	byName, ok := subdivision.ByName("BR", sp.Name)
	if !ok || byName.Code != "BR-SP" {
		t.Fatalf("ByName(BR, %q) = %+v, ok=%v", sp.Name, byName, ok)
	}
	// Diacritic-insensitive subdivision lookup.
	byFolded, ok := subdivision.ByName("BR", "Sao Paulo")
	if !ok || byFolded.Code != "BR-SP" {
		t.Fatalf("ByName(BR, Sao Paulo) = %+v, ok=%v", byFolded, ok)
	}
	// Bracketed alternate and comma-qualified subdivision names.
	if ct, ok := subdivision.ByName(choros.ES, "Cataluña"); !ok || ct.Code != "ES-CT" {
		t.Fatalf("ByName(ES, Cataluña) = (%+v, %v), want ES-CT", ct, ok)
	}
	if bcn, ok := subdivision.ByName(choros.ES, "Barcelona"); !ok || bcn.Code != "ES-B" {
		t.Fatalf("ByName(ES, Barcelona) = (%+v, %v), want ES-B", bcn, ok)
	}
	if mad, ok := subdivision.ByName(choros.ES, "Madrid"); !ok || (mad.Code != "ES-M" && mad.Code != "ES-MD") {
		t.Fatalf("ByName(ES, Madrid) = (%+v, %v), want ES-M or ES-MD", mad, ok)
	}

	// Hierarchy helpers: TopLevel, Children, ByCategory, AllSeq.
	frTop := subdivision.TopLevel("FR")
	if len(frTop) == 0 {
		t.Fatal("expected top-level subdivisions for FR")
	}
	frKids := subdivision.Children("FR-IDF")
	if len(frKids) == 0 {
		t.Fatal("expected child departments under FR-IDF")
	}
	for _, kid := range frKids {
		if kid.Parent != "FR-IDF" {
			t.Fatalf("unexpected parent %q for %s", kid.Parent, kid.Code)
		}
	}
	brStates := subdivision.ByCategory("BR", "state")
	if len(brStates) != 26 {
		t.Fatalf("expected 26 states in BR, got %d", len(brStates))
	}
	seqCount := 0
	for range subdivision.AllSeq() {
		seqCount++
	}
	if seqCount != len(subdivision.All()) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(subdivision.All()))
	}

	var code subdivision.Code
	if err := json.Unmarshal([]byte(`"us-ca"`), &code); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if code != "US-CA" || !code.IsValid() {
		t.Fatalf("unexpected code %q", code)
	}
	if err := json.Unmarshal([]byte(`"XX-99"`), &code); err == nil {
		t.Fatal("expected error for invalid subdivision code")
	}
	if len(subdivision.ByCountry("br")) != 27 {
		t.Fatal("unexpected ByCountry(br) count")
	}
	if sub, ok := subdivision.ByCode(" br-sp "); !ok || sub.Code != "BR-SP" {
		t.Fatalf("ByCode(' br-sp ') = %+v, %v", sub, ok)
	}
}

func TestSubdivisionAppendTextAndSQL(t *testing.T) {
	var (
		_ sql.Scanner   = (*subdivision.Code)(nil)
		_ driver.Valuer = subdivision.Code("")
	)
	got, err := subdivision.Code("BR-SP").AppendText([]byte("sub:"))
	if err != nil || string(got) != "sub:BR-SP" {
		t.Fatalf("AppendText = %q, err=%v", got, err)
	}
	var c subdivision.Code
	if err := c.Scan("us-ca"); err != nil || c != "US-CA" {
		t.Fatalf("Scan(string) = %q, err=%v", c, err)
	}
	if err := c.Scan([]byte("br-sp")); err != nil || c != "BR-SP" {
		t.Fatalf("Scan([]byte) = %q, err=%v", c, err)
	}
	if v, err := c.Value(); err != nil || v != "BR-SP" {
		t.Fatalf("Value() = %v, err=%v", v, err)
	}
	if err := c.Scan(nil); err == nil {
		t.Fatal("expected error scanning nil")
	}
	if err := c.Scan(42); err == nil {
		t.Fatal("expected error scanning int")
	}
	if err := c.Scan("XX-99"); err == nil {
		t.Fatal("expected error scanning invalid code")
	}
	if b, err := subdivision.Code("BR-SP").MarshalText(); err != nil || string(b) != "BR-SP" {
		t.Fatalf("MarshalText = %q, err=%v", b, err)
	}
	if b, err := json.Marshal(subdivision.Code("BR-SP")); err != nil || string(b) != `"BR-SP"` {
		t.Fatalf("json.Marshal = %q, err=%v", b, err)
	}
	if err := json.Unmarshal([]byte(`123`), &c); err == nil {
		t.Fatal("expected error unmarshaling non-string JSON")
	}
}

func BenchmarkSubdivisionByCode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := subdivision.ByCode("BR-SP"); !ok {
			b.Fatal("expected BR-SP")
		}
	}
}

func TestUnknownSubdivision(t *testing.T) {
	const unknown subdivision.Code = "ZZ-XYZ"
	if _, ok := subdivision.ByCode(unknown); ok || unknown.Country() != "" {
		t.Error("accepted subdivision of unknown country")
	}
	if subdivision.ByCountry("ZZ") != nil || subdivision.TopLevel("ZZ") != nil ||
		subdivision.Children(unknown) != nil || subdivision.ByCategory("ZZ", "State") != nil ||
		subdivision.ByCategory("BR", " ") != nil {
		t.Error("unexpected subdivisions for unknown country, parent or blank category")
	}
	for _, name := range []string{" ", "Unknown subdivision"} {
		if _, ok := subdivision.ByName("BR", name); ok {
			t.Errorf("unexpected match for %q", name)
		}
	}
}

func TestCodeJSONMethods(t *testing.T) {
	var code subdivision.Code
	if err := code.UnmarshalJSON([]byte(`"br-sp"`)); err != nil {
		t.Fatal(err)
	}
	if got, err := code.MarshalJSON(); err != nil || string(got) != `"BR-SP"` {
		t.Fatalf("unexpected encoded subdivision %s, err=%v", got, err)
	}
	for _, input := range []string{"42", `"ZZ-XYZ"`} {
		if err := code.UnmarshalJSON([]byte(input)); err == nil || code != "BR-SP" {
			t.Errorf("decoding %s left %q, err=%v", input, code, err)
		}
	}
}
