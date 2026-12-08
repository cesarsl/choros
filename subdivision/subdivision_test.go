package subdivision_test

import (
	"encoding/json"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/subdivision"
)

func TestSubdivisions(t *testing.T) {
	sp, ok := subdivision.ByCode("BR-SP")
	if !ok {
		t.Fatal("expected BR-SP")
	}
	if sp.Country != "BR" || sp.Code.Country() != "BR" {
		t.Fatalf("unexpected country for BR-SP: %+v", sp)
	}

	brSubs := subdivision.SubdivisionsOf(choros.Alpha2("BR"))
	if len(brSubs) < 27 {
		t.Fatalf("expected >=27 BR subdivisions, got %d", len(brSubs))
	}

	byName, ok := subdivision.ByName("BR", sp.Name)
	if !ok || byName.Code != "BR-SP" {
		t.Fatalf("ByName(BR, %q) = %+v, ok=%v", sp.Name, byName, ok)
	}

	var code subdivision.SubdivisionCode
	if err := json.Unmarshal([]byte(`"us-ca"`), &code); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if code != "US-CA" || !code.IsValid() {
		t.Fatalf("unexpected code %q", code)
	}
	if err := json.Unmarshal([]byte(`"XX-99"`), &code); err == nil {
		t.Fatal("expected error for invalid subdivision code")
	}
}

func BenchmarkSubdivisionByCode(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := subdivision.ByCode("BR-SP"); !ok {
			b.Fatal("expected BR-SP")
		}
	}
}
