package historic_test

import (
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

func BenchmarkHistoricByCode(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := historic.ByCode("SUHH"); !ok {
			b.Fatal("expected SUHH")
		}
	}
}
