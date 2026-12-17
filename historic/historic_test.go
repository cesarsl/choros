package historic_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"slices"
	"testing"

	"github.com/cesarsl/choros/historic"
)

func TestHistoricCountries(t *testing.T) {
	su, ok := historic.ByCode("SUHH")
	if !ok || su.Alpha2 != "SU" || su.Numeric != "810" {
		t.Fatalf("ByCode(SUHH) = %+v, ok=%v", su, ok)
	}
	if !slices.Contains(su.Successors, "RU") || !slices.Contains(su.Successors, "UA") {
		t.Fatalf("expected RU and UA in SUHH successors: %v", su.Successors)
	}

	yu, ok := historic.ByFormerAlpha2("YU")
	if !ok || yu.Code != "YUCS" {
		t.Fatalf("ByFormerAlpha2(YU) = %+v, ok=%v", yu, ok)
	}

	rsPreds := historic.BySuccessor("RS")
	if len(rsPreds) < 2 {
		t.Fatalf("expected >=2 historic predecessors for RS (YUCS, CSXX), got %d", len(rsPreds))
	}

	var hc historic.HistoricCode
	if err := json.Unmarshal([]byte(`"yucs"`), &hc); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if hc != "YUCS" || !hc.IsValid() {
		t.Fatalf("unexpected HistoricCode %q", hc)
	}
	if err := json.Unmarshal([]byte(`"XXXX"`), &hc); err == nil {
		t.Fatal("expected error for invalid historic code")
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
