package locale_test

import (
	"encoding/json"
	"testing"

	"github.com/cesarsl/choros/locale"
)

func TestLocaleAndBCP47(t *testing.T) {
	pt, ok := locale.ByLanguage("pt")
	if !ok || pt.Alpha3 != "por" {
		t.Fatalf("ByLanguage(pt) = %+v, ok=%v", pt, ok)
	}
	// Alias from ISO 639-2/3 to 639-1.
	ptAlias, ok := locale.ByLanguage("por")
	if !ok || ptAlias.Code != "pt" {
		t.Fatalf("ByLanguage(por) = %+v, ok=%v", ptAlias, ok)
	}

	latn, ok := locale.ByScript("Latn")
	if !ok || latn.Numeric != "215" {
		t.Fatalf("ByScript(Latn) = %+v, ok=%v", latn, ok)
	}

	chLangs := locale.ByCountry("CH")
	if len(chLangs) < 3 {
		t.Fatalf("expected >=3 languages for CH, got %d", len(chLangs))
	}

	tag, err := locale.ParseBCP47("pt_latn_br")
	if err != nil {
		t.Fatalf("ParseBCP47 failed: %v", err)
	}
	if tag.Language != "pt" || tag.Script != "Latn" || tag.Region != "BR" {
		t.Fatalf("unexpected parsed tag: %+v", tag)
	}
	if tag.String() != "pt-Latn-BR" {
		t.Fatalf("tag.String() = %q, want pt-Latn-BR", tag.String())
	}

	m49Tag, err := locale.ParseBCP47("es-419")
	if err != nil || m49Tag.RegionM49 != "419" {
		t.Fatalf("ParseBCP47(es-419) = %+v, err=%v", m49Tag, err)
	}

	var jt locale.Tag
	if err := json.Unmarshal([]byte(`"en-US"`), &jt); err != nil {
		t.Fatalf("Tag JSON unmarshal failed: %v", err)
	}
	if jt.String() != "en-US" {
		t.Fatalf("jt.String() = %q", jt.String())
	}
	if err := json.Unmarshal([]byte(`"en-XX"`), &jt); err == nil {
		t.Fatal("expected error for invalid region in BCP 47 JSON")
	}
}

func BenchmarkByLanguage(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := locale.ByLanguage("pt"); !ok {
			b.Fatal("expected pt")
		}
	}
}

func BenchmarkByScript(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := locale.ByScript("Latn"); !ok {
			b.Fatal("expected Latn")
		}
	}
}
