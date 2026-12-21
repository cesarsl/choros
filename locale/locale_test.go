package locale_test

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"

	"github.com/tabularium-orbis/choros/locale"
)

func TestLocaleAndBCP47(t *testing.T) {
	pt, ok := locale.ByLanguage("pt")
	if !ok || pt.Alpha3 != "por" || pt.Scope != locale.ScopeIndividual || pt.Type != locale.TypeLiving {
		t.Fatalf("ByLanguage(pt) = %+v, ok=%v", pt, ok)
	}
	// Alias from ISO 639-2/3 to 639-1.
	ptAlias, ok := locale.ByLanguage("por")
	if !ok || ptAlias.Code != "pt" {
		t.Fatalf("ByLanguage(por) = %+v, ok=%v", ptAlias, ok)
	}

	latn, ok := locale.ByScript(locale.ScriptLatn)
	if !ok || latn.Numeric != "215" || latn.Direction != locale.DirectionLTR || latn.IsRTL() {
		t.Fatalf("ByScript(Latn) = %+v, ok=%v", latn, ok)
	}
	arab, ok := locale.ByScript(locale.ScriptArab)
	if !ok || arab.Direction != locale.DirectionRTL || !arab.IsRTL() {
		t.Fatalf("ByScript(Arab) = %+v, ok=%v", arab, ok)
	}
	hebr, ok := locale.ByScript(locale.ScriptHebr)
	if !ok || !hebr.IsRTL() {
		t.Fatalf("ByScript(Hebr) = %+v, ok=%v", hebr, ok)
	}

	// SpokenIn & OfficialIn (CLDR territoryInfo).
	brSpoken := locale.SpokenIn("BR")
	if len(brSpoken) == 0 || brSpoken[0].Language != "pt" || brSpoken[0].Status != locale.StatusOfficial || brSpoken[0].PopulationPercent < 90 {
		t.Fatalf("unexpected SpokenIn(BR): %+v", brSpoken)
	}
	chOfficial := locale.OfficialIn("CH")
	if len(chOfficial) < 3 {
		t.Fatalf("expected >=3 official languages in CH, got %d: %+v", len(chOfficial), chOfficial)
	}

	// LikelySubtags Maximize / Minimize (UTS #35).
	maxTests := []struct {
		in   string
		want string
	}{
		{"pt", "pt-Latn-BR"},
		{"zh-TW", "zh-Hant-TW"},
		{"zh", "zh-Hans-CN"},
		{"sr-ME", "sr-Latn-ME"},
		{"en", "en-Latn-US"},
		{"ara", "ara-Arab-EG"},
		{"por", "por-Latn-BR"},
	}
	for _, tc := range maxTests {
		parsed, err := locale.ParseBCP47(tc.in)
		if err != nil {
			t.Fatalf("ParseBCP47(%q): %v", tc.in, err)
		}
		if got := parsed.Maximize().String(); got != tc.want {
			t.Errorf("Maximize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	minTests := []struct {
		in   string
		want string
	}{
		{"pt-Latn-BR", "pt"},
		{"pt-Latn-PT", "pt-PT"},
		{"zh-Hant-TW", "zh-TW"},
		{"zh-Hans-CN", "zh"},
		{"sr-Latn-RS", "sr-Latn"},
	}
	for _, tc := range minTests {
		parsed, err := locale.ParseBCP47(tc.in)
		if err != nil {
			t.Fatalf("ParseBCP47(%q): %v", tc.in, err)
		}
		if got := parsed.Minimize().String(); got != tc.want {
			t.Errorf("Minimize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// Accept-Language parsing & negotiation.
	parsedAL := locale.ParseAcceptLanguage("fr-CH, fr;q=0.9, en;q=0.8, de;q=0.7, *;q=0.5")
	if len(parsedAL) != 5 || parsedAL[0].Tag.String() != "fr-CH" || parsedAL[0].Quality != 1.0 || !parsedAL[4].Wildcard {
		t.Fatalf("unexpected ParseAcceptLanguage result: %+v", parsedAL)
	}
	// NaN / Inf / out-of-range q-values must be rejected.
	if badAL := locale.ParseAcceptLanguage("en;q=NaN, fr;q=Inf, de;q=-Inf, pt;q=1.5"); len(badAL) != 0 {
		t.Fatalf("expected invalid q-values to be skipped, got %+v", badAL)
	}
	// WeightedTag including wildcard must round-trip through JSON.
	alJSON, err := json.Marshal(parsedAL)
	if err != nil {
		t.Fatalf("json.Marshal(WeightedTag): %v", err)
	}
	var roundTripAL []locale.WeightedTag
	if err := json.Unmarshal(alJSON, &roundTripAL); err != nil {
		t.Fatalf("json.Unmarshal(WeightedTag): %v (raw=%s)", err, alJSON)
	}
	if len(roundTripAL) != len(parsedAL) || !roundTripAL[4].Wildcard || roundTripAL[4].Quality != 0.5 {
		t.Fatalf("WeightedTag JSON round-trip mismatch: %+v", roundTripAL)
	}

	mustTag := func(s string) locale.Tag {
		tg, err := locale.ParseBCP47(s)
		if err != nil {
			t.Fatalf("ParseBCP47(%q): %v", s, err)
		}
		return tg
	}
	supported := []locale.Tag{mustTag("en-US"), mustTag("pt-BR"), mustTag("zh-Hans-CN"), mustTag("zh-Hant-TW"), mustTag("es-419")}
	if matched, ok := locale.MatchAcceptLanguage("zh-TW, en;q=0.8", supported); !ok || matched.String() != "zh-Hant-TW" {
		t.Fatalf("MatchAcceptLanguage(zh-TW) = (%q, %v), want zh-Hant-TW", matched.String(), ok)
	}
	if matched, ok := locale.MatchAcceptLanguage("pt;q=0.9, en-US;q=0.5", supported); !ok || matched.String() != "pt-BR" {
		t.Fatalf("MatchAcceptLanguage(pt) = (%q, %v), want pt-BR", matched.String(), ok)
	}
	if matched, ok := locale.MatchAcceptLanguage("es-CO, en;q=0.5", supported); !ok || matched.String() != "es-419" {
		t.Fatalf("MatchAcceptLanguage(es-CO) = (%q, %v), want es-419", matched.String(), ok)
	}
	// Exclusion via q=0.
	if matched, ok := locale.MatchAcceptLanguage("en-US;q=0, *;q=0.5", supported); !ok || matched.String() == "en-US" {
		t.Fatalf("MatchAcceptLanguage(en-US;q=0, *) = (%q, %v), must exclude en-US", matched.String(), ok)
	}

	// iter.Seq parity.
	lCount := 0
	for range locale.AllLanguagesSeq() {
		lCount++
	}
	if lCount != len(locale.AllLanguages()) {
		t.Fatalf("AllLanguagesSeq = %d, want %d", lCount, len(locale.AllLanguages()))
	}
	sCount := 0
	for range locale.AllScriptsSeq() {
		sCount++
	}
	if sCount != len(locale.AllScripts()) {
		t.Fatalf("AllScriptsSeq = %d, want %d", sCount, len(locale.AllScripts()))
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

	// Canonical validity helpers and ErrInvalidTag validation.
	if !locale.IsValidLanguage("pt") || !locale.IsValidLanguage("por") || locale.IsValidLanguage("PT") || locale.IsValidLanguage("zzz") {
		t.Fatal("unexpected IsValidLanguage behavior")
	}
	if !locale.IsValidScript(locale.ScriptLatn) || locale.IsValidScript("latn") || locale.IsValidScript("Xxxx") {
		t.Fatal("unexpected IsValidScript behavior")
	}
	for _, bad := range []string{"", "zz", "xyz-US", "en-Xxxx", "en-XX", "en-999", "en-US-GB", "en-1", "en-!@#$", "en-toolongvariant"} {
		if _, err := locale.ParseBCP47(bad); !errors.Is(err, locale.ErrInvalidTag) {
			t.Errorf("ParseBCP47(%q) err = %v, want ErrInvalidTag", bad, err)
		}
	}
	if !tag.IsValid() || !m49Tag.IsValid() {
		t.Fatalf("expected parsed tags to report IsValid() == true: %+v, %+v", tag, m49Tag)
	}
	if de1996, err := locale.ParseBCP47("de-CH-1996"); err != nil || !de1996.IsValid() {
		t.Fatalf("ParseBCP47(de-CH-1996) = (%+v, %v)", de1996, err)
	}
	for _, invalid := range []locale.Tag{
		{},
		{Language: "zz"},
		{Language: "en", Script: "Xxxx"},
		{Language: "en", Region: "XX"},
		{Language: "en", Region: "US", RegionM49: "001"},
		{Language: "en", Variants: []string{"ab"}},
		{Language: "en", Variants: []string{"Valencia"}},
	} {
		if invalid.IsValid() {
			t.Errorf("expected Tag %+v to report IsValid() == false", invalid)
		}
	}
}

func TestTagAppendTextAndSQL(t *testing.T) {
	var (
		_ sql.Scanner   = (*locale.Tag)(nil)
		_ driver.Valuer = locale.Tag{}
	)
	tag, err := locale.ParseBCP47("pt_latn_br")
	if err != nil {
		t.Fatalf("ParseBCP47: %v", err)
	}
	got, err := tag.AppendText([]byte("tag:"))
	if err != nil || string(got) != "tag:pt-Latn-BR" {
		t.Fatalf("AppendText = %q, err=%v", got, err)
	}
	mt, err := tag.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText: %v", err)
	}
	at, err := tag.AppendText(nil)
	if err != nil || !bytes.Equal(at, mt) {
		t.Fatalf("AppendText(nil) = %q, MarshalText = %q, err=%v", at, mt, err)
	}

	var scanned locale.Tag
	if err := scanned.Scan("es-419"); err != nil || scanned.String() != "es-419" {
		t.Fatalf("Scan(string) = %q, err=%v", scanned.String(), err)
	}
	if err := scanned.Scan([]byte("pt_latn_br")); err != nil || scanned.String() != "pt-Latn-BR" {
		t.Fatalf("Scan([]byte) = %q, err=%v", scanned.String(), err)
	}
	if v, err := scanned.Value(); err != nil || v != "pt-Latn-BR" {
		t.Fatalf("Value() = %v, err=%v", v, err)
	}
	if err := scanned.Scan(nil); err == nil {
		t.Fatal("expected error scanning nil into Tag")
	}
	if err := scanned.Scan("en-XX"); err == nil {
		t.Fatal("expected error scanning invalid Tag")
	}
}

func TestLikelyScriptAndTagDirection(t *testing.T) {
	if s, ok := locale.LikelyScript("ar"); !ok || s.Code != locale.ScriptArab || !s.IsRTL() {
		t.Fatalf("LikelyScript(ar) = (%+v, %v)", s, ok)
	}
	if s, ok := locale.LikelyScript("por"); !ok || s.Code != locale.ScriptLatn || s.IsRTL() {
		t.Fatalf("LikelyScript(por) = (%+v, %v)", s, ok)
	}
	if s, ok := locale.LikelyScript("ru"); !ok || s.Code != locale.ScriptCyrl {
		t.Fatalf("LikelyScript(ru) = (%+v, %v)", s, ok)
	}
	if _, ok := locale.LikelyScript("zzz"); ok {
		t.Fatal("expected unknown language to fail LikelyScript")
	}

	for raw, wantRTL := range map[string]bool{
		"ar":         true,
		"ara":        true,
		"ar-EG":      true,
		"he-IL":      true,
		"fa":         true,
		"ur-PK":      true,
		"en-Arab":    true, // explicit RTL script overrides language default
		"ar-Latn":    false,
		"pt-BR":      false,
		"zh-Hant-TW": false,
		"ja":         false,
	} {
		tag, err := locale.ParseBCP47(raw)
		if err != nil {
			t.Fatalf("ParseBCP47(%q): %v", raw, err)
		}
		if tag.IsRTL() != wantRTL {
			t.Errorf("Tag(%q).IsRTL() = %v, want %v (dir=%s)", raw, tag.IsRTL(), wantRTL, tag.ScriptDirection())
		}
	}
}

func BenchmarkByLanguage(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := locale.ByLanguage("pt"); !ok {
			b.Fatal("expected pt")
		}
	}
}

func BenchmarkByScript(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := locale.ByScript("Latn"); !ok {
			b.Fatal("expected Latn")
		}
	}
}

func FuzzParseBCP47(f *testing.F) {
	for _, seed := range []string{"pt-Latn-BR", "en_US", "es-419", "de-CH-1996", "zh-Hant-TW", "", "en-XX", "---", "a"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		tag, err := locale.ParseBCP47(raw)
		if err != nil {
			return
		}
		if !tag.IsValid() {
			t.Fatalf("ParseBCP47(%q) returned invalid Tag: %+v", raw, tag)
		}
		formatted := tag.String()
		reparsed, err := locale.ParseBCP47(formatted)
		if err != nil {
			t.Fatalf("ParseBCP47(%q) -> %q failed to reparse: %v", raw, formatted, err)
		}
		if reparsed.String() != formatted {
			t.Fatalf("round-trip mismatch: %q vs %q", reparsed.String(), formatted)
		}
	})
}

func TestAcceptLanguageExclusionSpecificity(t *testing.T) {
	var supported []locale.Tag
	for _, raw := range []string{"en-GB", "en-US", "fr", "zh-Hant-TW"} {
		tag, err := locale.ParseBCP47(raw)
		if err != nil {
			t.Fatal(err)
		}
		supported = append(supported, tag)
	}
	for _, tc := range []struct{ header, want string }{
		{"en-US, *;q=0", "en-US"},
		{"en-US, en;q=0", "en-US"},
		{"en, en-US;q=0", "en-GB"},
		{"en-US;q=0, en-GB;q=0, *", "fr"},
		{"en-US, en-US;q=0, *;q=0", ""},
		{"de, *;q=0", ""},
		{"zh-TW, *;q=0", "zh-Hant-TW"},
		{"fr, *;q=0", "fr"},
		{"zh-Hant, zh;q=0", "zh-Hant-TW"},
		{"zh-Hant;q=0, zh", ""},
		{"zh-Hans", "zh-Hant-TW"},
		{"de, en;q=0", ""},
		{"", ""},
		{"de", ""},
	} {
		got, ok := locale.MatchAcceptLanguage(tc.header, supported)
		if ok != (tc.want != "") || (ok && got.String() != tc.want) {
			t.Errorf("MatchAcceptLanguage(%q) = (%q, %v), want %q", tc.header, got, ok, tc.want)
		}
	}
}

func TestLikelySubtagsRoundTrip(t *testing.T) {
	for lang := range locale.AllLanguagesSeq() {
		tag := locale.Tag{Language: lang.Code}
		full := tag.Maximize()
		if got := full.Minimize().Maximize(); !full.IsValid() || got.String() != full.String() {
			t.Errorf("%s maximized to %s, round trip produced %s", tag, full, got)
		}
	}
}

func BenchmarkMatchAcceptLanguage(b *testing.B) {
	var supported []locale.Tag
	for _, code := range []string{"en-US", "pt-BR", "zh-Hant-TW", "es-419"} {
		tag, err := locale.ParseBCP47(code)
		if err != nil {
			b.Fatal(err)
		}
		supported = append(supported, tag)
	}
	for _, header := range []string{"es-CO, pt;q=0.8", "zh-TW, en;q=0"} {
		b.Run(header, func(b *testing.B) {
			for b.Loop() {
				locale.MatchAcceptLanguage(header, supported)
			}
		})
	}
}

func TestExplicitLanguageRanges(t *testing.T) {
	if _, ok := locale.MatchAcceptLanguage("*", nil); ok {
		t.Fatal("matched without supported languages")
	}
	for lang := range locale.AllLanguagesSeq() {
		tag := locale.Tag{Language: lang.Code}
		supported := []locale.Tag{tag}
		if got, ok := locale.MatchAcceptLanguage(tag.String()+", *;q=0", supported); !ok || got.Language != lang.Code {
			t.Errorf("explicitly requested %s, got (%s, %v)", tag, got, ok)
		}
		if _, ok := locale.MatchAcceptLanguage(tag.String()+";q=0, *", supported); ok {
			t.Errorf("matched explicitly excluded %s", tag)
		}
	}
}

func TestVariantExclusion(t *testing.T) {
	base, err := locale.ParseBCP47("de-DE")
	if err != nil {
		t.Fatal(err)
	}
	variant, err := locale.ParseBCP47("de-DE-1996")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := locale.MatchAcceptLanguage("de-DE-1996;q=0, *", []locale.Tag{variant, base})
	if !ok || got.String() != base.String() {
		t.Fatalf("excluding variant also affected base: (%s, %v)", got, ok)
	}
}

func TestNegotiationAliases(t *testing.T) {
	for l := range locale.AllLanguagesSeq() {
		if l.Alpha3 == "" || l.Alpha3 == string(l.Code) {
			continue
		}
		alias := locale.LanguageCode(l.Alpha3)
		for _, pair := range [][2]locale.LanguageCode{{alias, l.Code}, {l.Code, alias}} {
			supported := []locale.Tag{{Language: pair[1]}}
			if got, ok := locale.MatchAcceptLanguage(string(pair[0])+", *;q=0", supported); !ok || got.Language != pair[1] {
				t.Fatalf("%s did not match %s: %v %v", pair[0], pair[1], got, ok)
			}
			if _, ok := locale.MatchAcceptLanguage(string(pair[0])+";q=0, *", supported); ok {
				t.Fatalf("%s did not exclude %s", pair[0], pair[1])
			}
		}
	}
	de := locale.Tag{Language: "de", Region: "DE"}
	if got, ok := locale.MatchAcceptLanguage("ger-DE, deu;q=0", []locale.Tag{de}); !ok || got.String() != "de-DE" {
		t.Fatalf("bibliographic alias: %v %v", got, ok)
	}
}

func TestMalformedLanguageInput(t *testing.T) {
	for _, raw := range []string{"de-1996-1996", "sl-rozaj-biske-ROZAJ"} {
		if _, err := locale.ParseBCP47(raw); !errors.Is(err, locale.ErrInvalidTag) {
			t.Errorf("accepted %q", raw)
		}
	}
	if (locale.Tag{Language: "de", Variants: []string{"1996", "1996"}}).IsValid() {
		t.Error("accepted repeated variant")
	}
	for _, raw := range []string{"q=1e-2", "q=0x1p0", "q", "q=0.2222", "q=1.001", "q=.2", "q=-0", "q=0;q=1", "q="} {
		if got := locale.ParseAcceptLanguage("de;" + raw + ", fr"); len(got) != 1 || got[0].Tag.Language != "fr" {
			t.Errorf("%s: %v", raw, got)
		}
	}
	if got := locale.ParseAcceptLanguage("de;q=0., en; Q=1.000, pt;q=0.125"); len(got) != 3 || got[0].Quality != 1 || got[1].Quality != 0.125 || got[2].Quality != 0 {
		t.Fatal(got)
	}
}

func TestNonASCIILanguageSubtag(t *testing.T) {
	for _, raw := range []string{"İt", "Ko-KR"} {
		if _, err := locale.ParseBCP47(raw); !errors.Is(err, locale.ErrInvalidTag) {
			t.Errorf("ParseBCP47(%q) error = %v", raw, err)
		}
		if got := locale.ParseAcceptLanguage(raw + ", en"); len(got) != 1 || got[0].Tag.Language != "en" {
			t.Errorf("ParseAcceptLanguage accepted %q: %v", raw, got)
		}
	}
}
