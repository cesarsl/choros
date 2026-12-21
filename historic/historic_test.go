package historic_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros/historic"
)

func TestHistoricCountries(t *testing.T) {
	su, ok := historic.ByCode("SUHH")
	if !ok || su.Alpha2 != "SU" || su.Numeric != "810" || su.Code.String() != "SUHH" {
		t.Fatalf("ByCode(SUHH) = %+v, ok=%v", su, ok)
	}
	if su2, ok := historic.ByCode(" suhh "); !ok || su2.Code != "SUHH" {
		t.Fatalf("ByCode(' suhh ') = (%+v, %v)", su2, ok)
	}
	if _, ok := historic.ByCode("XXXX"); ok {
		t.Fatal("expected ByCode(XXXX) to fail")
	}
	if !slices.Contains(su.Successors, "RU") || !slices.Contains(su.Successors, "UA") {
		t.Fatalf("expected RU and UA in SUHH successors: %v", su.Successors)
	}
	// Defensive copy check on Successors.
	origSucc := su.Successors[0]
	su.Successors[0] = "ZZ"
	if su3, _ := historic.ByCode("SUHH"); su3.Successors[0] != origSucc {
		t.Fatal("ByCode mutated static catalog")
	}

	yu := historic.ByFormerAlpha2("YU")
	if len(yu) != 1 || yu[0].Code != "YUCS" {
		t.Fatalf("ByFormerAlpha2(YU) = %+v", yu)
	}
	cs := historic.ByFormerAlpha2("cs")
	if len(cs) != 2 || cs[0].Code != "CSHH" || cs[1].Code != "CSXX" {
		t.Fatalf("ByFormerAlpha2(cs) = %+v, want [CSHH CSXX]", cs)
	}
	if historic.ByFormerAlpha2("ZZ") != nil {
		t.Fatal("expected nil for unknown former alpha-2")
	}

	rsPreds := historic.BySuccessor("RS")
	if len(rsPreds) < 2 {
		t.Fatalf("expected >=2 historic predecessors for RS (YUCS, CSXX), got %d", len(rsPreds))
	}
	if len(historic.BySuccessor(" rs ")) != len(rsPreds) {
		t.Fatal("expected BySuccessor to normalize case and whitespace")
	}
	if historic.BySuccessor("ZZ") != nil {
		t.Fatal("expected nil for unknown successor")
	}

	all := historic.All()
	if len(all) < 25 {
		t.Fatalf("expected >=25 historic countries, got %d", len(all))
	}
	seqCount := 0
	for h := range historic.AllSeq() {
		if h.Code != all[seqCount].Code {
			t.Fatalf("AllSeq mismatch at %d: %s vs %s", seqCount, h.Code, all[seqCount].Code)
		}
		seqCount++
	}
	if seqCount != len(all) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(all))
	}
	// Early break in AllSeq.
	for range historic.AllSeq() {
		break
	}

	var hc historic.Code
	if err := json.Unmarshal([]byte(`"yucs"`), &hc); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if hc != "YUCS" || !hc.IsValid() {
		t.Fatalf("unexpected Code %q", hc)
	}
	if b, err := json.Marshal(hc); err != nil || string(b) != `"YUCS"` {
		t.Fatalf("MarshalJSON = %q, err=%v", b, err)
	}
	if b, err := hc.MarshalText(); err != nil || string(b) != "YUCS" {
		t.Fatalf("MarshalText = %q, err=%v", b, err)
	}
	if err := json.Unmarshal([]byte(`"XXXX"`), &hc); err == nil {
		t.Fatal("expected error for invalid historic code")
	}
	if err := json.Unmarshal([]byte(`123`), &hc); err == nil {
		t.Fatal("expected error for non-string JSON")
	}
}

func TestHistoricAppendTextAndSQL(t *testing.T) {
	var (
		_ sql.Scanner   = (*historic.Code)(nil)
		_ driver.Valuer = historic.Code("")
	)
	got, err := historic.Code("SUHH").AppendText([]byte("hist:"))
	if err != nil || string(got) != "hist:SUHH" {
		t.Fatalf("AppendText = %q, err=%v", got, err)
	}
	var c historic.Code
	if err := c.Scan("yucs"); err != nil || c != "YUCS" {
		t.Fatalf("Scan(string) = %q, err=%v", c, err)
	}
	if err := c.Scan([]byte("suhh")); err != nil || c != "SUHH" {
		t.Fatalf("Scan([]byte) = %q, err=%v", c, err)
	}
	if v, err := c.Value(); err != nil || v != "SUHH" {
		t.Fatalf("Value() = %v, err=%v", v, err)
	}
	if err := c.Scan(nil); err == nil {
		t.Fatal("expected error scanning nil")
	}
	if err := c.Scan(123); err == nil {
		t.Fatal("expected error scanning int")
	}
	if err := c.Scan("XXXX"); err == nil {
		t.Fatal("expected error scanning invalid code")
	}
}

func BenchmarkHistoricByCode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := historic.ByCode("SUHH"); !ok {
			b.Fatal("expected SUHH")
		}
	}
}
